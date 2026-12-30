// Package gpui is App Kit for GPUI behind the shared CLI: Rust desktop apps.
package gpui

import (
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/OscarLawrence/app-kit/internal/host"
	"github.com/OscarLawrence/app-kit/internal/kits/kit"
	"github.com/OscarLawrence/app-kit/internal/project"
)

const (
	templates       = "templates/application/"
	ignored         = "/target/\n/packaging/arch/src/\n/packaging/arch/pkg/\n/packaging/arch/*.pkg.tar.*\n"
	installLicenses = `    install -Dm644 -t "$pkgdir/usr/share/licenses/$pkgname" \
        "$startdir/../../LICENSE" "$startdir/../../LICENSE-APP-KIT"
`
)

// Kit describes the GPUI kit.
var Kit = kit.Kit{
	Name:    "gpui",
	Summary: "native Linux desktop apps in Rust and GPUI",
	Sources: []string{"Cargo.lock", "LICENSE", "templates/application"},
	Owned:   []string{"src/kit", "packaging", ".github/workflows"},
	New: func(flags *flag.FlagSet) func(fs.FS, kit.App, *kit.Prompt) (kit.Fill, error) {
		name := flags.String("display-name", "", "name shown to users (default: made from the slug)")
		return func(files fs.FS, app kit.App, _ *kit.Prompt) (kit.Fill, error) {
			return prepare(files, app, *name)
		}
	},
	Doctor: func(*flag.FlagSet) func(*host.Report, host.Environment) error {
		return doctor
	},
}

func prepare(files fs.FS, app kit.App, displayName string) (kit.Fill, error) {
	slug := app.Slug
	if err := project.CheckSlug(slug); err != nil {
		return nil, err
	}
	if slices.Contains([]string{"build", "deps", "examples", "incremental"}, slug) {
		return nil, fmt.Errorf("slug %q is reserved by Cargo", slug)
	}
	name, err := project.DisplayName(displayName, slug)
	if err != nil {
		return nil, err
	}
	license, err := app.LicenseText()
	if err != nil {
		return nil, err
	}
	output := map[string]string{".gitignore": ignored, "LICENSE": license}
	personalize := strings.NewReplacer(
		"@PACKAGE_NAME@", slug,
		"@STRING_NAME@", strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(name),
		"@DESKTOP_NAME@", strings.ReplaceAll(name, `\`, `\\`),
	)
	read := func(source, target string) error {
		data, err := fs.ReadFile(files, source)
		output[target] = string(data)
		return err
	}
	if err := errors.Join(read("Cargo.lock", "Cargo.lock"), read("LICENSE", kit.KitLicense)); err != nil {
		return nil, err
	}
	err = fs.WalkDir(files, strings.TrimSuffix(templates, "/"), func(source string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		target := strings.TrimSuffix(strings.TrimPrefix(source, templates), ".in")
		if path.Base(target) == "application.desktop" {
			target = path.Join(path.Dir(target), slug+".desktop")
		}
		if err := read(source, target); err != nil {
			return err
		}
		output[target] = personalize.Replace(output[target])
		return nil
	})
	if err != nil {
		return nil, err
	}
	if output["Cargo.lock"], err = renameInLock(output["Cargo.lock"], slug); err != nil {
		return nil, err
	}
	cargo, arch := "", "'LicenseRef-Proprietary' 'MIT'"
	if app.License == kit.MIT {
		cargo, arch = "license = \"MIT\"\n", "'MIT'"
	}
	for _, insert := range [][3]string{
		{"Cargo.toml", "publish = false\n", cargo},
		{"packaging/arch/PKGBUILD", "arch=('x86_64')\n", "license=(" + arch + ")\n"},
		{"packaging/arch/PKGBUILD", "package() {\n", installLicenses},
	} {
		name, after, text := insert[0], insert[1], insert[2]
		if strings.Count(output[name], after) != 1 {
			return nil, fmt.Errorf("the kit's %s has no single line %q", name, strings.TrimSpace(after))
		}
		output[name] = strings.Replace(output[name], after, after+text, 1)
	}
	return func(tree string) error {
		for name, text := range output {
			if err := project.Write(filepath.Join(tree, filepath.FromSlash(name)), []byte(text), 0o666); err != nil {
				return err
			}
		}
		return nil
	}, nil
}

// renameInLock turns the kit's own entry in its lockfile into the entry of the
// app. Cargo sorts entries by name and would rewrite a file in another order.
func renameInLock(lock, slug string) (string, error) {
	const own = "name = \"gpui-app-kit\"\n"
	entries := strings.Split(strings.TrimSuffix(lock, "\n"), "\n\n")
	name := func(entry string) string {
		_, rest, _ := strings.Cut(entry, "\nname = \"")
		name, _, _ := strings.Cut(rest, "\"")
		return name
	}
	index := -1
	for i, entry := range entries {
		switch name(entry) {
		case "gpui-app-kit":
			index = i
		case slug:
			return "", fmt.Errorf("slug %q is the name of a crate that the app uses", slug)
		}
	}
	if index < 0 {
		return "", errors.New("the kit's Cargo.lock has no entry for the kit itself")
	}
	entries[index] = strings.Replace(entries[index], own, "name = \""+slug+"\"\n", 1)
	// The first entry is the file's header, which has no name.
	slices.SortStableFunc(entries, func(a, b string) int { return strings.Compare(name(a), name(b)) })
	return strings.Join(entries, "\n\n") + "\n", nil
}

func doctor(r *host.Report, env host.Environment) error {
	r.Section("linux desktop")
	r.Line(env.OS == "linux" && env.Arch == "amd64", true, "x86-64 Linux", env.OS+" "+env.Arch,
		"The kit supports only this host so far.")
	if r.Failed {
		return nil
	}
	rust := "Install Rust 1.100.1 or newer. With rustup, run `rustup update stable`."
	r.Version(env, "Rust 1.100.1+", "rustc", rust, 1, 100, 1)
	r.Version(env, "Cargo 1.100.1+", "cargo", rust, 1, 100, 1)
	r.Tool(env, true, "C compiler", "Install gcc (Arch) or build-essential (Debian).", "cc")
	r.Tool(env, true, "ar", "Install binutils.", "ar")

	config := env.Getenv("PKG_CONFIG")
	if config == "" {
		config = "pkg-config"
	}
	_, err := env.Output(config, "--version")
	r.Line(err == nil, true, "pkg-config", config, "Install pkgconf, and check PKG_CONFIG if it is set.")
	if err == nil {
		for _, library := range [][3]string{
			{"fontconfig", "fontconfig", "libfontconfig1-dev"},
			{"xcb", "libxcb", "libxcb1-dev"},
			{"xkbcommon", "libxkbcommon", "libxkbcommon-dev"},
			{"xkbcommon-x11", "libxkbcommon-x11", "libxkbcommon-x11-dev"},
			{"wayland-client", "wayland", "libwayland-dev"},
			{"wayland-cursor", "wayland", "libwayland-dev"},
		} {
			version, err := env.Output(config, "--modversion", library[0])
			detail := strings.TrimSpace(version)
			if err != nil {
				detail = "pkg-config cannot find it"
			}
			r.Line(err == nil, true, library[0], detail, fmt.Sprintf(
				"Install %s (Arch) or %s (Debian). For a custom prefix, check PKG_CONFIG_PATH.", library[1], library[2]))
		}
	}
	fonts, err := env.Output("fc-list", "--format=%{family}\n")
	r.Line(err == nil && strings.TrimSpace(fonts) != "", false, "Desktop fonts", "",
		"Install the fontconfig tools and a font such as DejaVu Sans before launching.")
	r.Line(env.Getenv("WAYLAND_DISPLAY") != "" || env.Getenv("DISPLAY") != "", false, "Wayland or X11 session", "",
		"Launch the app from a desktop session.")
	r.Line(false, false, "Graphics driver", "not checked", "Launch the generated app to confirm that Vulkan or OpenGL works.")
	return nil
}
