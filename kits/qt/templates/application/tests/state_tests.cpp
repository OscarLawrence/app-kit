#include "Backend.h"

#include <QAbstractItemModelTester>
#include <QDir>
#include <QFile>
#include <QSignalSpy>
#include <QTemporaryDir>
#include <QTest>

using namespace Qt::StringLiterals;

namespace {

QByteArray read(const QString &path)
{
    QFile file(path);
    return file.open(QIODevice::ReadOnly) ? file.readAll() : QByteArray();
}

bool write(const QString &path, const QByteArray &bytes)
{
    QFile file(path);
    return file.open(QIODevice::WriteOnly) && file.write(bytes) == bytes.size();
}

} // namespace

class StateTests : public QObject
{
    Q_OBJECT

private slots:
    void init()
    {
        m_folder = std::make_unique<QTemporaryDir>();
        QVERIFY(m_folder->isValid());
        m_data = m_folder->filePath(u"data"_s);
    }

    void changesSurviveARestart();
    void failedSaveChangesNothing();
    void unreadableDataIsKept();
    void backupIsCheckedBeforeItReplacesAnything();

private:
    std::unique_ptr<QTemporaryDir> m_folder;
    QString m_data;
};

void StateTests::changesSurviveARestart()
{
    {
        Backend backend(m_data);
        const QAbstractItemModelTester tester(&backend, QAbstractItemModelTester::FailureReportingMode::QtTest);
        QVERIFY(backend.add(u" Milk "_s));
        QVERIFY(backend.add(u"Bread"_s));
        QVERIFY(!backend.add(u"  "_s));
        QVERIFY(!backend.add(QString(Checklist::maxText + 1, u'x')));
        backend.setDone(0, true);
        backend.remove(1);

        // A second window can't open the same data.
        QTest::ignoreMessage(QtWarningMsg, QRegularExpression(u"data.open: Backend::InUse"_s));
        const Backend second(m_data);
        QCOMPARE(second.problem(), Backend::InUse);
    }
    const Backend backend(m_data);
    QCOMPARE(backend.count(), 1);
    QCOMPARE(backend.data(backend.index(0), Backend::TextRole).toString(), u"Milk"_s);
    QVERIFY(backend.data(backend.index(0), Backend::DoneRole).toBool());
}

void StateTests::failedSaveChangesNothing()
{
    Backend backend(m_data);
    QVERIFY(backend.add(u"Milk"_s));
    const QSignalSpy failures(&backend, &Backend::saveFailed);
    // A folder in place of the file makes saving fail on every system.
    QVERIFY(QFile::remove(backend.dataFile()) && QDir().mkdir(backend.dataFile()));
    QTest::ignoreMessage(QtWarningMsg, QRegularExpression(u"data.save:"_s));
    QVERIFY(!backend.add(u"Bread"_s));
    QTest::ignoreMessage(QtWarningMsg, QRegularExpression(u"data.save:"_s));
    backend.remove(0);
    QCOMPARE(failures.count(), 2);
    QCOMPARE(backend.count(), 1);

    // The next try stores everything again.
    QVERIFY(QDir().rmdir(backend.dataFile()));
    QVERIFY(backend.add(u"Bread"_s));
    QVERIFY(read(backend.dataFile()).contains("Milk"));
}

void StateTests::unreadableDataIsKept()
{
    QVERIFY(QDir().mkpath(m_data));
    const auto path = m_data + u"/data.json"_s;
    const QList<std::pair<QByteArray, Backend::Problem>> files{
        {"{ half a fi", Backend::Damaged},
        {"", Backend::Damaged},
        {nak::writeDataFile(QLatin1StringView(Checklist::app), 99, u"new"_s), Backend::Newer},
    };
    for (const auto &[bytes, problem] : files) {
        QVERIFY(write(path, bytes));
        QTest::ignoreMessage(QtWarningMsg, QRegularExpression(u"data.open:"_s));
        Backend backend(m_data);
        QCOMPARE(backend.problem(), problem);
        QTest::ignoreMessage(QtWarningMsg, QRegularExpression(u"data.save:"_s));
        QVERIFY(!backend.add(u"Milk"_s));
        QCOMPARE(read(path), bytes);
        QVERIFY(QFile::remove(path));
        backend.load();
        QCOMPARE(backend.problem(), Backend::NoProblem);
        QVERIFY(backend.add(u"Milk"_s));
    }
}

void StateTests::backupIsCheckedBeforeItReplacesAnything()
{
    const auto file = QUrl::fromLocalFile(m_folder->filePath(u"backup.json"_s));
    Backend backend(m_data);
    QVERIFY(backend.add(u"Milk"_s));
    const QSignalSpy savedBackup(&backend, &Backend::backupSaved);
    backend.saveBackup(file);
    QCOMPARE(savedBackup.count(), 1);
    backend.setDone(0, true);
    QVERIFY(backend.add(u"Bread"_s));

    const auto good = read(file.toLocalFile());
    QSignalSpy rejected(&backend, &Backend::backupRejected);
    const QSignalSpy offered(&backend, &Backend::backupOffered);
    const auto app = QByteArray(Checklist::app);
    for (const auto &[from, to, newer] : QList<std::tuple<QByteArray, QByteArray, bool>>{
             {"\"" + app + "\"", "\"other\"", false},
             {"\"version\": 1", "\"version\": 0", false},
             {"\"version\": 1", "\"version\": 2", true},
             {"\"Milk\"", "\"\"", false},
             {"\"Milk\"", "7", false},
             {"\"done\": false", "\"done\": 0", false},
             {"\"done\": false", "\"done\": false, \"extra\": 1", false},
             {"\"version\": 1", "\"version\": 1, \"extra\": 1", false},
         }) {
        auto bytes = good;
        QVERIFY2(bytes.contains(from), from);
        QVERIFY(write(file.toLocalFile(), bytes.replace(from, to)));
        backend.readBackup(file);
        QCOMPARE(rejected.count(), 1);
        QCOMPARE(rejected.takeFirst().constFirst().toBool(), newer);
        backend.acceptBackup();
        QCOMPARE(backend.count(), 2);
    }
    QCOMPARE(offered.count(), 0);

    QVERIFY(write(file.toLocalFile(), good));
    backend.readBackup(file);
    QCOMPARE(offered.count(), 1);
    QCOMPARE(backend.count(), 2);
    backend.acceptBackup();
    QCOMPARE(backend.count(), 1);
    QVERIFY(!backend.data(backend.index(0), Backend::DoneRole).toBool());
}

QTEST_GUILESS_MAIN(StateTests)
#include "state_tests.moc"
