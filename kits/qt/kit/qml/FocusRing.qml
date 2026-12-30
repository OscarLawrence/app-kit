import QtQuick

// Shows which control has the keyboard focus. Put it into the control and bind visible to its visualFocus.
Rectangle {
    required property Theme theme

    anchors.fill: parent
    anchors.margins: -theme.metrics.spaceXs
    color: "transparent"
    border.color: theme.colors.focus
    border.width: 2
    radius: theme.metrics.radius + theme.metrics.spaceXs
}
