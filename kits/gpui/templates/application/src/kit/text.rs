//! Texts in English and German. The English text is the key, and `src/german.rs` has the translations.

use std::sync::atomic::{AtomicBool, Ordering};

use crate::german::GERMAN;

static USE_GERMAN: AtomicBool = AtomicBool::new(false);

/// Takes the first language that the app has, from tags such as `de-DE` in the order the person prefers.
pub fn set_language(tags: impl IntoIterator<Item = String>) {
    let known = tags.into_iter().find_map(|tag| {
        let language = tag.split(['-', '_']).next().unwrap_or_default();
        match language {
            "de" => Some(true),
            "en" => Some(false),
            _ => None,
        }
    });
    USE_GERMAN.store(known.unwrap_or(false), Ordering::Relaxed);
}

/// Use this for every text that people see. A test finds texts without a translation.
pub fn t(key: &'static str) -> &'static str {
    if !USE_GERMAN.load(Ordering::Relaxed) {
        return key;
    }
    GERMAN
        .iter()
        .find(|(english, _)| *english == key)
        .map_or(key, |(_, german)| german)
}

/// Translates and fills in `{placeholders}`.
pub fn fill(key: &'static str, values: &[(&str, &dyn ToString)]) -> String {
    values
        .iter()
        .fold(t(key).to_owned(), |text, (name, value)| {
            text.replace(&format!("{{{name}}}"), &value.to_string())
        })
}

#[cfg(test)]
mod tests {
    use std::{fs, path::Path};

    use super::*;

    /// The texts in the source that are passed to `t` or `fill`.
    fn texts(source: &str) -> Vec<&str> {
        let mut texts = Vec::new();
        for call in ["t(", "fill("] {
            for (start, _) in source.match_indices(call) {
                let is_other_name = source[..start]
                    .ends_with(|before: char| before.is_alphanumeric() || before == '_');
                let argument = source[start + call.len()..].trim_start();
                if let Some(text) = argument.strip_prefix('"').filter(|_| !is_other_name) {
                    texts.push(&text[..text.find('"').unwrap()]);
                }
            }
        }
        texts
    }

    fn check(folder: &Path, found: &mut usize) {
        for entry in fs::read_dir(folder).unwrap() {
            let path = entry.unwrap().path();
            if path.is_dir() {
                check(&path, found);
            } else if !path.ends_with("kit/text.rs") {
                for text in texts(&fs::read_to_string(&path).unwrap()) {
                    let known = GERMAN.iter().any(|(english, _)| *english == text);
                    assert!(known, "{}: no German for {text:?}", path.display());
                    *found += 1;
                }
            }
        }
    }

    #[test]
    fn every_text_has_a_german_translation() {
        let this = Path::new(env!("CARGO_MANIFEST_DIR")).join(file!());
        let mut found = 0;
        check(this.parent().unwrap().parent().unwrap(), &mut found);
        assert!(found > 0);
    }

    #[test]
    fn both_languages_have_the_same_placeholders() {
        let placeholders = |text: &str| {
            let parts = text.split('{').skip(1);
            let mut names: Vec<_> = parts
                .map(|part| part.split('}').next().unwrap().to_owned())
                .collect();
            names.sort();
            names
        };
        for (english, german) in GERMAN {
            assert_eq!(placeholders(english), placeholders(german), "{english}");
        }
    }
}
