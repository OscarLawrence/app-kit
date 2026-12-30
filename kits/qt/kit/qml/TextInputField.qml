import QtQuick
import QtQuick.Controls.Basic
import QtQuick.Layouts

// A text field with its label above.
ColumnLayout {
    id: field

    required property Theme theme
    required property string label
    property alias text: input.text
    property alias maximumLength: input.maximumLength
    property alias inputMethodHints: input.inputMethodHints

    signal accepted()

    function clear() {
        input.clear()
    }

    function focusInput() {
        input.forceActiveFocus(Qt.TabFocusReason)
    }

    Layout.fillWidth: true
    spacing: theme.metrics.spaceXs

    Label {
        Layout.fillWidth: true
        text: field.label
        textFormat: Text.PlainText
        wrapMode: Text.Wrap
        font.pixelSize: field.theme.secondarySize
        color: field.theme.colors.mutedForeground
        // The field itself has this name.
        Accessible.ignored: true
    }

    TextField {
        id: input
        objectName: field.objectName + "Input"
        Layout.fillWidth: true
        implicitHeight: Math.max(field.theme.metrics.touchTarget, contentHeight + topPadding + bottomPadding)
        verticalAlignment: Text.AlignVCenter
        color: field.theme.colors.foreground
        Accessible.name: field.label
        onAccepted: field.accepted()

        background: Rectangle {
            color: field.theme.colors.surface
            radius: field.theme.metrics.radius
            border.width: input.activeFocus ? 2 : 1
            border.color: input.activeFocus ? field.theme.colors.focus : field.theme.colors.border
        }
    }
}
