use gpui::{
    App, Bounds, Context, FocusHandle, KeyBinding, TitlebarOptions, Window, WindowBounds,
    WindowOptions, actions, div, prelude::*, px, size,
};

#[path = "../templates/application/src/kit/appearance.rs"]
#[allow(dead_code)]
mod appearance;

use appearance::Palette;

actions!(counter, [Increment, Reset]);

struct Counter {
    count: u64,
    focus: FocusHandle,
}

impl Counter {
    fn increment(&mut self, cx: &mut Context<Self>) {
        self.count = self.count.saturating_add(1);
        cx.notify();
    }

    fn reset(&mut self, cx: &mut Context<Self>) {
        self.count = 0;
        cx.notify();
    }
}

impl Render for Counter {
    fn render(&mut self, window: &mut Window, cx: &mut Context<Self>) -> impl IntoElement {
        let palette = Palette::for_appearance(window.appearance());
        div()
            .key_context("Counter")
            .track_focus(&self.focus)
            .on_action(cx.listener(|this, _: &Increment, _, cx| this.increment(cx)))
            .on_action(cx.listener(|this, _: &Reset, _, cx| this.reset(cx)))
            .size_full()
            .flex()
            .flex_col()
            .items_center()
            .justify_center()
            .gap_4()
            .bg(palette.background)
            .text_color(palette.text)
            .child(div().text_size(px(48.0)).child(self.count.to_string()))
            .child(
                div()
                    .id("count")
                    .cursor_pointer()
                    .rounded_md()
                    .px_5()
                    .py_2()
                    .bg(palette.button)
                    .text_color(palette.button_text)
                    .hover(|style| style.bg(palette.button_hover))
                    .on_click(cx.listener(|this, _, _, cx| this.increment(cx)))
                    .child("Count"),
            )
            .child(
                div()
                    .text_sm()
                    .text_color(palette.muted_text)
                    .child("Space to count · R to reset"),
            )
    }
}

fn main() {
    gpui_platform::application().run(|cx: &mut App| {
        cx.bind_keys([
            KeyBinding::new("space", Increment, Some("Counter")),
            KeyBinding::new("r", Reset, Some("Counter")),
        ]);
        cx.on_window_closed(|cx, _| {
            if cx.windows().is_empty() {
                cx.quit();
            }
        })
        .detach();

        let bounds = Bounds::centered(None, size(px(420.0), px(320.0)), cx);
        let opening = cx.open_window(
            WindowOptions {
                window_bounds: Some(WindowBounds::Windowed(bounds)),
                titlebar: Some(TitlebarOptions {
                    title: Some("Counter".into()),
                    ..Default::default()
                }),
                ..Default::default()
            },
            |window, cx| {
                cx.new(|cx| {
                    let focus = cx.focus_handle();
                    focus.focus(window, cx);
                    cx.observe_window_appearance(window, |_, _, cx| cx.notify())
                        .detach();
                    Counter { count: 0, focus }
                })
            },
        );
        cx.spawn(async move |cx| match opening.await {
            Ok(_) => cx.update(|cx| cx.activate(true)),
            Err(error) => {
                eprintln!("Could not open Counter: {error:#}");
                cx.update(|cx| cx.quit());
            }
        })
        .detach();
    });
}
