use gpui::{Rgba, WindowAppearance, rgb};

pub struct Palette {
    pub background: Rgba,
    pub text: Rgba,
    pub muted_text: Rgba,
    pub button: Rgba,
    pub button_hover: Rgba,
    pub button_text: Rgba,
}

impl Palette {
    pub fn for_appearance(appearance: WindowAppearance) -> Self {
        match appearance {
            WindowAppearance::Light | WindowAppearance::VibrantLight => Self {
                background: rgb(0xf4f7f5),
                text: rgb(0x172b24),
                muted_text: rgb(0x4c6057),
                button: rgb(0x24654e),
                button_hover: rgb(0x194f3c),
                button_text: rgb(0xffffff),
            },
            WindowAppearance::Dark | WindowAppearance::VibrantDark => Self {
                background: rgb(0x171a20),
                text: rgb(0xf3f4f6),
                muted_text: rgb(0xc4c9d2),
                button: rgb(0x96edcc),
                button_hover: rgb(0xb7f5de),
                button_text: rgb(0x172b24),
            },
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn light_and_dark_differ() {
        let light = Palette::for_appearance(WindowAppearance::Light);
        let dark = Palette::for_appearance(WindowAppearance::Dark);
        assert!(light.background.r > dark.background.r);
        assert!(light.text.r < dark.text.r);
    }
}
