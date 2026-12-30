#pragma once

#include <QByteArray>
#include <QJsonValue>
#include <QString>

#include <memory>
#include <optional>

class QLockFile;

namespace nak {

// Keeps the data of an app in one JSON file, in the format of its backups. A data type T has:
//   static constexpr char app[]     marks the files of this app; never change it once people use the app
//   static constexpr int version    raise it when the format changes, and convert older files in fromJson
//   static std::optional<T> fromJson(const QJsonValue &json, int version)    empty if anything is wrong
//   QJsonValue toJson() const

enum class ReadStatus {
    Ok,
    Invalid, // Damaged, or not a file of this app.
    Newer,   // Written by a newer version of the app.
    InUse,   // Another window has the data open.
    Failed,  // The file could not be read.
};

struct DataFile {
    ReadStatus status = ReadStatus::Invalid;
    int version = 0;
    QJsonValue data;
};

[[nodiscard]] DataFile parseDataFile(const QByteArray &json, const QString &app, int version);
[[nodiscard]] QByteArray writeDataFile(const QString &app, int version, const QJsonValue &data);

template<typename T>
[[nodiscard]] QByteArray createBackup(const T &data)
{
    return writeDataFile(QString::fromLatin1(T::app), T::version, data.toJson());
}

// Checks the whole backup without changing anything.
template<typename T>
[[nodiscard]] ReadStatus parseBackup(const QByteArray &json, T &data)
{
    const auto file = parseDataFile(json, QString::fromLatin1(T::app), T::version);
    if (file.status != ReadStatus::Ok)
        return file.status;
    auto parsed = T::fromJson(file.data, file.version);
    if (!parsed)
        return ReadStatus::Invalid;
    data = std::move(*parsed);
    return ReadStatus::Ok;
}

// The file and its lock. Use Store.
class LockedFile
{
public:
    explicit LockedFile(const QString &folder);
    ~LockedFile();

    // Takes the lock and reads the file. A missing file leaves bytes null.
    [[nodiscard]] ReadStatus open(QByteArray &bytes);
    void close();
    [[nodiscard]] QString save(const QByteArray &bytes) const;
    [[nodiscard]] QString path() const;

private:
    QString m_folder;
    std::unique_ptr<QLockFile> m_lock;
};

template<typename T>
class Store
{
public:
    explicit Store(const QString &folder) : m_file(folder) {}

    // While the data is open, no second window can open it and overwrite its changes. A file that
    // can't be read stays as it is, and nothing can be changed.
    [[nodiscard]] ReadStatus open()
    {
        QByteArray bytes;
        auto status = m_file.open(bytes);
        if (status == ReadStatus::Ok && !bytes.isNull())
            status = parseBackup(bytes, m_data);
        if (status != ReadStatus::Ok)
            m_file.close();
        return status;
    }

    [[nodiscard]] const T &data() const { return m_data; }
    [[nodiscard]] QString path() const { return m_file.path(); }

    // Changes a copy and stores it. An empty result means success; otherwise the data stays as it was.
    template<typename Edit>
    [[nodiscard]] QString change(Edit edit)
    {
        auto next = m_data;
        edit(next);
        const auto error = m_file.save(createBackup(next));
        if (error.isEmpty())
            m_data = std::move(next);
        return error;
    }

private:
    LockedFile m_file;
    T m_data;
};

} // namespace nak
