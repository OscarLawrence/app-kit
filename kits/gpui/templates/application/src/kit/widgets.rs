//! Styled building blocks. gpui-base brings the behavior: focus, keyboard, text input and dialogs.
//!
//! GPUI hides plain strings from screen readers. Use `label` and `heading` for text.

use gpui::{
    AnyElement, App, Div, ElementId, Entity, FocusHandle, FontWeight, KeyBinding, NoAction, Role,
    ScrollHandle, SharedString, Stateful, Text, Window, div, prelude::*, px, relative, rgba, text,
};
use gpui_base::{
    Button, Checkbox, Dialog, DialogPopup, Input, InputBase, ScrollBounce, Scrollbar, Theme,
    ThemeAppearance,
    input::{InputAccessibility, InputState},
};

use super::appearance::Palette;

const DIALOG_BUTTONS: &str = "DialogButtons";

/// Call this once before the first window opens.
pub fn init(cx: &mut App) {
    gpui_base::init(cx);
    // gpui-base closes a dialog on Enter. Here the button with the focus gets the key.
    cx.bind_keys([KeyBinding::new("enter", NoAction, Some(DIALOG_BUTTONS))]);
}

/// Gives the parts that gpui-base draws itself, such as the caret and the scrollbar, the colors of the app.
pub fn apply_palette(palette: &Palette, dark: bool, cx: &mut App) {
    let theme = Theme::global_mut(cx);
    theme.appearance = if dark {
        ThemeAppearance::Dark
    } else {
        ThemeAppearance::Light
    };
    let colors = &mut theme.tokens.colors;
    colors.foreground = palette.text.into();
    colors.ring = palette.focus.into();
    colors.selection = gpui::Hsla::from(palette.focus).opacity(0.35);
}

/// A column that scrolls when it is too long, also to a control that gets the focus from the keyboard.
pub fn page(scroll: &ScrollHandle, content: impl IntoElement) -> Div {
    let column = div()
        .id("page-content")
        .size_full()
        .overflow_y_scroll()
        .track_scroll(scroll)
        .child(
            div()
                .w_full()
                .max_w(px(680.))
                .mx_auto()
                .p_4()
                .child(content),
        );
    div()
        .relative()
        .size_full()
        .child(ScrollBounce::new("page", scroll, column).enabled(false))
        .child(
            div()
                .absolute()
                .inset_0()
                .child(Scrollbar::vertical(scroll)),
        )
}

pub fn label(content: impl Into<SharedString>) -> Text {
    let content = content.into();
    text!(id = content.clone(), content)
}

pub fn muted(content: impl Into<SharedString>, palette: &Palette) -> Div {
    div().text_color(palette.muted_text).child(label(content))
}

pub fn heading(content: impl Into<SharedString>, level: usize) -> Stateful<Div> {
    let content = content.into();
    let heading = div()
        .id(ElementId::from(content.clone()))
        .role(Role::Heading)
        .aria_level(level)
        .aria_label(content.clone())
        .font_weight(FontWeight::SEMIBOLD)
        .child(content);
    if level == 1 {
        heading.text_2xl()
    } else {
        heading.text_lg()
    }
}

#[derive(Clone, Copy, PartialEq, Eq)]
pub enum Kind {
    Normal,
    /// The most important button of a page.
    Primary,
    Danger,
}

/// `id` also names the button in tests. Set `accessibility_label` if the text alone is not clear.
pub fn button(
    id: impl Into<SharedString>,
    content: impl Into<SharedString>,
    kind: Kind,
    palette: &Palette,
) -> Button {
    let id = id.into();
    let content = content.into();
    let selector = id.to_string();
    let (background, foreground, border) = match kind {
        Kind::Normal => (palette.surface, palette.text, palette.border),
        Kind::Primary => (palette.button, palette.button_text, palette.button),
        Kind::Danger => (palette.surface, palette.danger, palette.border),
    };
    let hover = match kind {
        Kind::Primary => palette.button_hover,
        _ => palette.background,
    };
    Button::new(ElementId::from(id))
        .accessibility_label(content.clone())
        .debug_selector(move || selector)
        .min_h(px(44.))
        // Shrinks in a narrow row, and the text wraps.
        .min_w_0()
        .px_3()
        .py_1()
        .rounded_lg()
        .border_2()
        .border_color(border)
        .bg(background)
        .text_color(foreground)
        .cursor_pointer()
        .hover(move |style| style.bg(hover))
        .active(|style| style.opacity(0.8))
        .focus_visible(focus_ring(palette))
        .child(
            div()
                .min_w_0()
                .text_center()
                .line_height(relative(1.2))
                .child(content),
        )
}

/// Marks what has the keyboard focus, also on a button in the color of the ring.
fn focus_ring(
    palette: &Palette,
) -> impl Fn(gpui::StyleRefinement) -> gpui::StyleRefinement + use<> {
    let (focus, gap) = (palette.focus, palette.background);
    move |style| {
        style.shadow(vec![
            gpui::BoxShadow {
                color: focus.into(),
                offset: gpui::point(px(0.), px(0.)),
                blur_radius: px(0.),
                spread_radius: px(4.),
                inset: false,
            },
            gpui::BoxShadow {
                color: gap.into(),
                offset: gpui::point(px(0.), px(0.)),
                blur_radius: px(0.),
                spread_radius: px(2.),
                inset: false,
            },
        ])
    }
}

/// A checkbox with its text beside it.
pub fn checkbox(
    id: impl Into<SharedString>,
    content: impl Into<SharedString>,
    checked: bool,
    palette: &Palette,
) -> Checkbox {
    let id = id.into();
    let content = content.into();
    let selector = id.to_string();
    Checkbox::new(ElementId::from(id))
        .checked(checked)
        .accessibility_label(content.clone())
        .debug_selector(move || selector)
        .min_h(px(44.))
        .min_w_0()
        .px_1()
        .flex()
        .items_center()
        .gap_3()
        .rounded_lg()
        .cursor_pointer()
        .focus_visible(focus_ring(palette))
        .child(
            div()
                .flex_none()
                .size(px(22.))
                .flex()
                .items_center()
                .justify_center()
                .rounded_md()
                .border_2()
                .border_color(palette.border)
                .when(checked, |mark| {
                    mark.border_color(palette.button)
                        .bg(palette.button)
                        .text_color(palette.button_text)
                        .line_height(relative(1.))
                        .child("✓")
                }),
        )
        .child(div().flex_1().min_w_0().child(content))
}

/// Groups what belongs together in a column.
pub fn card(id: impl Into<ElementId>, palette: &Palette) -> Stateful<Div> {
    div()
        .id(id)
        .flex()
        .flex_col()
        .gap_3()
        .p_4()
        .rounded_lg()
        .border_1()
        .border_color(palette.border)
        .bg(palette.surface)
}

/// Says what just happened, such as a failed save. Give `close` a click handler that removes the notice.
pub fn notice(
    content: impl Into<SharedString>,
    is_error: bool,
    close: Button,
    palette: &Palette,
) -> Stateful<Div> {
    let content = content.into();
    let (color, role) = if is_error {
        (palette.danger, Role::Alert)
    } else {
        (palette.success, Role::Status)
    };
    card("notice", palette)
        .role(role)
        .aria_label(content.clone())
        .debug_selector(|| "notice".into())
        .border_color(color)
        .flex_row()
        .items_center()
        .child(div().flex_1().min_w_0().child(content))
        .child(close)
}

/// A text field with its label above.
pub fn field(
    id: &'static str,
    name: impl Into<SharedString>,
    state: &Entity<InputState>,
    palette: &Palette,
    window: &Window,
    cx: &mut App,
) -> Div {
    let name = name.into();
    let focused = state
        .read(cx)
        .presentation()
        .focus_handle()
        .is_focused(window);
    state.update(cx, |state, _| {
        state.set_accessibility(
            InputAccessibility::new(Some(Role::TextInput)).with_label(Some(name.clone())),
        );
    });
    div()
        .min_w_0()
        .flex()
        .flex_col()
        .gap_1()
        .child(div().text_sm().text_color(palette.muted_text).child(name))
        .child(
            InputBase::new(id)
                .semantic_owner(state.entity_id())
                .debug_selector(move || id.into())
                .h(px(44.))
                .px_3()
                .flex()
                .items_center()
                .rounded_lg()
                .border_2()
                .border_color(if focused {
                    palette.focus
                } else {
                    palette.border
                })
                .bg(palette.surface)
                .child(Input::new(state)),
        )
}

/// Asks before something that can't be undone. Escape and `cancel` change nothing. Give both buttons a click
/// handler, and the dialog `on_close`. While it is open, `focus` must have the focus.
pub fn confirm_dialog(
    title: impl Into<SharedString>,
    details: Vec<SharedString>,
    cancel: Button,
    confirm: Button,
    focus: &FocusHandle,
    palette: &Palette,
    cx: &mut App,
) -> Dialog {
    let title = title.into();
    let popup = DialogPopup::new()
        .w(relative(0.9))
        .max_w(px(440.))
        .max_h(relative(0.9))
        .flex()
        .flex_col()
        .gap_4()
        .p_5()
        .rounded_xl()
        .border_1()
        .border_color(palette.border)
        .bg(palette.surface)
        .text_color(palette.text)
        .child(
            // The buttons stay in reach when the text needs more room than the window has.
            div()
                .id("dialog-text")
                .min_h_0()
                .overflow_y_scroll()
                .flex()
                .flex_col()
                .gap_3()
                .child(heading(title.clone(), 2))
                .children(details.into_iter().map(label)),
        )
        .child(
            div()
                .key_context(DIALOG_BUTTONS)
                .flex()
                .gap_3()
                .child(cancel.flex_1())
                .child(confirm.flex_1()),
        );
    let popup: AnyElement = popup.into_any_element();
    Dialog::new(cx)
        .focus_handle(focus.clone())
        .accessibility_label(title)
        .backdrop(div().size_full().bg(rgba(0x000000a0)).occlude())
        .popup(popup)
}
