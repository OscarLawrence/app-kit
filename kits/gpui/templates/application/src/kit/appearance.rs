//! The colors for light and dark. Change them here to give the app its own look.

use gpui::{Rgba, WindowAppearance, rgb};

pub struct Palette {
    pub background: Rgba,
    /// Cards, fields and dialogs.
    pub surface: Rgba,
    pub text: Rgba,
    pub muted_text: Rgba,
    pub border: Rgba,
    pub focus: Rgba,
    pub button: Rgba,
    pub button_hover: Rgba,
    pub button_text: Rgba,
    pub success: Rgba,
    pub danger: Rgba,
}

impl Palette {
    pub fn for_appearance(appearance: WindowAppearance) -> Self {
        match appearance {
            WindowAppearance::Light | WindowAppearance::VibrantLight => Self {
                background: rgb(0xf4f7f5),
                surface: rgb(0xffffff),
                text: rgb(0x172b24),
                muted_text: rgb(0x4c6057),
                border: rgb(0x71827a),
                focus: rgb(0x1a56c4),
                button: rgb(0x24654e),
                button_hover: rgb(0x194f3c),
                button_text: rgb(0xffffff),
                success: rgb(0x1b6035),
                danger: rgb(0xa1232f),
            },
            WindowAppearance::Dark | WindowAppearance::VibrantDark => Self {
                background: rgb(0x171a20),
                surface: rgb(0x20242c),
                text: rgb(0xf3f4f6),
                muted_text: rgb(0xc4c9d2),
                border: rgb(0x7f8896),
                focus: rgb(0x8fc7ff),
                button: rgb(0x96edcc),
                button_hover: rgb(0xb7f5de),
                button_text: rgb(0x172b24),
                success: rgb(0x9ad5ac),
                danger: rgb(0xff9f9f),
            },
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn luminance(color: Rgba) -> f32 {
        let linear = |value: f32| {
            if value <= 0.04045 {
                value / 12.92
            } else {
                ((value + 0.055) / 1.055).powf(2.4)
            }
        };
        0.2126 * linear(color.r) + 0.7152 * linear(color.g) + 0.0722 * linear(color.b)
    }

    fn contrast(first: Rgba, second: Rgba) -> f32 {
        let (first, second) = (luminance(first) + 0.05, luminance(second) + 0.05);
        first.max(second) / first.min(second)
    }

    #[test]
    fn everything_stands_out_in_light_and_dark() {
        for appearance in [WindowAppearance::Light, WindowAppearance::Dark] {
            let colors = Palette::for_appearance(appearance);
            for ground in [colors.background, colors.surface] {
                for text in [
                    colors.text,
                    colors.muted_text,
                    colors.success,
                    colors.danger,
                ] {
                    assert!(contrast(text, ground) >= 4.5, "{text:?} on {ground:?}");
                }
                for line in [colors.border, colors.focus] {
                    assert!(contrast(line, ground) >= 3., "{line:?} on {ground:?}");
                }
            }
            for ground in [colors.button, colors.button_hover] {
                assert!(contrast(colors.button_text, ground) >= 4.5);
            }
        }
    }
}
