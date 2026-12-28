#pragma once

#include <QObject>
#include <QStringList>
#include <QtQmlIntegration/qqmlintegration.h>

// The licensing facts shown in the About view, read from the files that the
// build embeds from LICENSE and licensing/.
class AboutInfo : public QObject
{
    Q_OBJECT
    QML_ELEMENT
    Q_PROPERTY(QString version READ version CONSTANT FINAL)
    Q_PROPERTY(QString qtVersion READ qtVersion CONSTANT FINAL)
    Q_PROPERTY(QString copyrightHolder READ copyrightHolder CONSTANT FINAL)
    Q_PROPERTY(QString appLicense READ appLicense CONSTANT FINAL)
    Q_PROPERTY(bool commercialQt READ commercialQt CONSTANT FINAL)
    // "name version (license)" for the toolkit and each declared component.
    Q_PROPERTY(QStringList components READ components CONSTANT FINAL)
    // The files that document(index) returns, in order.
    Q_PROPERTY(QStringList documents READ documents CONSTANT FINAL)

public:
    explicit AboutInfo(QObject *parent = nullptr);

    QString version() const;
    QString qtVersion() const;
    QString copyrightHolder() const { return copyrightHolder_; }
    QString appLicense() const { return appLicense_; }
    bool commercialQt() const { return commercialQt_; }
    QStringList components() const { return components_; }
    QStringList documents() const { return documents_; }
    Q_INVOKABLE QString document(int index) const;

private:
    QString copyrightHolder_;
    QString appLicense_;
    bool commercialQt_ = false;
    QStringList components_;
    QStringList documents_;
};
