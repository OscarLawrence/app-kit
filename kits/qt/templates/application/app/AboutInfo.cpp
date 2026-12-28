#include "AboutInfo.h"

#include <QCoreApplication>
#include <QDirIterator>
#include <QFile>
#include <QJsonArray>
#include <QJsonDocument>
#include <QJsonObject>

namespace {

QString resource(const QString &name)
{
    // The embedded files sit beside this module's QML files.
    QDirIterator found(QStringLiteral(":/qt/qml"), {name}, QDir::Files, QDirIterator::Subdirectories);
    while (found.hasNext()) {
        const auto path = found.next();
        if (path.endsWith(QStringLiteral("/licensing/") + name))
            return path;
    }
    return {};
}

QString readText(const QString &path)
{
    QFile file(path);
    if (path.isEmpty() || !file.open(QIODevice::ReadOnly))
        return {};
    return QString::fromUtf8(file.readAll());
}

} // namespace

AboutInfo::AboutInfo(QObject *parent) : QObject(parent)
{
    const auto settings = QJsonDocument::fromJson(readText(resource(QStringLiteral("licensing.json"))).toUtf8())
                              .object();
    copyrightHolder_ = settings.value(QStringLiteral("copyright_holder")).toString();
    appLicense_ = settings.value(QStringLiteral("app_license")).toString();
    commercialQt_ = settings.value(QStringLiteral("qt_license")).toString().contains(QStringLiteral("Commercial"));

    components_.append(QStringLiteral("App Kit for Qt toolkit (MIT)"));
    const auto declared = settings.value(QStringLiteral("third_party")).toArray();
    for (const auto &value : declared) {
        const auto entry = value.toObject();
        components_.append(QStringLiteral("%1 %2 (%3)")
                               .arg(entry.value(QStringLiteral("name")).toString(),
                                    entry.value(QStringLiteral("version")).toString(),
                                    entry.value(QStringLiteral("license")).toString()));
    }

    QStringList names{QStringLiteral("QT-NOTICE.md"), QStringLiteral("LICENSE"),
                      QStringLiteral("NOTICES.md"), QStringLiteral("NativeAppKit-LICENSE")};
    if (!commercialQt_)
        names << QStringLiteral("LGPL-3.0-only.txt") << QStringLiteral("GPL-3.0-only.txt");
    for (const auto &name : std::as_const(names)) {
        if (!resource(name).isEmpty())
            documents_.append(name);
    }
}

QString AboutInfo::version() const
{
    return QCoreApplication::applicationVersion();
}

QString AboutInfo::qtVersion() const
{
    return QStringLiteral(STARTER_QT_VERSION);
}

QString AboutInfo::document(int index) const
{
    if (index < 0 || index >= documents_.size())
        return {};
    return readText(resource(documents_.at(index)));
}
