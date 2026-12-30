#include "Backend.h"

#include "application.h"
#include "document_io.h"

#include <QDate>
#include <QStandardPaths>

#include <utility>

using namespace Qt::StringLiterals;

namespace {
constexpr qint64 maxBackupBytes = 64 * 1024 * 1024;
}

Backend::Backend(const QString &folder, QObject *parent) : QAbstractListModel(parent), m_store(folder)
{
    load();
}

int Backend::rowCount(const QModelIndex &parent) const
{
    return parent.isValid() ? 0 : count();
}

QVariant Backend::data(const QModelIndex &index, int role) const
{
    if (!checkIndex(index, CheckIndexOption::IndexIsValid))
        return {};
    const auto &item = m_shown[index.row()];
    return role == TextRole ? QVariant(item.text) : role == DoneRole ? QVariant(item.done) : QVariant();
}

QHash<int, QByteArray> Backend::roleNames() const
{
    return {{TextRole, "text"}, {DoneRole, "done"}};
}

void Backend::load()
{
    const auto status = m_store.open();
    if (status != nak::ReadStatus::Ok)
        qCWarning(nak::kitLog) << "data.open:" << Problem(status) << m_store.path();
    beginResetModel();
    m_shown = m_store.data().items;
    endResetModel();
    m_problem = Problem(status);
    emit problemChanged();
    emit countChanged();
}

template<typename Edit>
bool Backend::change(Edit edit)
{
    const auto error = m_store.change(edit);
    if (!error.isEmpty()) {
        qCWarning(nak::kitLog).noquote() << "data.save:" << error;
        emit saveFailed();
        return false;
    }
    emit saved();
    return true;
}

bool Backend::add(const QString &text)
{
    const Item item{Checklist::itemText(text)};
    if (item.text.isEmpty() || !change([&](Checklist &list) { list.items.append(item); }))
        return false;
    beginInsertRows({}, count(), count());
    m_shown = m_store.data().items;
    endInsertRows();
    emit countChanged();
    return true;
}

void Backend::setDone(int row, bool done)
{
    if (row < 0 || row >= count() || !change([&](Checklist &list) { list.items[row].done = done; }))
        return;
    m_shown = m_store.data().items;
    emit dataChanged(index(row), index(row), {DoneRole});
}

void Backend::remove(int row)
{
    if (row < 0 || row >= count() || !change([&](Checklist &list) { list.items.removeAt(row); }))
        return;
    beginRemoveRows({}, row, row);
    m_shown = m_store.data().items;
    endRemoveRows();
    emit countChanged();
}

QUrl Backend::suggestedBackup() const
{
    const auto folder = QStandardPaths::writableLocation(QStandardPaths::DocumentsLocation);
    return QUrl::fromLocalFile(u"%1/%2-%3.json"_s.arg(folder, QLatin1StringView(Checklist::app),
                                                     QDate::currentDate().toString(Qt::ISODate)));
}

void Backend::saveBackup(const QUrl &file)
{
    const auto json = nak::createBackup(m_store.data());
    // A local file is replaced only once the new one is complete, so an older backup survives a failure.
    const auto error = file.isLocalFile() ? nak::atomicSave(file.toLocalFile(), json)
                                          : nak::exportDocument(file, json);
    if (error.isEmpty()) {
        emit backupSaved();
        return;
    }
    qCWarning(nak::kitLog).noquote() << "backup.save:" << error;
    emit backupFailed();
}

void Backend::readBackup(const QUrl &file)
{
    m_offered.reset();
    const auto read = nak::readDocument(file, maxBackupBytes);
    if (!read.error.isEmpty())
        qCWarning(nak::kitLog).noquote() << "backup.read:" << read.error;
    Checklist backup;
    const auto status = nak::parseBackup(read.bytes, backup);
    if (status != nak::ReadStatus::Ok) {
        emit backupRejected(status == nak::ReadStatus::Newer);
        return;
    }
    m_offered = backup;
    emit backupOffered(int(backup.items.size()));
}

void Backend::acceptBackup()
{
    const auto offered = std::exchange(m_offered, std::nullopt);
    if (!offered || !change([&](Checklist &list) { list = *offered; }))
        return;
    beginResetModel();
    m_shown = m_store.data().items;
    endResetModel();
    emit countChanged();
    emit backupRestored();
}
