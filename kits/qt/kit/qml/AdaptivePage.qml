import QtQuick
import QtQuick.Controls.Basic
import QtQuick.Layouts

// A column that fills the available height and scrolls when it cannot fit, as in
// landscape, at large text sizes or with the on-screen keyboard open. It keeps
// the text cursor above the keyboard and brings a control that gets the focus
// from the keyboard into view.
Flickable {
    id: page

    required property Theme theme
    default property alias content: column.data
    readonly property real margin: theme.metrics.spaceLg
    // Height of this page hidden behind the keyboard, if the system did not
    // already shrink the window for it.
    property real keyboardOverlap: 0
    // Untyped: these expose platform members qmllint cannot see.
    readonly property var inputMethod: Qt.inputMethod
    readonly property var focusItem: Window.activeFocusItem

    contentWidth: width
    contentHeight: Math.max(height, column.implicitHeight + 2 * margin) + keyboardOverlap
    boundsBehavior: Flickable.StopAtBounds
    clip: true
    ScrollBar.vertical: ScrollBar {}

    function reveal() {
        if (!visible)
            return
        const keyboard = inputMethod.keyboardRectangle
        // Qt 6.12 reports this rectangle in physical pixels on Android.
        const scale = Qt.platform.os === "android" ? Screen.devicePixelRatio : 1
        const bottom = page.mapToItem(null, 0, page.height).y
        // Qt's iOS plugin pans the whole window while the cursor is hidden, and
        // then reports the keyboard shifted by that pan. The docked keyboard's
        // height does not shift, so measure from the bottom of the window.
        const top = Qt.platform.os === "ios" ? page.Window.height - keyboard.height
                                             : keyboard.y / scale
        keyboardOverlap = inputMethod.visible && keyboard.height > 0
            ? Math.max(0, Math.min(page.height, bottom - top)) : 0

        const item = focusItem
        // A click must not scroll: the control would move away under the pointer.
        if (!item || item.cursorRectangle === undefined && !item.visualFocus)
            return
        let ancestor = item
        while (ancestor && ancestor !== column)
            ancestor = ancestor.parent
        if (!ancestor)
            return
        const target = item.mapToItem(page.contentItem,
                                      item.cursorRectangle ?? Qt.rect(0, 0, item.width, item.height))
        const visibleHeight = page.height - keyboardOverlap
        // Qt iOS pans unless the cursor is at least 20 points above the keyboard.
        const clearance = Math.max(margin, 24)
        if (target.y < page.contentY + margin)
            page.contentY = Math.max(0, target.y - margin)
        else if (target.y + target.height > page.contentY + visibleHeight - clearance)
            page.contentY = Math.max(0, target.y + target.height + clearance - visibleHeight)
    }

    onHeightChanged: Qt.callLater(reveal)
    onFocusItemChanged: Qt.callLater(reveal)

    Connections {
        target: Qt.inputMethod
        function onKeyboardRectangleChanged() { Qt.callLater(page.reveal) }
        function onVisibleChanged() { Qt.callLater(page.reveal) }
        function onCursorRectangleChanged() { Qt.callLater(page.reveal) }
    }

    ColumnLayout {
        id: column

        x: page.margin
        y: page.margin
        width: page.width - 2 * page.margin
        height: page.contentHeight - page.keyboardOverlap - 2 * page.margin
        spacing: page.theme.metrics.spaceMd
    }
}
