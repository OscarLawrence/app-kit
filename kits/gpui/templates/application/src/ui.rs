//! The window: what the person sees, and every change of the data.

use std::path::{Path, PathBuf};

use gpui::{
    Context, Entity, FocusHandle, PathPromptOptions, ScrollHandle, SharedString, Window,
    WindowAppearance, div, prelude::*, relative,
};
use gpui_base::{
    Dialog,
    input::{Enter, InputState},
};

use crate::{
    checklist::{Checklist, Item, item_text},
    kit::{
        appearance::Palette,
        store::{self, Data, ReadError, Store},
        text::{fill, t},
        widgets::{
            Kind, apply_palette, button, card, checkbox, confirm_dialog, field, heading, label,
            muted, notice, page,
        },
    },
};

/// A question that has to be answered before anything else.
enum Question {
    Delete(usize),
    Restore(Checklist),
}

pub struct Starter {
    path: Option<PathBuf>,
    /// While the data can't be opened, nothing can be changed.
    store: Result<Store<Checklist>, ReadError>,
    input: Entity<InputState>,
    question: Option<Question>,
    question_focus: FocusHandle,
    notice: Option<Notice>,
    scroll: ScrollHandle,
}

struct Notice {
    text: SharedString,
    is_error: bool,
}

fn open(path: Option<&Path>) -> Result<Store<Checklist>, ReadError> {
    let missing = || ReadError::Io(std::io::Error::other("set HOME or XDG_DATA_HOME"));
    Store::open(path.ok_or_else(missing)?)
        .inspect_err(|error| eprintln!("Could not open the data: {error:?}"))
}

impl Starter {
    pub fn new(path: Option<PathBuf>, window: &mut Window, cx: &mut Context<Self>) -> Self {
        cx.observe_window_appearance(window, |_, _, cx| cx.notify())
            .detach();
        let input = cx.new(|cx| InputState::new(window, cx));
        Self {
            store: open(path.as_deref()),
            path,
            input,
            question: None,
            question_focus: cx.focus_handle(),
            notice: None,
            scroll: ScrollHandle::new(),
        }
    }

    fn say(&mut self, text: &'static str, is_error: bool, cx: &mut Context<Self>) {
        self.notice = Some(Notice {
            text: text.into(),
            is_error,
        });
        // The notice is at the top.
        self.scroll.set_offset(Default::default());
        cx.notify();
    }

    fn ask(&mut self, question: Question, window: &mut Window, cx: &mut Context<Self>) {
        self.question = Some(question);
        self.question_focus.focus(window, cx);
        cx.notify();
    }

    fn close_question(&mut self, window: &mut Window, cx: &mut Context<Self>) {
        self.question = None;
        let input = self.input.read(cx).presentation().focus_handle().clone();
        input.focus(window, cx);
        cx.notify();
    }

    /// Shows the new state only once it is stored, and says so if storing failed.
    fn change(&mut self, edit: impl FnOnce(&mut Checklist), cx: &mut Context<Self>) -> bool {
        let Ok(store) = &mut self.store else {
            return false;
        };
        self.notice = None;
        cx.notify();
        match store.change(edit) {
            Ok(()) => true,
            Err(error) => {
                eprintln!("Could not save the data: {error}");
                self.say(
                    t("This wasn't saved. Check the free space and try again."),
                    true,
                    cx,
                );
                false
            }
        }
    }

    fn add(&mut self, window: &mut Window, cx: &mut Context<Self>) {
        let Some(text) = item_text(&self.input.read(cx).value()) else {
            return;
        };
        // What the person typed stays if storing fails.
        if self.change(|list| list.items.push(Item { text, done: false }), cx) {
            self.input
                .update(cx, |input, cx| input.set_value("", window, cx));
        }
    }

    fn confirm(&mut self, window: &mut Window, cx: &mut Context<Self>) {
        let question = self.question.take();
        self.close_question(window, cx);
        match question {
            Some(Question::Delete(index)) => {
                self.change(
                    |list| {
                        list.items.remove(index);
                    },
                    cx,
                );
            }
            Some(Question::Restore(backup)) => {
                if self.change(|list| *list = backup, cx) {
                    self.say(t("Backup restored."), false, cx);
                }
            }
            None => {}
        }
    }

    fn save_backup(&mut self, cx: &mut Context<Self>) {
        let Ok(store) = &self.store else {
            return;
        };
        let data = store.data().clone();
        let folder = std::env::home_dir().unwrap_or_default();
        let name = format!("{}-backup.json", Checklist::APP);
        let chosen = cx.prompt_for_new_path(&folder, Some(&name));
        cx.spawn(async move |this, cx| {
            let result = match chosen.await {
                Ok(Ok(Some(path))) => cx
                    .background_spawn(async move { store::write(&path, &data) })
                    .await
                    .map_err(|error| error.to_string()),
                Ok(Err(error)) => Err(error.to_string()),
                Ok(Ok(None)) | Err(_) => return,
            };
            this.update(cx, |this, cx| match result {
                Ok(()) => this.say(t("Backup saved."), false, cx),
                Err(error) => {
                    eprintln!("Could not save the backup: {error}");
                    this.say(t("The backup wasn't saved."), true, cx);
                }
            })
            .ok();
        })
        .detach();
    }

    fn choose_backup(&mut self, window: &mut Window, cx: &mut Context<Self>) {
        let chosen = cx.prompt_for_paths(PathPromptOptions {
            files: true,
            directories: false,
            multiple: false,
            prompt: None,
        });
        cx.spawn_in(window, async move |this, cx| {
            let result = match chosen.await {
                Ok(Ok(Some(paths))) => {
                    let Some(path) = paths.into_iter().next() else {
                        return;
                    };
                    cx.background_spawn(async move { store::read(&path) }).await
                }
                Ok(Err(error)) => Err(ReadError::Io(std::io::Error::other(error.to_string()))),
                Ok(Ok(None)) | Err(_) => return,
            };
            this.update_in(cx, |this, window, cx| this.offer_backup(result, window, cx))
                .ok();
        })
        .detach();
    }

    /// Asks before a backup that was read completely replaces anything.
    fn offer_backup(
        &mut self,
        backup: Result<Checklist, ReadError>,
        window: &mut Window,
        cx: &mut Context<Self>,
    ) {
        match backup {
            Ok(backup) => {
                self.notice = None;
                self.ask(Question::Restore(backup), window, cx);
            }
            Err(ReadError::Newer) => self.say(
                t("This backup comes from a newer version of the app. Nothing was changed."),
                true,
                cx,
            ),
            Err(error) => {
                eprintln!("Could not read the backup: {error:?}");
                self.say(
                    t("This file can't be read or isn't a backup of this app. Nothing was changed."),
                    true,
                    cx,
                );
            }
        }
    }

    fn unreadable_page(
        &self,
        error: &ReadError,
        palette: &Palette,
        cx: &mut Context<Self>,
    ) -> gpui::Stateful<gpui::Div> {
        let reason = match error {
            ReadError::InUse => t("The app is already open in another window."),
            ReadError::Newer => t("The data comes from a newer version of the app."),
            ReadError::Invalid => t("The file with your data is damaged. It was not changed."),
            ReadError::Io(_) => t("The file with your data can't be opened. It was not changed."),
        };
        card("problem", palette)
            .child(label(reason))
            .children(
                self.path
                    .as_ref()
                    .map(|path| muted(path.display().to_string(), palette)),
            )
            .child(
                button("retry", t("Try again"), Kind::Primary, palette).on_click(cx.listener(
                    |this, _, _, cx| {
                        this.store = open(this.path.as_deref());
                        cx.notify();
                    },
                )),
            )
    }

    fn question_dialog(
        &self,
        list: &Checklist,
        palette: &Palette,
        cx: &mut Context<Self>,
    ) -> Option<Dialog> {
        let (title, details, action) = match self.question.as_ref()? {
            Question::Delete(index) => (
                t("Delete this item?"),
                vec![list.items[*index].text.clone().into()],
                t("Delete"),
            ),
            Question::Restore(backup) => (
                t("Replace the whole list?"),
                vec![
                    fill("Items now: {count}", &[("count", &list.items.len())]).into(),
                    fill(
                        "Items in the backup: {count}",
                        &[("count", &backup.items.len())],
                    )
                    .into(),
                    t("This can't be undone.").into(),
                ],
                t("Replace"),
            ),
        };
        let cancel = button("cancel", t("Cancel"), Kind::Normal, palette)
            .on_click(cx.listener(|this, _, window, cx| this.close_question(window, cx)));
        let confirm = button("confirm", action, Kind::Danger, palette)
            .on_click(cx.listener(|this, _, window, cx| this.confirm(window, cx)));
        let close = cx.listener(|this, _, window, cx| this.close_question(window, cx));
        Some(
            confirm_dialog(
                title,
                details,
                cancel,
                confirm,
                &self.question_focus,
                palette,
                cx,
            )
            .on_close(close),
        )
    }

    fn item_row(
        &self,
        index: usize,
        item: &Item,
        palette: &Palette,
        cx: &mut Context<Self>,
    ) -> gpui::Div {
        let view = cx.entity();
        div()
            .flex()
            .items_center()
            .gap_2()
            .child(
                checkbox(
                    format!("item-{index}"),
                    item.text.clone(),
                    item.done,
                    palette,
                )
                .flex_1()
                .on_change(move |_, _, _, cx| {
                    view.update(cx, |this, cx| {
                        this.change(|list| list.items[index].done ^= true, cx);
                    });
                }),
            )
            .child(
                button(
                    format!("delete-{index}"),
                    t("Delete"),
                    Kind::Danger,
                    palette,
                )
                .accessibility_label(fill("Delete {item}", &[("item", &item.text)]))
                .on_click(cx.listener(move |this, _, window, cx| {
                    this.ask(Question::Delete(index), window, cx);
                })),
            )
    }

    fn list_page(
        &self,
        list: &Checklist,
        palette: &Palette,
        window: &Window,
        cx: &mut Context<Self>,
    ) -> gpui::Div {
        let new_item = div()
            .flex()
            .items_end()
            .gap_2()
            .on_action(cx.listener(|this, _: &Enter, window, cx| this.add(window, cx)))
            .child(field("new-item", t("New item"), &self.input, palette, window, cx).flex_1())
            .child(
                button("add", t("Add"), Kind::Primary, palette)
                    .on_click(cx.listener(|this, _, window, cx| this.add(window, cx))),
            );
        let items = list.items.iter().enumerate();
        let backup = div()
            .flex()
            // Below each other if long words need the room.
            .flex_wrap()
            .gap_2()
            .child(
                button("save-backup", t("Save backup"), Kind::Normal, palette)
                    .flex_auto()
                    .on_click(cx.listener(|this, _, _, cx| this.save_backup(cx))),
            )
            .child(
                button("restore-backup", t("Restore backup"), Kind::Normal, palette)
                    .flex_auto()
                    .on_click(cx.listener(|this, _, window, cx| this.choose_backup(window, cx))),
            );
        div()
            .flex()
            .flex_col()
            .gap_4()
            .child(
                card("list", palette)
                    .child(new_item)
                    .when(list.items.is_empty(), |card| {
                        card.child(muted(t("Nothing on the list yet."), palette))
                    })
                    .children(items.map(|(index, item)| self.item_row(index, item, palette, cx))),
            )
            .child(
                card("backup", palette)
                    .child(label(t(
                        "Your list is stored only on this device. Save a backup now and then.",
                    )))
                    .child(backup),
            )
            .children(self.question_dialog(list, palette, cx))
    }
}

impl Render for Starter {
    fn render(&mut self, window: &mut Window, cx: &mut Context<Self>) -> impl IntoElement {
        let appearance = window.appearance();
        let palette = Palette::for_appearance(appearance);
        let dark = matches!(
            appearance,
            WindowAppearance::Dark | WindowAppearance::VibrantDark
        );
        apply_palette(&palette, dark, cx);
        let content = match &self.store {
            Ok(store) => self.list_page(store.data(), &palette, window, cx),
            Err(error) => div().child(self.unreadable_page(error, &palette, cx)),
        };
        let notice = self.notice.as_ref().map(|said| {
            let close = button("close-notice", t("Close"), Kind::Normal, &palette).on_click(
                cx.listener(|this, _, _, cx| {
                    this.notice = None;
                    cx.notify();
                }),
            );
            notice(said.text.clone(), said.is_error, close, &palette)
        });
        let column = div()
            .flex()
            .flex_col()
            .gap_4()
            .child(heading(crate::APP_NAME, 1))
            .children(notice)
            .child(content);
        div()
            .size_full()
            .bg(palette.background)
            .text_color(palette.text)
            .line_height(relative(1.4))
            .child(page(&self.scroll, column))
    }
}

// GPUI only records where things are in debug builds, so `cargo test --release` leaves these out.
#[cfg(all(test, debug_assertions))]
mod tests;

#[cfg(all(test, target_os = "linux"))]
mod pictures;
