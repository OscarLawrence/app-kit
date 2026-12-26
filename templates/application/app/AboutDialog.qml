import QtQuick
import QtQuick.Controls.Basic
import QtQuick.Layouts
import NativeAppKit.Controls

// Licenses and notices. Qt's license asks for its notice wherever the app
// shows copyright information.
Dialog {
    id: dialog

    required property Theme theme

    modal: true
    anchors.centerIn: parent
    width: Math.min(parent.width - theme.metrics.spaceMd * 2, 640)
    height: Math.min(parent.height - theme.metrics.spaceMd * 2, 560)
    padding: theme.metrics.spaceMd
    closePolicy: Popup.CloseOnEscape
    onOpened: chooser.forceActiveFocus(Qt.TabFocusReason)

    AboutInfo {
        id: about
    }

    background: Rectangle {
        color: dialog.theme.colors.background
        border.color: dialog.theme.colors.foreground
        radius: dialog.theme.metrics.radiusSmall
    }

    contentItem: ColumnLayout {
        spacing: dialog.theme.metrics.spaceSm
        Accessible.role: Accessible.Pane
        Accessible.name: qsTr("About and licenses")

        // One scrolling column, so that large text and small windows keep
        // everything reachable.
        ScrollView {
            id: scroller
            Layout.fillWidth: true
            Layout.fillHeight: true
            Layout.minimumHeight: dialog.theme.metrics.controlHeight
            contentWidth: availableWidth
            clip: true

            ColumnLayout {
                width: scroller.availableWidth
                spacing: dialog.theme.metrics.spaceSm

                Label {
                    objectName: "aboutSummary"
                    Layout.fillWidth: true
                    wrapMode: Text.Wrap
                    textFormat: Text.PlainText
                    color: dialog.theme.colors.foreground
                    text: [
                        qsTr("Version %1").arg(about.version),
                        about.copyrightHolder ? qsTr("Copyright %1").arg(about.copyrightHolder) : "",
                        qsTr("App license: %1").arg(about.appLicense),
                        about.commercialQt ? qsTr("Uses Qt %1 under a commercial license.").arg(about.qtVersion)
                                           : qsTr("Uses Qt %1 under the GNU LGPL version 3.").arg(about.qtVersion),
                        qsTr("Components: %1").arg(about.components.join(", "))
                    ].filter(line => line !== "").join("\n")
                }

                ComboBox {
                    id: chooser
                    objectName: "aboutDocument"
                    Layout.fillWidth: true
                    Layout.minimumHeight: dialog.theme.metrics.controlHeight
                    model: about.documents
                    Accessible.name: qsTr("Document")
                }

                TextArea {
                    objectName: "aboutText"
                    Layout.fillWidth: true
                    readOnly: true
                    selectByKeyboard: true
                    wrapMode: TextEdit.Wrap
                    textFormat: TextEdit.PlainText
                    color: dialog.theme.colors.foreground
                    text: about.document(chooser.currentIndex)
                    Accessible.name: chooser.currentText
                }
            }
        }

        Button {
            objectName: "aboutClose"
            Layout.alignment: Qt.AlignRight
            Layout.minimumHeight: dialog.theme.metrics.controlHeight
            focusPolicy: Qt.StrongFocus
            text: qsTr("Close")
            onClicked: dialog.close()
        }
    }
}
