//! The example's data. Replace it with your own.

use serde::{Deserialize, Serialize};

use crate::kit::store::Data;

pub const MAX_TEXT: usize = 200;

#[derive(Clone, Debug, PartialEq, Serialize, Deserialize)]
#[serde(deny_unknown_fields)]
pub struct Item {
    pub text: String,
    pub done: bool,
}

#[derive(Clone, Debug, Default, PartialEq, Serialize, Deserialize)]
#[serde(deny_unknown_fields)]
pub struct Checklist {
    pub items: Vec<Item>,
}

impl Data for Checklist {
    const APP: &str = env!("CARGO_PKG_NAME");
    const VERSION: u64 = 1;

    fn is_valid(&self) -> bool {
        self.items
            .iter()
            .all(|item| item_text(&item.text).as_deref() == Some(&item.text))
    }
}

/// The text as it is stored, or `None` if it is empty or too long.
pub fn item_text(input: &str) -> Option<String> {
    let text = input.trim();
    (1..=MAX_TEXT)
        .contains(&text.chars().count())
        .then(|| text.to_owned())
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn only_texts_with_a_sensible_length_are_stored() {
        assert_eq!(item_text(" milk ").as_deref(), Some("milk"));
        assert_eq!(item_text("  "), None);
        assert_eq!(item_text(&"ä".repeat(MAX_TEXT + 1)), None);
        let list = |text: &str| Checklist {
            items: vec![Item {
                text: text.into(),
                done: false,
            }],
        };
        assert!(list(&"ä".repeat(MAX_TEXT)).is_valid());
        assert!(!list("").is_valid());
    }
}
