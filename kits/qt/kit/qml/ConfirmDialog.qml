import QtQuick
import QtQuick.Controls.Basic
import QtQuick.Layouts

// Asks before something that cannot be undone. Escape and Cancel change nothing, and Cancel has the focus.
Dialog {
    id: dialog

    required property Theme theme
    required property string confirmText
    property string text: ""

    modal: true
    anchors.centerIn: parent
    width: Math.min((parent?.width ?? 0) - 2 * theme.metrics.spaceLg, 440)
    height: Math.min((parent?.height ?? 0) - 2 * theme.metrics.spaceLg, implicitHeight)
    padding: theme.metrics.spaceXl
    closePolicy: Popup.CloseOnEscape
    header: null
    onOpened: cancel.forceActiveFocus(Qt.TabFocusReason)

    background: Rectangle {
        color: dialog.theme.colors.surface
        border.color: dialog.theme.colors.border
        radius: dialog.theme.metrics.radius
    }

    contentItem: ColumnLayout {
        spacing: dialog.theme.metrics.spaceLg
        Accessible.role: Accessible.Dialog
        Accessible.name: dialog.title

        // The buttons stay in reach when large text needs more room than the window has.
        ScrollView {
            id: scroller
            Layout.fillWidth: true
            Layout.fillHeight: true
            contentWidth: availableWidth
            clip: true

            ColumnLayout {
                width: scroller.availableWidth
                spacing: dialog.theme.metrics.spaceMd

                Label {
                    Layout.fillWidth: true
                    text: dialog.title
                    textFormat: Text.PlainText
                    wrapMode: Text.Wrap
                    font.pixelSize: dialog.theme.titleSize
                    font.weight: Font.DemiBold
                    Accessible.role: Accessible.Heading
                }

                Label {
                    Layout.fillWidth: true
                    visible: text !== ""
                    text: dialog.text
                    textFormat: Text.PlainText
                    wrapMode: Text.Wrap
                }
            }
        }

        RowLayout {
            Layout.fillWidth: true
            spacing: dialog.theme.metrics.spaceMd

            ActionButton {
                id: cancel
                objectName: "cancel"
                Layout.fillWidth: true
                Layout.preferredWidth: 1
                theme: dialog.theme
                text: qsTr("Cancel")
                onClicked: dialog.reject()
            }

            ActionButton {
                objectName: "confirm"
                Layout.fillWidth: true
                Layout.preferredWidth: 1
                theme: dialog.theme
                danger: true
                text: dialog.confirmText
                onClicked: dialog.accept()
            }
        }
    }
}
