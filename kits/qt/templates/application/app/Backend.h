#pragma once

#include "Checklist.h"
#include "store.h"

#include <QAbstractListModel>
#include <QUrl>
#include <QtQmlIntegration/qqmlintegration.h>

// The list as the window shows it, and every change of it.
class Backend final : public QAbstractListModel
{
    Q_OBJECT
    QML_ELEMENT
    QML_UNCREATABLE("Backend is provided by the application.")
    Q_PROPERTY(Problem problem READ problem NOTIFY problemChanged FINAL)
    Q_PROPERTY(QString dataFile READ dataFile CONSTANT FINAL)
    Q_PROPERTY(int count READ count NOTIFY countChanged FINAL)

public:
    enum Role { TextRole = Qt::UserRole, DoneRole };
    // Why the data can't be opened. Then nothing can be changed.
    enum Problem {
        NoProblem = int(nak::ReadStatus::Ok),
        Damaged = int(nak::ReadStatus::Invalid),
        Newer = int(nak::ReadStatus::Newer),
        InUse = int(nak::ReadStatus::InUse),
        Unreadable = int(nak::ReadStatus::Failed),
    };
    Q_ENUM(Problem)

    explicit Backend(const QString &folder, QObject *parent = nullptr);

    int rowCount(const QModelIndex &parent = {}) const override;
    QVariant data(const QModelIndex &index, int role) const override;
    QHash<int, QByteArray> roleNames() const override;

    Problem problem() const { return m_problem; }
    QString dataFile() const { return m_store.path(); }
    int count() const { return int(m_shown.size()); }

    Q_INVOKABLE void load();
    // False means that nothing was added, so the window keeps what the person typed.
    Q_INVOKABLE bool add(const QString &text);
    Q_INVOKABLE void setDone(int row, bool done);
    Q_INVOKABLE void remove(int row);

    Q_INVOKABLE QUrl suggestedBackup() const;
    Q_INVOKABLE void saveBackup(const QUrl &file);
    // Checks a backup and offers it. Only acceptBackup replaces the list.
    Q_INVOKABLE void readBackup(const QUrl &file);
    Q_INVOKABLE void acceptBackup();

signals:
    void problemChanged();
    void countChanged();
    void saved();
    void saveFailed();
    void backupSaved();
    void backupFailed();
    void backupRejected(bool newer);
    void backupOffered(int count);
    void backupRestored();

private:
    template<typename Edit>
    bool change(Edit edit);

    nak::Store<Checklist> m_store;
    // What the window shows. It follows the store only after a change is stored.
    QList<Item> m_shown;
    std::optional<Checklist> m_offered;
    Problem m_problem = NoProblem;
};
