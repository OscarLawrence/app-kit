//! Keeps the data of the app in one file, in the format of its backups.

use std::{
    env,
    fs::{self, File, TryLockError},
    io::{self, Write},
    path::{Path, PathBuf},
};

use serde::{Deserialize, Serialize, de::DeserializeOwned};

/// What the app stores. Use `#[serde(deny_unknown_fields)]`, so that nothing unknown gets lost in a restore.
pub trait Data: Clone + Default + Serialize + DeserializeOwned {
    /// Marks the files of this app. It must never change once people use the app.
    const APP: &str;
    /// Raise it when the format changes, and convert older files in `parse`.
    const VERSION: u64;

    /// Checks what the types alone don't, such as limits.
    fn is_valid(&self) -> bool;
}

#[derive(Debug)]
pub enum ReadError {
    /// Damaged, or not a file of this app.
    Invalid,
    /// Written by a newer version of the app.
    Newer,
    /// Another window has the data open.
    InUse,
    Io(io::Error),
}

#[derive(Serialize, Deserialize)]
#[serde(deny_unknown_fields)]
struct Envelope<T> {
    app: String,
    version: u64,
    data: T,
}

/// Checks the whole text without changing anything.
pub fn parse<T: Data>(text: &str) -> Result<T, ReadError> {
    #[derive(Deserialize)]
    struct Header {
        app: String,
        version: u64,
    }
    // A newer format may look different, so this comes before any other check.
    let header: Header = serde_json::from_str(text).map_err(|_| ReadError::Invalid)?;
    if header.app != T::APP {
        return Err(ReadError::Invalid);
    }
    if header.version > T::VERSION {
        return Err(ReadError::Newer);
    }
    serde_json::from_str::<Envelope<T>>(text)
        .ok()
        .filter(|file| file.version == T::VERSION && file.data.is_valid())
        .map(|file| file.data)
        .ok_or(ReadError::Invalid)
}

/// Reads the data or a backup of it.
pub fn read<T: Data>(path: &Path) -> Result<T, ReadError> {
    match fs::read_to_string(path) {
        Ok(text) => parse(&text),
        Err(error) if error.kind() == io::ErrorKind::InvalidData => Err(ReadError::Invalid),
        Err(error) => Err(ReadError::Io(error)),
    }
}

/// Writes the data or a backup of it. An existing file is replaced only once the new one is complete.
pub fn write<T: Data>(path: &Path, data: &T) -> io::Result<()> {
    let folder = path
        .parent()
        .ok_or_else(|| io::Error::other("no folder to write to"))?;
    let mut file = tempfile::NamedTempFile::new_in(folder)?;
    serde_json::to_writer_pretty(
        &mut file,
        &Envelope {
            app: T::APP.into(),
            version: T::VERSION,
            data,
        },
    )?;
    file.flush()?;
    file.as_file().sync_all()?;
    file.persist(path)?;
    Ok(())
}

/// Where the data of this app belongs, or `None` without a home folder.
pub fn default_path<T: Data>() -> Option<PathBuf> {
    let absolute = |name| {
        env::var_os(name)
            .map(PathBuf::from)
            .filter(|path| path.is_absolute())
    };
    absolute("XDG_DATA_HOME")
        .or_else(|| absolute("HOME").map(|home| home.join(".local/share")))
        .map(|data| data.join(T::APP).join("data.json"))
}

/// The stored data. While this exists, no second window can open it and overwrite its changes.
pub struct Store<T> {
    path: PathBuf,
    data: T,
    _lock: File,
}

impl<T: Data> Store<T> {
    /// A file that can't be read stays as it is.
    pub fn open(path: &Path) -> Result<Self, ReadError> {
        let folder = path
            .parent()
            .ok_or_else(|| ReadError::Io(io::Error::other("no data folder")))?;
        fs::create_dir_all(folder).map_err(ReadError::Io)?;
        let lock = File::create(folder.join("lock")).map_err(ReadError::Io)?;
        lock.try_lock().map_err(|error| match error {
            TryLockError::WouldBlock => ReadError::InUse,
            TryLockError::Error(error) => ReadError::Io(error),
        })?;
        let data = match read(path) {
            Err(ReadError::Io(error)) if error.kind() == io::ErrorKind::NotFound => T::default(),
            result => result?,
        };
        Ok(Self {
            path: path.to_owned(),
            data,
            _lock: lock,
        })
    }

    pub fn data(&self) -> &T {
        &self.data
    }

    /// Changes a copy and stores it. If that fails, the data stays as it was.
    pub fn change(&mut self, edit: impl FnOnce(&mut T)) -> io::Result<()> {
        let mut next = self.data.clone();
        edit(&mut next);
        write(&self.path, &next)?;
        self.data = next;
        Ok(())
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[derive(Clone, Debug, Default, PartialEq, Serialize, Deserialize)]
    #[serde(deny_unknown_fields)]
    struct Notes {
        lines: Vec<String>,
    }

    impl Data for Notes {
        const APP: &str = "notes";
        const VERSION: u64 = 2;

        fn is_valid(&self) -> bool {
            self.lines.iter().all(|line| !line.is_empty())
        }
    }

    fn folder() -> (tempfile::TempDir, PathBuf) {
        let folder = tempfile::tempdir().unwrap();
        let path = folder.path().join("new/data.json");
        (folder, path)
    }

    fn add(notes: &mut Notes) {
        notes.lines.push("milk".into());
    }

    #[test]
    fn data_survives_a_restart() {
        let (_folder, path) = folder();
        let mut store = Store::<Notes>::open(&path).unwrap();
        assert_eq!(store.data(), &Notes::default());
        store.change(add).unwrap();
        drop(store);
        assert_eq!(Store::<Notes>::open(&path).unwrap().data().lines, ["milk"]);
    }

    #[test]
    fn a_second_window_cannot_open_the_data() {
        let (_folder, path) = folder();
        let _first = Store::<Notes>::open(&path).unwrap();
        assert!(matches!(Store::<Notes>::open(&path), Err(ReadError::InUse)));
    }

    #[test]
    fn data_that_cannot_be_read_is_kept() {
        let (_folder, path) = folder();
        fs::create_dir_all(path.parent().unwrap()).unwrap();
        let newer = br#"{"app":"notes","version":3,"other":1}"#;
        for (bytes, is_newer) in [
            (&b"{ half a fi"[..], false),
            (b"\xff", false),
            (newer, true),
        ] {
            fs::write(&path, bytes).unwrap();
            match Store::<Notes>::open(&path) {
                Err(ReadError::Newer) => assert!(is_newer),
                Err(ReadError::Invalid) => assert!(!is_newer),
                _ => panic!("opened {bytes:?}"),
            }
            assert_eq!(fs::read(&path).unwrap(), bytes);
        }
    }

    #[test]
    fn a_failed_save_changes_nothing() {
        let (_folder, path) = folder();
        let mut store = Store::<Notes>::open(&path).unwrap();
        fs::remove_dir_all(path.parent().unwrap()).unwrap();
        assert!(store.change(add).is_err());
        assert_eq!(store.data(), &Notes::default());
    }

    #[test]
    fn refuses_anything_that_is_not_exactly_a_backup() {
        let good = r#"{"app":"notes","version":2,"data":{"lines":["milk"]}}"#;
        assert_eq!(parse::<Notes>(good).unwrap().lines, ["milk"]);
        for (from, to) in [
            ("notes", "other"),
            (":2", ":1"),
            ("milk", ""),
            ("[\"milk\"]", "7"),
            ("]}", "],\"extra\":1}"),
            ("}}", "},\"extra\":1}"),
        ] {
            assert!(good.contains(from));
            assert!(
                matches!(
                    parse::<Notes>(&good.replacen(from, to, 1)),
                    Err(ReadError::Invalid)
                ),
                "{from} -> {to}"
            );
        }
    }
}
