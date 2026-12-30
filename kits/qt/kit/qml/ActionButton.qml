import QtQuick
import QtQuick.Controls.Basic
import QtQuick.Layouts

// A button whose text wraps. Only the most important one of a page is primary.
Button {
    id: button

    required property Theme theme
    property bool primary: false
    property bool danger: false
    // What a screen reader says, if the text alone is not clear.
    property string description: text

    Layout.minimumHeight: implicitHeight
    implicitHeight: Math.max(theme.metrics.touchTarget, contentItem.implicitHeight + topPadding + bottomPadding)
    leftPadding: theme.metrics.spaceMd
    rightPadding: theme.metrics.spaceMd
    focusPolicy: Qt.StrongFocus
    opacity: enabled ? 1 : 0.45
    Accessible.name: description

    contentItem: Label {
        text: button.text
        textFormat: Text.PlainText
        font: button.font
        wrapMode: Text.Wrap
        horizontalAlignment: Text.AlignHCenter
        verticalAlignment: Text.AlignVCenter
        color: button.primary ? button.theme.colors.accentForeground
                              : button.danger ? button.theme.colors.error : button.theme.colors.foreground
        Accessible.ignored: true
    }

    background: Rectangle {
        radius: button.theme.metrics.radius
        color: button.primary ? button.theme.colors.accent : button.theme.colors.surface
        border.width: button.primary ? 0 : 1
        border.color: button.theme.colors.border
        opacity: button.down ? 0.7 : button.hovered ? 0.88 : 1
    }

    FocusRing {
        theme: button.theme
        visible: button.visualFocus
    }
}
