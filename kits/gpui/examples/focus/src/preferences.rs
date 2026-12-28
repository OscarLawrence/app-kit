use std::{
    env, fs,
    io::{self, Write},
    path::{Path, PathBuf},
    time::Duration,
};

use crate::timer::Phase;

pub const MIN_MINUTES: u16 = 1;
pub const MAX_MINUTES: u16 = 120;

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct Preferences {
    pub focus_minutes: u16,
    pub break_minutes: u16,
}

impl Default for Preferences {
    fn default() -> Self {
        Self {
            focus_minutes: 25,
            break_minutes: 5,
        }
    }
}

impl Preferences {
    pub fn path() -> Option<PathBuf> {
        env::var_os("XDG_CONFIG_HOME")
            .map(PathBuf::from)
            .filter(|path| path.is_absolute())
            .or_else(|| {
                env::var_os("HOME")
                    .map(PathBuf::from)
                    .filter(|path| path.is_absolute())
                    .map(|path| path.join(".config"))
            })
            .map(|path| path.join("gpui-focus/preferences.conf"))
    }

    pub fn duration(self, phase: Phase) -> Duration {
        let minutes = match phase {
            Phase::Focus => self.focus_minutes,
            Phase::Break => self.break_minutes,
        };
        Duration::from_secs(u64::from(minutes) * 60)
    }

    pub fn load(path: &Path) -> io::Result<Self> {
        let contents = match fs::read_to_string(path) {
            Ok(contents) => contents,
            Err(error) if error.kind() == io::ErrorKind::NotFound => return Ok(Self::default()),
            Err(error) => return Err(error),
        };
        let mut preferences = Self::default();
        for (key, value) in contents.lines().filter_map(|line| line.split_once('=')) {
            let Ok(minutes) = value.trim().parse::<u16>() else {
                continue;
            };
            if (MIN_MINUTES..=MAX_MINUTES).contains(&minutes) {
                match key.trim() {
                    "focus_minutes" => preferences.focus_minutes = minutes,
                    "break_minutes" => preferences.break_minutes = minutes,
                    _ => {}
                }
            }
        }
        Ok(preferences)
    }

    pub fn save(self, path: &Path) -> io::Result<()> {
        let directory = path.parent().expect("preferences path has a parent");
        fs::create_dir_all(directory)?;
        let mut file = tempfile::NamedTempFile::new_in(directory)?;
        writeln!(
            file,
            "focus_minutes={}\nbreak_minutes={}",
            self.focus_minutes, self.break_minutes
        )?;
        file.as_file().sync_all()?;
        file.persist(path)?;
        Ok(())
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::timer::{State, Timer};
    use std::time::Instant;

    #[test]
    fn saved_preferences_survive_a_cold_launch() -> io::Result<()> {
        let directory = tempfile::tempdir()?;
        let path = directory.path().join("app/preferences.conf");
        assert_eq!(Preferences::load(&path)?, Preferences::default());
        Preferences {
            focus_minutes: 42,
            break_minutes: 7,
        }
        .save(&path)?;
        let preferences = Preferences {
            focus_minutes: 37,
            break_minutes: 9,
        };
        preferences.save(&path)?;
        let restored = Preferences::load(&path)?;
        assert_eq!(restored, preferences);
        let timer = Timer::default();
        assert_eq!(timer.state, State::Idle);
        assert_eq!(timer.seconds(Instant::now(), restored), 37 * 60);
        Ok(())
    }

    #[test]
    fn invalid_fields_keep_their_own_defaults() -> io::Result<()> {
        let directory = tempfile::tempdir()?;
        let path = directory.path().join("preferences.conf");
        fs::write(
            &path,
            "focus_minutes=0\nbreak_minutes=11\nunknown=12\nbad line\n",
        )?;
        assert_eq!(
            Preferences::load(&path)?,
            Preferences {
                focus_minutes: 25,
                break_minutes: 11
            }
        );
        fs::write(&path, "focus_minutes=121\nbreak_minutes=invalid\n")?;
        assert_eq!(Preferences::load(&path)?, Preferences::default());
        Ok(())
    }
}
