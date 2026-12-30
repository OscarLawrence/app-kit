//! Draws every page without a screen: `cargo test pictures -- --ignored`, then look in `target/pictures`.

use std::{path::Path, sync::Arc};

use gpui::{HeadlessAppContext, px, size};
use gpui_base::Root;

use super::*;
use crate::kit::text::set_language;

/// The state that a picture shows.
type Prepare = fn(&mut Starter, &mut Window, &mut Context<Starter>);

const PAGES: [(&str, Prepare); 6] = [
    ("empty", |_, _, _| {}),
    ("list", |view, _, cx| fill(view, cx)),
    ("notice", |view, _, cx| {
        fill(view, cx);
        std::fs::remove_dir_all(view.path.as_ref().unwrap().parent().unwrap()).unwrap();
        view.change(|_| {}, cx);
    }),
    ("delete", |view, window, cx| {
        fill(view, cx);
        view.ask(Question::Delete(1), window, cx);
    }),
    ("restore", |view, window, cx| {
        fill(view, cx);
        view.offer_backup(Ok(Checklist::default()), window, cx);
    }),
    ("problem", |view, _, _| view.store = Err(ReadError::Invalid)),
];

fn fill(view: &mut Starter, cx: &mut Context<Starter>) {
    let items = [
        ("Bread", true),
        (
            "A long item that needs more than one line in a narrow window",
            false,
        ),
        (
            "Donaudampfschifffahrtsgesellschaftskapitänsmützenabzeichen",
            false,
        ),
    ];
    let items = items.map(|(text, done)| Item {
        text: text.into(),
        done,
    });
    assert!(view.change(|list| list.items = items.into(), cx));
}

#[test]
#[ignore = "needs a graphics driver"]
fn pictures() {
    let folder = Path::new(env!("CARGO_MANIFEST_DIR")).join("target/pictures");
    std::fs::create_dir_all(&folder).unwrap();
    // German words are longer, so they get the narrow window.
    for (width, name, language) in [(360., "narrow", "de"), (900., "wide", "en")] {
        set_language([language.to_owned()]);
        for (page, prepare) in PAGES {
            let mut cx = HeadlessAppContext::with_platform(
                Arc::new(gpui_renderer_wgpu::CosmicTextSystem::new("sans-serif")),
                Arc::new(()),
                gpui_platform::current_headless_renderer,
            );
            cx.update(crate::kit::widgets::init);
            let data = tempfile::tempdir().unwrap();
            let path = data.path().join("data.json");
            let window = cx
                .open_window(size(px(width), px(640.)), |window, cx| {
                    let view = cx.new(|cx| {
                        let mut view = Starter::new(Some(path), window, cx);
                        prepare(&mut view, window, cx);
                        view
                    });
                    cx.new(|cx| Root::new(view, window, cx))
                })
                .unwrap();
            cx.run_until_parked();
            let picture = cx.capture_screenshot(window.into()).unwrap();
            picture
                .save(folder.join(format!("{name}-{page}.png")))
                .unwrap();
        }
    }
}
