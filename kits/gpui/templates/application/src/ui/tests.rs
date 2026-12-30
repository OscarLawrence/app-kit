//! Uses the app in a window that is not on the screen: clicks, types and presses keys.

use gpui::{
    KeyDownEvent, KeyUpEvent, Keystroke, Modifiers, TestAppContext, VisualTestContext, px, size,
};
use gpui_base::Root;

use super::*;

struct App<'a> {
    view: Entity<Starter>,
    cx: &'a mut VisualTestContext,
    folder: tempfile::TempDir,
}

fn start(cx: &mut TestAppContext) -> App<'_> {
    cx.update(crate::kit::widgets::init);
    let folder = tempfile::tempdir().unwrap();
    let path = folder.path().join("data.json");
    let mut view = None;
    let (_, cx) = cx.add_window_view(|window, cx| {
        let starter = cx.new(|cx| Starter::new(Some(path), window, cx));
        view = Some(starter.clone());
        Root::new(starter, window, cx)
    });
    let mut app = App {
        view: view.unwrap(),
        cx,
        folder,
    };
    app.draw();
    app
}

impl App<'_> {
    fn draw(&mut self) {
        self.cx.run_until_parked();
        self.cx.update(|window, cx| window.draw(cx).clear(cx));
    }

    fn shows(&mut self, id: &'static str) -> bool {
        self.cx.debug_bounds(id).is_some()
    }

    fn click(&mut self, id: &'static str) {
        let bounds = self.cx.debug_bounds(id);
        let center = bounds.unwrap_or_else(|| panic!("no {id}")).center();
        self.cx.simulate_click(center, Modifiers::default());
        self.draw();
    }

    /// Presses and releases a key. A button reacts to the release.
    fn press(&mut self, key: &'static str) {
        let keystroke = Keystroke::parse(key).unwrap();
        self.cx.simulate_event(KeyDownEvent {
            keystroke: keystroke.clone(),
            is_held: false,
            prefer_character_input: false,
        });
        self.cx.simulate_event(KeyUpEvent { keystroke });
        self.draw();
    }

    fn add(&mut self, text: &str) {
        self.click("new-item");
        self.cx.simulate_input(text);
        self.click("add");
    }

    fn items(&self) -> Vec<Item> {
        self.cx.read(|cx| {
            let store = self.view.read(cx).store.as_ref().unwrap();
            store.data().items.clone()
        })
    }
}

#[gpui::test]
fn adds_ticks_and_deletes_an_item(cx: &mut TestAppContext) {
    let mut app = start(cx);
    app.add("Bread");
    app.click("item-0");
    assert!(app.items()[0].done);
    let stored = store::read::<Checklist>(&app.folder.path().join("data.json")).unwrap();
    assert_eq!(stored.items, app.items());

    app.click("delete-0");
    app.press("escape");
    assert!(!app.shows("confirm"));
    assert_eq!(app.items().len(), 1);
    app.click("delete-0");
    app.click("confirm");
    assert!(app.items().is_empty());
}

#[gpui::test]
fn a_failed_save_is_shown_and_keeps_the_text(cx: &mut TestAppContext) {
    let mut app = start(cx);
    let folder = app.folder.path().to_owned();
    std::fs::remove_dir_all(&folder).unwrap();
    app.add("Bread");
    assert!(app.items().is_empty());
    assert!(app.shows("notice"));

    std::fs::create_dir(&folder).unwrap();
    app.click("add");
    assert_eq!(app.items()[0].text, "Bread");
    assert!(!app.shows("notice"));
}

#[gpui::test]
fn restoring_asks_first(cx: &mut TestAppContext) {
    let mut app = start(cx);
    app.add("Bread");
    for (answer, left) in [("cancel", 1), ("confirm", 0)] {
        app.view.clone().update_in(app.cx, |view, window, cx| {
            view.offer_backup(Ok(Checklist::default()), window, cx);
        });
        app.draw();
        app.click(answer);
        assert_eq!(app.items().len(), left);
    }
}

#[gpui::test]
fn the_keyboard_alone_is_enough(cx: &mut TestAppContext) {
    let mut app = start(cx);
    app.press("tab");
    app.cx.simulate_input("Bread");
    app.press("enter");
    // Past the button that adds.
    app.press("tab");
    app.press("tab");
    app.press("space");
    assert!(app.items()[0].done);
    app.press("tab");
    app.press("enter");
    assert!(app.shows("confirm"));
    // The first button is Cancel.
    app.press("tab");
    app.press("tab");
    app.press("enter");
    assert!(app.items().is_empty());
}

#[gpui::test]
fn the_keyboard_focus_stays_in_view(cx: &mut TestAppContext) {
    let mut app = start(cx);
    app.view.update(app.cx, |view, cx| {
        let items = (0..20).map(|index| Item {
            text: format!("Item {index}"),
            done: false,
        });
        view.change(|list| list.items.extend(items), cx);
    });
    let height = px(400.);
    app.cx.simulate_resize(size(px(360.), height));
    app.draw();
    let last = |app: &mut App| app.cx.debug_bounds("restore-backup").unwrap().bottom();
    assert!(last(&mut app) > height);
    // The field, the button that adds, two for each item and two for the backup.
    for _ in 0..44 {
        app.press("tab");
    }
    assert!(last(&mut app) <= height);
}
