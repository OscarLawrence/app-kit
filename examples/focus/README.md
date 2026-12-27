# Focus

A local focus and break timer for the Linux desktop. Use Rust 1.100.1 or
later and a graphical session.

```sh
cargo build --locked
cargo test --locked
cargo run --locked
```

Use **Start**, **Pause**, **Resume**, and **Reset** to control the timer.
**Tab** and **Shift+Tab** move between controls. **Enter** or **Space**
activates the focused control, and **R** resets to an idle focus interval.
When an interval completes, choose **Start break** or **Start focus** to
continue.

Use the duration controls while idle to set each interval to 1–120 minutes.
Defaults are 25 minutes for focus and 5 for breaks. Focus saves changes to
`$XDG_CONFIG_HOME/gpui-focus/preferences.conf`, or
`~/.config/gpui-focus/preferences.conf` when no absolute XDG config directory
is set. A cold launch restores durations and starts idle.
