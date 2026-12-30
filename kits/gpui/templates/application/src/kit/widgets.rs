//! Styled building blocks. gpui-base brings the behavior: focus, keyboard and text input.

use gpui::{App, ElementId, Entity, SharedString, Window, div, prelude::*, px};
use gpui_base::{Button, Input, InputBase, input::InputState};

use super::appearance::Palette;

/// `id` also names the button in tests.
pub fn button(
    id: impl Into<SharedString>,
    content: impl Into<SharedString>,
    palette: &Palette,
) -> Button {
    let id = id.into();
    let content = content.into();
    let selector = id.to_string();
    let hover = palette.button_hover;
    Button::new(ElementId::from(id))
        .accessibility_label(content.clone())
        .debug_selector(move || selector)
        .px_3()
        .py_2()
        .rounded_lg()
        .bg(palette.button)
        .text_color(palette.button_text)
        .cursor_pointer()
        .hover(move |style| style.bg(hover))
        .child(content)
}

pub fn field(
    id: &'static str,
    state: &Entity<InputState>,
    palette: &Palette,
    window: &Window,
    cx: &App,
) -> InputBase {
    let focus = state.read(cx).presentation().focus_handle().clone();
    InputBase::new(id)
        .semantic_owner(state.entity_id())
        .debug_selector(move || id.into())
        .h(px(44.))
        .px_3()
        .flex()
        .items_center()
        .rounded_lg()
        .border_2()
        .border_color(if focus.is_focused(window) {
            palette.text
        } else {
            palette.muted_text
        })
        .child(div().flex_1().child(Input::new(state)))
}
