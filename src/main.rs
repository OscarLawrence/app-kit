use std::{
    env,
    fs::{self, File},
    io::{self, Write},
    path::Path,
    process::ExitCode,
};

const USAGE: &str = "Usage: gpui-app-kit new <name> --parent <existing-directory>";
const MANIFEST: &str = include_str!("../templates/application/Cargo.toml.in");
const LOCKFILE: &str = include_str!("../Cargo.lock");
const STARTER: &str = include_str!("../templates/application/src/main.rs");
const APPEARANCE: &str = include_str!("../kit/appearance.rs");
const PACKAGE_NAME: &str = "name = \"gpui-app-kit\"";

fn main() -> ExitCode {
    match run() {
        Ok(()) => ExitCode::SUCCESS,
        Err(error) => {
            eprintln!("{error}");
            ExitCode::FAILURE
        }
    }
}

fn run() -> Result<(), String> {
    let args: Vec<_> = env::args_os().skip(1).collect();
    match args.as_slice() {
        [] => println!("{USAGE}"),
        [help] if help == "--help" || help == "-h" => println!("{USAGE}"),
        [command, help] if command == "new" && (help == "--help" || help == "-h") => {
            println!("{USAGE}");
        }
        [command, name, flag, parent] if command == "new" && flag == "--parent" => {
            let name = name.to_str().filter(|name| valid_name(name)).ok_or(
                "Use a lowercase ASCII letter followed by lowercase letters, digits, or hyphens, and avoid Cargo's reserved artifact names.",
            )?;
            let parent = Path::new(parent);
            let destination = parent.join(name);
            generate(&destination, name)
                .map_err(|error| format!("Could not create {}: {error}", destination.display()))?;
            println!("Created {}", destination.display());
        }
        _ => return Err(USAGE.into()),
    }
    Ok(())
}

fn valid_name(name: &str) -> bool {
    name.starts_with(|c: char| c.is_ascii_lowercase())
        && name
            .bytes()
            .all(|byte| byte.is_ascii_lowercase() || byte.is_ascii_digit() || byte == b'-')
        && !matches!(name, "build" | "deps" | "examples" | "incremental")
}

fn generate(destination: &Path, name: &str) -> io::Result<()> {
    let package_name = format!("name = \"{name}\"");
    let manifest = MANIFEST.replace("@PACKAGE_NAME@", name);
    let lockfile = LOCKFILE.replacen(
        &format!("[[package]]\n{PACKAGE_NAME}\nversion = \"0.1.0\"\ndependencies = ["),
        &format!("[[package]]\n{package_name}\nversion = \"0.1.0\"\ndependencies = ["),
        1,
    );
    let readme = format!(
        "# {name}\n\nA GPUI desktop starter. On Linux, use Rust 1.100.1 or later and a graphical session.\n\n```sh\ncargo build --locked\ncargo run --locked\n```\n\nThe starter opens a window that follows the desktop appearance reported by GPUI. Close the window to exit.\n"
    );

    // Reserve the destination in one operation, including when another generator is running.
    fs::create_dir(destination)?;
    let result = (|| {
        fs::create_dir(destination.join("src"))?;
        for (path, contents) in [
            ("Cargo.toml", manifest.as_str()),
            ("Cargo.lock", lockfile.as_str()),
            ("src/main.rs", STARTER),
            ("src/appearance.rs", APPEARANCE),
            ("README.md", readme.as_str()),
            (".gitignore", "/target/\n"),
        ] {
            File::create_new(destination.join(path))?.write_all(contents.as_bytes())?;
        }
        Ok(())
    })();
    if result.is_err() {
        let _ = fs::remove_dir_all(destination);
    }
    result
}
