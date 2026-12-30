#include "Checklist.h"

#include <QJsonArray>
#include <QJsonObject>

using namespace Qt::StringLiterals;

QString Checklist::itemText(const QString &input)
{
    const auto text = input.trimmed();
    return text.size() <= maxText ? text : QString();
}

// Anything missing, extra or out of range makes the whole list invalid.
std::optional<Checklist> Checklist::fromJson(const QJsonValue &json, int)
{
    const auto object = json.toObject();
    if (object.size() != 1 || !object.value("items"_L1).isArray())
        return {};
    Checklist list;
    const auto items = object.value("items"_L1).toArray();
    for (const auto &value : items) {
        const auto item = value.toObject();
        const auto text = item.value("text"_L1).toString();
        const auto done = item.value("done"_L1);
        if (item.size() != 2 || text.isEmpty() || itemText(text) != text || !done.isBool())
            return {};
        list.items.append({text, done.toBool()});
    }
    return list;
}

QJsonValue Checklist::toJson() const
{
    QJsonArray array;
    for (const auto &item : items)
        array.append(QJsonObject{{u"text"_s, item.text}, {u"done"_s, item.done}});
    return QJsonObject{{u"items"_s, array}};
}
