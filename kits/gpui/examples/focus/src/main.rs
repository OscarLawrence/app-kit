use std::{
    path::PathBuf,
    rc::Rc,
    time::{Duration, Instant},
};

use gpui::{
    App, Bounds, Context, Div, FocusHandle, KeyBinding, Stateful, Task, TitlebarOptions, Window,
    WindowBounds, WindowOptions, actions, div, prelude::*, px, size,
};

mod appearance;
mod preferences;
mod timer;

use appearance::Palette;
use preferences::{MAX_MINUTES, MIN_MINUTES, Preferences};
use timer::{Phase, State, Timer};

actions!(focus, [NextControl, PreviousControl, Activate, Reset]);

struct Focus {
    timer: Timer,
    preferences: Preferences,
    path: Option<PathBuf>,
    storage_error: Option<&'static str>,
    primary: FocusHandle,
    tick: Option<Task<()>>,
}

impl Focus {
    fn new(window: &mut Window, cx: &mut Context<Self>) -> Self {
        let path = Preferences::path();
        let (preferences, storage_error) = match path.as_deref().map(Preferences::load) {
            Some(Ok(preferences)) => (preferences, None),
            Some(Err(error)) => {
                eprintln!("Could not read Focus preferences: {error}");
                (Preferences::default(), Some("Could not read preferences."))
            }
            None => (
                Preferences::default(),
                Some("No preferences directory available."),
            ),
        };
        let primary = cx.focus_handle();
        primary.focus(window, cx);
        Self {
            timer: Timer::default(),
            preferences,
            path,
            storage_error,
            primary,
            tick: None,
        }
    }

    fn toggle(&mut self, cx: &mut Context<Self>) {
        self.timer.toggle(Instant::now(), self.preferences);
        self.tick = self.timer.is_running().then(|| {
            let executor = cx.background_executor().clone();
            let mut shown = self.timer.seconds(Instant::now(), self.preferences);
            cx.spawn(async move |entity, cx| {
                loop {
                    executor.timer(Duration::from_millis(100)).await;
                    let Ok(running) = entity.update(cx, |this, cx| {
                        let now = Instant::now();
                        this.timer.reconcile(now);
                        let seconds = this.timer.seconds(now, this.preferences);
                        let running = this.timer.is_running();
                        if seconds != shown || !running {
                            shown = seconds;
                            cx.notify();
                        }
                        running
                    }) else {
                        break;
                    };
                    if !running {
                        break;
                    }
                }
            })
        });
        cx.notify();
    }

    fn reset(&mut self, cx: &mut Context<Self>) {
        self.tick = None;
        self.timer.reset();
        cx.notify();
    }

    fn adjust(&mut self, phase: Phase, delta: i16, cx: &mut Context<Self>) {
        if self.timer.state != State::Idle {
            return;
        }
        let minutes = match phase {
            Phase::Focus => &mut self.preferences.focus_minutes,
            Phase::Break => &mut self.preferences.break_minutes,
        };
        *minutes = minutes
            .saturating_add_signed(delta)
            .clamp(MIN_MINUTES, MAX_MINUTES);
        self.storage_error = match self.path.as_deref() {
            Some(path) => self.preferences.save(path).err().map(|error| {
                eprintln!("Could not save Focus preferences: {error}");
                "Could not save preferences."
            }),
            None => Some("No preferences directory available."),
        };
        cx.notify();
    }

    fn duration_row(
        &self,
        phase: Phase,
        palette: &Palette,
        cx: &Context<Self>,
    ) -> impl IntoElement {
        let (label, minutes, less, more) = match phase {
            Phase::Focus => (
                "Focus duration",
                self.preferences.focus_minutes,
                "focus-less",
                "focus-more",
            ),
            Phase::Break => (
                "Break duration",
                self.preferences.break_minutes,
                "break-less",
                "break-more",
            ),
        };
        let editable = self.timer.state == State::Idle;
        div()
            .flex()
            .items_center()
            .justify_between()
            .gap_2()
            .child(div().flex_1().child(label))
            .child(button(
                less,
                "−",
                editable,
                false,
                palette,
                cx.listener(move |this, _: &(), _, cx| this.adjust(phase, -1, cx)),
            ))
            .child(
                div()
                    .w(px(76.))
                    .text_center()
                    .child(format!("{minutes} min")),
            )
            .child(button(
                more,
                "+",
                editable,
                false,
                palette,
                cx.listener(move |this, _: &(), _, cx| this.adjust(phase, 1, cx)),
            ))
    }
}

fn button(
    id: &'static str,
    label: &'static str,
    enabled: bool,
    primary: bool,
    palette: &Palette,
    action: impl Fn(&(), &mut Window, &mut App) + 'static,
) -> Stateful<Div> {
    let border = palette.muted_text;
    let hover = palette.button_hover;
    let button = div()
        .id(id)
        .rounded_md()
        .border_2()
        .border_color(palette.background)
        .px_3()
        .py_1()
        .text_center()
        .child(label);
    if !enabled {
        return button.text_color(palette.muted_text).opacity(0.55);
    }
    let action = Rc::new(action);
    button
        .tab_index(0)
        .cursor_pointer()
        .bg(if primary {
            palette.button
        } else {
            palette.background
        })
        .text_color(if primary {
            palette.button_text
        } else {
            palette.text
        })
        .hover(move |style| {
            if primary {
                style.bg(hover)
            } else {
                style.border_color(border)
            }
        })
        .focus_visible(move |style| style.border_color(border))
        .on_action({
            let action = action.clone();
            move |_: &Activate, window, cx| action(&(), window, cx)
        })
        .on_click(move |_, window, cx| action(&(), window, cx))
}

impl Render for Focus {
    fn render(&mut self, window: &mut Window, cx: &mut Context<Self>) -> impl IntoElement {
        let palette = Palette::for_appearance(window.appearance());
        let seconds = self.timer.seconds(Instant::now(), self.preferences);
        let phase = match self.timer.phase {
            Phase::Focus => "Focus",
            Phase::Break => "Break",
        };
        let (primary, status) = match (self.timer.state, self.timer.phase) {
            (State::Idle, _) => ("Start", "Ready"),
            (State::Running(_), _) => ("Pause", "Running"),
            (State::Paused(_), _) => ("Resume", "Paused"),
            (State::Complete, Phase::Focus) => ("Start break", "Focus complete"),
            (State::Complete, Phase::Break) => ("Start focus", "Break complete"),
        };
        div()
            .key_context("FocusTimer")
            .on_action(|_: &NextControl, window, cx| window.focus_next(cx))
            .on_action(|_: &PreviousControl, window, cx| window.focus_prev(cx))
            .on_action(cx.listener(|this, _: &Reset, window, cx| {
                this.reset(cx);
                this.primary.focus(window, cx);
            }))
            .size_full()
            .flex()
            .items_center()
            .justify_center()
            .px_6()
            .bg(palette.background)
            .text_color(palette.text)
            .child(
                div()
                    .w_full()
                    .max_w(px(398.))
                    .flex()
                    .flex_col()
                    .gap_3()
                    .child(
                        div()
                            .text_center()
                            .text_color(palette.muted_text)
                            .child(phase),
                    )
                    .child(
                        div()
                            .text_center()
                            .text_size(px(62.))
                            .line_height(px(70.))
                            .child(format!("{:02}:{:02}", seconds / 60, seconds % 60)),
                    )
                    .child(div().text_center().child(status))
                    .child(
                        div()
                            .flex()
                            .justify_center()
                            .gap_3()
                            .child(
                                button(
                                    "timer-toggle",
                                    primary,
                                    true,
                                    true,
                                    &palette,
                                    cx.listener(|this, _: &(), _, cx| this.toggle(cx)),
                                )
                                .track_focus(&self.primary)
                                .w(px(132.)),
                            )
                            .child(button(
                                "timer-reset",
                                "Reset",
                                true,
                                false,
                                &palette,
                                cx.listener(|this, _: &(), _, cx| this.reset(cx)),
                            )),
                    )
                    .child(
                        div()
                            .border_t_1()
                            .border_color(palette.muted_text)
                            .pt_2()
                            .child(self.duration_row(Phase::Focus, &palette, cx))
                            .child(self.duration_row(Phase::Break, &palette, cx)),
                    )
                    .child(
                        div()
                            .text_sm()
                            .text_center()
                            .text_color(palette.muted_text)
                            .child(
                                self.storage_error
                                    .unwrap_or("Tab to move · Enter to activate · R to reset"),
                            ),
                    ),
            )
    }
}

fn main() {
    gpui_platform::application().run(|cx: &mut App| {
        cx.bind_keys([
            KeyBinding::new("enter", Activate, Some("FocusTimer")),
            KeyBinding::new("space", Activate, Some("FocusTimer")),
            KeyBinding::new("tab", NextControl, Some("FocusTimer")),
            KeyBinding::new("shift-tab", PreviousControl, Some("FocusTimer")),
            KeyBinding::new("r", Reset, Some("FocusTimer")),
        ]);
        cx.on_window_closed(|cx, _| {
            if cx.windows().is_empty() {
                cx.quit();
            }
        })
        .detach();

        let bounds = Bounds::centered(None, size(px(446.0), px(382.0)), cx);
        let opening = cx.open_window(
            WindowOptions {
                window_bounds: Some(WindowBounds::Windowed(bounds)),
                titlebar: Some(TitlebarOptions {
                    title: Some("Focus".into()),
                    ..Default::default()
                }),
                ..Default::default()
            },
            |window, cx| {
                cx.new(|cx| {
                    cx.observe_window_appearance(window, |_, _, cx| cx.notify())
                        .detach();
                    Focus::new(window, cx)
                })
            },
        );
        cx.spawn(async move |cx| match opening.await {
            Ok(_) => cx.update(|cx| cx.activate(true)),
            Err(error) => {
                eprintln!("Could not open Focus: {error:#}");
                cx.update(|cx| cx.quit());
            }
        })
        .detach();
    });
}
