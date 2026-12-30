import QtQuick
import QtQuick.Controls.Basic
import QtQuick.Layouts

// Groups what belongs together in a column.
Control {
    id: card

    required property Theme theme
    default property alias content: column.data
    property color outline: theme.colors.border

    Layout.fillWidth: true
    padding: theme.metrics.spaceLg

    background: Rectangle {
        color: card.theme.colors.surface
        border.color: card.outline
        radius: card.theme.metrics.radius
    }

    contentItem: ColumnLayout {
        id: column
        spacing: card.theme.metrics.spaceMd
    }
}
