use gpui::{App, Bounds, TitlebarOptions, WindowBounds, WindowOptions, prelude::*, px, size};
use gpui_base::Root;

mod checklist;
mod german;
mod kit;
mod ui;

/// The name shown to people.
const APP_NAME: &str = "@STRING_NAME@";

fn main() {
    kit::text::set_language(sys_locale::get_locales());
    gpui_platform::application().run(|cx: &mut App| {
        kit::widgets::init(cx);
        cx.on_window_closed(|cx, _| {
            if cx.windows().is_empty() {
                cx.quit();
            }
        })
        .detach();

        let bounds = Bounds::centered(None, size(px(640.), px(640.)), cx);
        let opening = cx.open_window(
            WindowOptions {
                window_bounds: Some(WindowBounds::Windowed(bounds)),
                window_min_size: Some(size(px(360.), px(360.))),
                titlebar: Some(TitlebarOptions {
                    title: Some(APP_NAME.into()),
                    ..Default::default()
                }),
                app_id: Some(env!("CARGO_PKG_NAME").into()),
                ..Default::default()
            },
            |window, cx| {
                let path = kit::store::default_path::<checklist::Checklist>();
                let view = cx.new(|cx| ui::Starter::new(path, window, cx));
                // Tab and dialogs need this as the first view.
                cx.new(|cx| Root::new(view, window, cx))
            },
        );
        cx.spawn(async move |cx| match opening.await {
            Ok(_) => cx.update(|cx| cx.activate(true)),
            Err(error) => {
                eprintln!("Could not open {APP_NAME}: {error:#}");
                cx.update(|cx| cx.quit());
            }
        })
        .detach();
    });
}
