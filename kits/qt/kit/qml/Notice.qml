import QtQuick
import QtQuick.Controls.Basic
import QtQuick.Layouts

// Says what just happened, such as a failed save. It is visible while it has a text.
Card {
    id: notice

    property string text: ""
    property bool isError: false

    function say(text: string, isError: bool) {
        notice.isError = isError
        notice.text = text
    }

    function clear() {
        text = ""
    }

    visible: text !== ""
    outline: isError ? theme.colors.error : theme.colors.success
    Accessible.role: Accessible.AlertMessage
    Accessible.name: text

    RowLayout {
        Layout.fillWidth: true
        spacing: notice.theme.metrics.spaceMd

        Label {
            Layout.fillWidth: true
            text: notice.text
            textFormat: Text.PlainText
            wrapMode: Text.Wrap
            Accessible.ignored: true
        }

        ActionButton {
            objectName: notice.objectName + "Close"
            theme: notice.theme
            text: qsTr("Close")
            onClicked: notice.clear()
        }
    }
}
