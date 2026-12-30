#include "store.h"

#include "application.h"

#include <QDir>
#include <QFile>
#include <QJsonDocument>
#include <QJsonObject>
#include <QLockFile>

using namespace Qt::StringLiterals;

namespace nak {

DataFile parseDataFile(const QByteArray &json, const QString &app, int version)
{
    const auto file = QJsonDocument::fromJson(json).object();
    const auto written = file.value("version"_L1);
    if (file.value("app"_L1).toString() != app || !written.isDouble())
        return {};
    // A newer format may look different, so this comes before any other check.
    if (written.toDouble() > version)
        return {ReadStatus::Newer, 0, {}};
    if (written.toInt() < 1 || file.size() != 3 || !file.contains("data"_L1))
        return {};
    return {ReadStatus::Ok, written.toInt(), file.value("data"_L1)};
}

QByteArray writeDataFile(const QString &app, int version, const QJsonValue &data)
{
    return QJsonDocument(QJsonObject{{u"app"_s, app}, {u"version"_s, version}, {u"data"_s, data}}).toJson();
}

LockedFile::LockedFile(const QString &folder) : m_folder(folder) {}
LockedFile::~LockedFile() = default;

QString LockedFile::path() const
{
    return QDir(m_folder).filePath(u"data.json"_s);
}

ReadStatus LockedFile::open(QByteArray &bytes)
{
    close();
    if (!QDir().mkpath(m_folder))
        return ReadStatus::Failed;
    m_lock = std::make_unique<QLockFile>(QDir(m_folder).filePath(u"lock"_s));
    // A lock is stale only when its process is gone, not after some time.
    m_lock->setStaleLockTime(0);
    if (!m_lock->tryLock())
        return m_lock->error() == QLockFile::LockFailedError ? ReadStatus::InUse : ReadStatus::Failed;
    QFile file(path());
    if (!file.exists())
        return ReadStatus::Ok;
    if (!file.open(QIODevice::ReadOnly))
        return ReadStatus::Failed;
    bytes = file.readAll();
    if (bytes.isNull())
        bytes = ""_ba;
    return file.error() == QFileDevice::NoError ? ReadStatus::Ok : ReadStatus::Failed;
}

void LockedFile::close()
{
    m_lock.reset();
}

QString LockedFile::save(const QByteArray &bytes) const
{
    return m_lock ? atomicSave(path(), bytes) : u"The data is not open."_s;
}

} // namespace nak
