//! The window: what the person sees, and every change of the data.

use std::path::{Path, PathBuf};

use gpui::{Context, Entity, PathPromptOptions, SharedString, Window, div, prelude::*, relative};
use gpui_base::{
    Theme,
    input::{Enter, InputState},
};

use crate::{
    checklist::{Checklist, Item, item_text},
    kit::{
        appearance::Palette,
        store::{self, Data, ReadError, Store},
        widgets::{button, field},
    },
};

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
    notice: Option<SharedString>,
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
            notice: None,
        }
    }

    fn say(&mut self, text: impl Into<SharedString>, cx: &mut Context<Self>) {
        self.notice = Some(text.into());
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
                self.say("This wasn't saved. Check the free space and try again.", cx);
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

    fn confirm(&mut self, cx: &mut Context<Self>) {
        match self.question.take() {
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
                    self.say("Backup restored.", cx);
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
                Ok(()) => this.say("Backup saved.", cx),
                Err(error) => {
                    eprintln!("Could not save the backup: {error}");
                    this.say("The backup wasn't saved.", cx);
                }
            })
            .ok();
        })
        .detach();
    }

    fn choose_backup(&mut self, cx: &mut Context<Self>) {
        let chosen = cx.prompt_for_paths(PathPromptOptions {
            files: true,
            directories: false,
            multiple: false,
            prompt: None,
        });
        cx.spawn(async move |this, cx| {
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
            this.update(cx, |this, cx| this.offer_backup(result, cx))
                .ok();
        })
        .detach();
    }

    /// Asks before a backup that was read completely replaces anything.
    fn offer_backup(&mut self, backup: Result<Checklist, ReadError>, cx: &mut Context<Self>) {
        match backup {
            Ok(backup) => {
                self.notice = None;
                self.question = Some(Question::Restore(backup));
                cx.notify();
            }
            Err(ReadError::Newer) => self.say(
                "This backup comes from a newer version of the app. Nothing was changed.",
                cx,
            ),
            Err(error) => {
                eprintln!("Could not read the backup: {error:?}");
                self.say(
                    "This file can't be read or isn't a backup of this app. Nothing was changed.",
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
    ) -> gpui::Div {
        let reason = match error {
            ReadError::InUse => "The app is already open in another window.",
            ReadError::Newer => "The data comes from a newer version of the app.",
            ReadError::Invalid => "The file with your data is damaged. It was not changed.",
            ReadError::Io(_) => "The file with your data can't be opened. It was not changed.",
        };
        div()
            .flex()
            .flex_col()
            .gap_4()
            .child(reason)
            .children(self.path.as_ref().map(|path| {
                div()
                    .text_color(palette.muted_text)
                    .child(path.display().to_string())
            }))
            .child(
                button("retry", "Try again", palette).on_click(cx.listener(|this, _, _, cx| {
                    this.store = open(this.path.as_deref());
                    cx.notify();
                })),
            )
    }

    fn question_card(&self, palette: &Palette, cx: &mut Context<Self>) -> Option<gpui::Div> {
        let (text, action) = match self.question.as_ref()? {
            Question::Delete(_) => ("Delete this item?".to_owned(), "Delete"),
            Question::Restore(backup) => (
                format!(
                    "Replace the whole list with the {} items of the backup?",
                    backup.items.len()
                ),
                "Replace",
            ),
        };
        Some(
            div()
                .flex()
                .items_center()
                .gap_2()
                .child(div().flex_1().child(text))
                .child(button("cancel", "Cancel", palette).on_click(cx.listener(
                    |this, _, _, cx| {
                        this.question = None;
                        cx.notify();
                    },
                )))
                .child(
                    button("confirm", action, palette)
                        .on_click(cx.listener(|this, _, _, cx| this.confirm(cx))),
                ),
        )
    }

    fn list_page(
        &self,
        list: &Checklist,
        palette: &Palette,
        window: &Window,
        cx: &mut Context<Self>,
    ) -> gpui::Div {
        div()
            .flex()
            .flex_col()
            .gap_4()
            .child(
                div()
                    .flex()
                    .items_center()
                    .gap_2()
                    .on_action(cx.listener(|this, _: &Enter, window, cx| this.add(window, cx)))
                    .child(field("new-item", &self.input, palette, window, cx).flex_1())
                    .child(
                        button("add", "Add", palette)
                            .on_click(cx.listener(|this, _, window, cx| this.add(window, cx))),
                    ),
            )
            .children(list.items.iter().enumerate().map(|(index, item)| {
                let mark = if item.done { "☑" } else { "☐" };
                div()
                    .flex()
                    .items_center()
                    .gap_2()
                    .child(
                        button(
                            format!("item-{index}"),
                            format!("{mark} {}", item.text),
                            palette,
                        )
                        .flex_1()
                        .on_click(cx.listener(move |this, _, _, cx| {
                            this.change(|list| list.items[index].done ^= true, cx);
                        })),
                    )
                    .child(
                        button(format!("delete-{index}"), "Delete", palette).on_click(cx.listener(
                            move |this, _, _, cx| {
                                this.question = Some(Question::Delete(index));
                                cx.notify();
                            },
                        )),
                    )
            }))
            .child(
                div()
                    .flex()
                    .gap_2()
                    .child(
                        button("save-backup", "Save backup", palette)
                            .on_click(cx.listener(|this, _, _, cx| this.save_backup(cx))),
                    )
                    .child(
                        button("restore-backup", "Restore backup", palette)
                            .on_click(cx.listener(|this, _, _, cx| this.choose_backup(cx))),
                    ),
            )
    }
}

impl Render for Starter {
    fn render(&mut self, window: &mut Window, cx: &mut Context<Self>) -> impl IntoElement {
        let palette = Palette::for_appearance(window.appearance());
        // The caret of gpui-base takes its color from here.
        Theme::global_mut(cx).tokens.colors.foreground = palette.text.into();
        let page = match &self.store {
            Ok(store) => self.list_page(store.data(), &palette, window, cx),
            Err(error) => self.unreadable_page(error, &palette, cx),
        };
        div()
            .id("page")
            .size_full()
            .overflow_y_scroll()
            .p_4()
            .flex()
            .flex_col()
            .gap_4()
            .bg(palette.background)
            .text_color(palette.text)
            .line_height(relative(1.4))
            .child(div().text_2xl().child(crate::APP_NAME))
            .children(self.notice.clone())
            .children(self.question_card(&palette, cx))
            .child(page)
    }
}
