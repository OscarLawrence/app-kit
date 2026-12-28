use std::{
    env, fs,
    path::PathBuf,
    process::{Command, Stdio},
};

const MIN_RUST: (u32, u32, u32) = (1, 100, 1);

pub fn run() -> Result<(), String> {
    let host = format!("{} {}", env::consts::OS, env::consts::ARCH);
    if !check(
        host == "linux x86_64",
        "Host",
        &host,
        "Run the first-release workflow on x86-64 Linux.",
    ) {
        return Err("Doctor found an unsupported host.".into());
    }

    let mut ready = true;
    for tool in ["rustc", "cargo"] {
        let version = output(tool, &["--version"]);
        ready &= check(
            version
                .as_deref()
                .and_then(stable_version)
                .is_some_and(|v| v >= MIN_RUST),
            tool,
            version.as_deref().unwrap_or("could not run --version"),
            "Put Rust and Cargo 1.100.1 or later on PATH. With rustup, run `rustup update stable` and select the stable toolchain.",
        );
    }

    for (tool, fix) in [
        (
            "cc",
            "Install a native C compiler and libc development files (Arch: gcc, Debian/Ubuntu: build-essential).",
        ),
        ("ar", "Install the native binutils package."),
    ] {
        ready &= check(
            output(tool, &["--version"]).is_some(),
            tool,
            "native build tool",
            fix,
        );
    }

    let pkg_config = env::var_os("PKG_CONFIG").unwrap_or_else(|| "pkg-config".into());
    let has_pkg_config = command_output(Command::new(&pkg_config).arg("--version")).is_some();
    ready &= check(
        has_pkg_config,
        "pkg-config",
        "native library lookup",
        "Install pkgconf (or pkg-config) and check the PKG_CONFIG override if set.",
    );
    if has_pkg_config {
        for (module, arch, debian) in [
            ("fontconfig", "fontconfig", "libfontconfig1-dev"),
            ("xcb", "libxcb", "libxcb1-dev"),
            ("xkbcommon", "libxkbcommon", "libxkbcommon-dev"),
            ("xkbcommon-x11", "libxkbcommon-x11", "libxkbcommon-x11-dev"),
            ("wayland-client", "wayland", "libwayland-dev"),
            ("wayland-cursor", "wayland", "libwayland-dev"),
        ] {
            let version = command_output(Command::new(&pkg_config).args(["--modversion", module]));
            ready &= check(
                version.is_some(),
                module,
                version
                    .as_deref()
                    .unwrap_or("pkg-config could not resolve the module"),
                &format!(
                    "Install {arch} on Arch or {debian} on Debian/Ubuntu. For a custom prefix, check PKG_CONFIG_PATH."
                ),
            );
        }
    }

    if output("fc-list", &["--format=%{family}\\n"]).is_some_and(|fonts| !fonts.is_empty()) {
        println!("[ok] Desktop fonts: Fontconfig found fonts");
    } else {
        println!(
            "[note] Desktop fonts: install fontconfig tools and a font family such as DejaVu Sans before launch."
        );
    }
    report_display();
    println!(
        "[note] Verify GPU and compositor compatibility by launching the generated app with a working Vulkan or OpenGL driver."
    );

    if ready {
        println!("Build prerequisites passed.");
        Ok(())
    } else {
        Err("Doctor found missing build prerequisites.".into())
    }
}

fn check(ok: bool, label: &str, detail: &str, fix: &str) -> bool {
    if ok {
        println!("[ok] {label}: {detail}");
    } else {
        println!("[fail] {label}: {detail}\n       {fix}");
    }
    ok
}

fn output(tool: &str, args: &[&str]) -> Option<String> {
    command_output(Command::new(tool).args(args))
}

fn command_output(command: &mut Command) -> Option<String> {
    let output = command
        .stdin(Stdio::null())
        .stderr(Stdio::null())
        .output()
        .ok()?;
    output
        .status
        .success()
        .then(|| String::from_utf8_lossy(&output.stdout).trim().to_owned())
}

fn stable_version(output: &str) -> Option<(u32, u32, u32)> {
    let mut parts = output.split_whitespace().nth(1)?.split('.');
    let version = (
        parts.next()?.parse().ok()?,
        parts.next()?.parse().ok()?,
        parts.next()?.parse().ok()?,
    );
    parts.next().is_none().then_some(version)
}

#[cfg(unix)]
fn wayland_socket_present() -> bool {
    use std::os::unix::fs::FileTypeExt;

    let Some(display) = env::var_os("WAYLAND_DISPLAY").filter(|value| !value.is_empty()) else {
        return false;
    };
    let mut path = PathBuf::from(display);
    if !path.is_absolute() {
        let Some(runtime) = env::var_os("XDG_RUNTIME_DIR").filter(|value| !value.is_empty()) else {
            return false;
        };
        path = PathBuf::from(runtime).join(path);
    }
    fs::metadata(path).is_ok_and(|metadata| metadata.file_type().is_socket())
}

fn report_display() {
    #[cfg(unix)]
    if wayland_socket_present() {
        println!("[ok] Display: Wayland socket found");
        return;
    }
    if env::var_os("DISPLAY").is_some_and(|value| !value.is_empty()) {
        println!("[note] Display: DISPLAY is set; verify X11 access by launching the app.");
    } else {
        println!(
            "[note] Display: open a terminal in a Wayland or X11 desktop session before launch."
        );
    }
}
