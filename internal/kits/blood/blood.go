// Package blood is App Kit for Blood behind the shared CLI: installable web
// apps and optional Linux desktop apps from one view.
package blood

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"html"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/OscarLawrence/app-kit/internal/host"
	"github.com/OscarLawrence/app-kit/internal/kits/kit"
	"github.com/OscarLawrence/app-kit/internal/project"
)

const installLicenses = `    install -Dm644 -t "$pkgdir/usr/share/licenses/$pkgname" \
        "$startdir/../../LICENSE" "$startdir/../../LICENSE-APP-KIT"
`

// Kit describes the Blood kit.
var Kit = kit.Kit{
	Name:    "blood",
	Summary: "installable web apps and Linux desktop apps in Blood",
	Sources: []string{".gitignore", "AGENTS.md", "LICENSE", "README.md.in", "package.blood", "package.lock",
		"e2e", "packaging", "scripts", "src", "web"},
	Owned: []string{"src/desktop.blood", "src/kit", "src/web.blood", "web/js", "web/sw.js", "web/ui.wgsl", "scripts", "packaging"},
	New: func(flags *flag.FlagSet) func(fs.FS, kit.App, *kit.Prompt) (kit.Fill, error) {
		name := flags.String("display-name", "", "name shown to users (default: made from the slug)")
		return func(files fs.FS, app kit.App, _ *kit.Prompt) (kit.Fill, error) { return prepare(files, app, *name) }
	},
	Doctor: func(*flag.FlagSet) func(*host.Report, host.Environment) error {
		return doctor
	},
}

type edit struct {
	old, new string
	count    int
}

// prepare copies the kit, which is itself a working app, and gives it a new
// identity. An edit that no longer fits the kit is an error, not a silent skip.
func prepare(files fs.FS, app kit.App, displayName string) (kit.Fill, error) {
	slug := app.Slug
	if err := project.CheckSlug(slug); err != nil {
		return nil, err
	}
	name, err := project.DisplayName(displayName, slug)
	if err != nil {
		return nil, err
	}
	licenseText, err := app.LicenseText()
	if err != nil {
		return nil, err
	}
	var encoded bytes.Buffer
	encoder := json.NewEncoder(&encoded)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(name); err != nil {
		return nil, err
	}
	quoted := strings.TrimSpace(encoded.String())
	slugQuoted := `"` + slug + `"`
	desktop := "packaging/arch/blood-app-kit.desktop"
	edits := map[string][]edit{
		"package.blood":  {{`    name: "blood-app-kit"`, `    name: ` + slugQuoted, 1}},
		"web/index.html": {{`<title>Blood App Kit</title>`, `<title>` + html.EscapeString(name) + `</title>`, 1}},
		"web/manifest.webmanifest": {
			{`"name": "Blood App Kit"`, `"name": ` + quoted, 1},
			{`"short_name": "Blood App Kit"`, `"short_name": ` + quoted, 1},
		},
		"src/kit/platform.blood": {{`APP_SLUG: str = "blood-app-kit"`, `APP_SLUG: str = ` + slugQuoted, 1}},
		"src/desktop.blood":      {{`ui.run("Blood App Kit",`, `ui.run(` + quoted + `,`, 1}},
		desktop: {
			{`Name=Blood App Kit`, `Name=` + name, 1},
			{`Exec=/usr/bin/blood-app-kit`, `Exec=/usr/bin/` + slug, 1},
		},
		"packaging/arch/PKGBUILD": {{`pkgname=blood-app-kit`, `pkgname=` + slug, 1}},
	}
	readme, err := fs.ReadFile(files, "README.md.in")
	if err != nil {
		return nil, err
	}
	output := map[string][]byte{}
	err = fs.WalkDir(files, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, err := fs.ReadFile(files, path)
		if err != nil {
			return err
		}
		if path == "README.md.in" {
			return nil
		}
		for _, e := range edits[path] {
			if found := bytes.Count(data, []byte(e.old)); found != e.count {
				return fmt.Errorf("%s: expected %q %d time(s), found %d", path, e.old, e.count, found)
			}
			data = bytes.ReplaceAll(data, []byte(e.old), []byte(e.new))
		}
		delete(edits, path)
		target := path
		if target == "LICENSE" {
			target = kit.KitLicense
		}
		if target == desktop {
			target = "packaging/arch/" + slug + ".desktop"
		}
		output[target] = data
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(edits) != 0 {
		return nil, fmt.Errorf("the kit snapshot lacks files that carry the app's identity: %v", edits)
	}
	output["LICENSE"] = []byte(licenseText)
	output["README.md"] = []byte(strings.NewReplacer("@NAME@", name, "@SLUG@", slug).Replace(string(readme)))
	arch := "LicenseRef-Proprietary"
	if app.License == kit.MIT {
		arch = "MIT"
	}
	pkgbuild := string(output["packaging/arch/PKGBUILD"])
	for _, insert := range [][2]string{
		{"arch=('x86_64')\n", "license=('" + arch + "' 'MIT')\n"},
		{"package() {\n", installLicenses},
	} {
		if strings.Count(pkgbuild, insert[0]) != 1 {
			return nil, fmt.Errorf("packaging/arch/PKGBUILD has no single line %q", strings.TrimSpace(insert[0]))
		}
		pkgbuild = strings.Replace(pkgbuild, insert[0], insert[0]+insert[1], 1)
	}
	output["packaging/arch/PKGBUILD"] = []byte(pkgbuild)
	return func(tree string) error {
		for path, data := range output {
			if err := project.Write(filepath.Join(tree, filepath.FromSlash(path)), data, 0o666); err != nil {
				return err
			}
		}
		return nil
	}, nil
}

func doctor(r *host.Report, env host.Environment) error {
	r.Section("blood")
	r.Version(env, "Blood 0.0.25+", "blood",
		"Install Blood 0.0.25 from https://github.com/anomalyco/blood, then add ~/.blood/bin to PATH.", 0, 0, 25)
	r.Version(env, "Clang 16+", "clang", "Install Clang 16 or newer (Arch: sudo pacman -S clang).", 16)

	wasmLd, err := env.Look("wasm-ld")
	if err != nil {
		if set := env.Getenv("BLOOD_WASM_LD"); set != "" && env.Exists(set) {
			wasmLd, err = set, nil
		}
	}
	if err != nil {
		if rustc, lookErr := env.Look("rustc"); lookErr == nil {
			if sysroot, outErr := env.Output(rustc, "--print", "sysroot"); outErr == nil {
				root := strings.TrimSpace(sysroot)
				if matches, _ := filepath.Glob(filepath.Join(root, "lib", "rustlib", "*", "bin", "gcc-ld", "wasm-ld")); len(matches) > 0 {
					wasmLd, err = matches[0], nil
				}
			}
		}
	}
	if err == nil {
		r.Line(true, true, "wasm-ld", wasmLd, "")
	} else {
		r.Line(false, true, "wasm-ld", "not on PATH",
			"Install lld (Arch: sudo pacman -S lld), or set BLOOD_WASM_LD to a wasm-ld path.")
	}

	r.Section("web")
	r.Version(env, "Python 3", "python3", "Install Python 3 for the web build.", 3)
	server := ""
	for _, names := range [][]string{
		{"google-chrome-stable", "google-chrome", "chromium", "chromium-browser", "firefox"},
		{"python3", "node", "bun"},
	} {
		for _, name := range names {
			if path, lookErr := env.Look(name); lookErr == nil {
				server = path
				break
			}
		}
		if server != "" {
			break
		}
	}
	detail := server
	if detail == "" {
		detail = "not on PATH"
	}
	r.Line(server != "", true, "Browser or static server", detail,
		"Install a browser, or a static server such as Python 3 (`python3 -m http.server`).")

	r.Section("native (optional)")
	wgpu := ""
	for _, path := range []string{"/usr/lib/libwgpu_native.so", "/usr/local/lib/libwgpu_native.so"} {
		if env.Exists(path) {
			wgpu = path
			break
		}
	}
	detail = wgpu
	if detail == "" {
		detail = "not found in /usr/lib or /usr/local/lib"
	}
	r.Line(wgpu != "", false, "wgpu-native", detail,
		"Install wgpu-native for the optional native build (Arch: sudo pacman -S wgpu-native).")
	vulkan := ""
	for _, path := range []string{"/usr/share/vulkan/icd.d", "/etc/vulkan/icd.d"} {
		if env.Exists(path) {
			vulkan = path
			break
		}
	}
	detail = vulkan
	if detail == "" {
		detail = "no Vulkan driver found"
	}
	r.Line(vulkan != "", false, "Vulkan driver", detail,
		"Install a Vulkan loader and driver (Arch: sudo pacman -S vulkan-icd-loader mesa or vulkan-intel).")
	return nil
}
