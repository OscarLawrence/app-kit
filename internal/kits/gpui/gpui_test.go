package gpui

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	appkit "github.com/OscarLawrence/app-kit"
	"github.com/OscarLawrence/app-kit/internal/host"
	"github.com/OscarLawrence/app-kit/internal/kits/kit"
	"github.com/OscarLawrence/app-kit/internal/project"
	"github.com/OscarLawrence/app-kit/internal/snapshot"
)

func TestProjectCarriesOnlyItsOwnName(t *testing.T) {
	_, files, err := snapshot.Load(appkit.Files, "gpui")
	if err != nil {
		t.Fatal(err)
	}
	for _, slug := range []string{"deps", "Upper", "a--b", "nul"} {
		if _, err := prepare(files, kit.App{Slug: slug, License: kit.MIT}, nil); err == nil {
			t.Errorf("%q was accepted", slug)
		}
	}
	fill, err := prepare(files, kit.App{Slug: "sample-tool", License: kit.MIT, Holder: "Example Org"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	app, err := project.Publish(t.TempDir(), "sample-tool", fill)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Cargo.toml", "Cargo.lock", "packaging/arch/PKGBUILD", "packaging/arch/sample-tool.desktop"} {
		data, err := os.ReadFile(filepath.Join(app, name))
		if err != nil {
			t.Fatal(err)
		}
		text := string(data)
		if !strings.Contains(text, "sample-tool") || strings.Contains(text, "gpui-app-kit") || strings.Contains(text, "@PACKAGE_NAME@") {
			t.Errorf("%s is not personalized", name)
		}
	}
	for name, part := range map[string]string{"Cargo.toml": `license = "MIT"`, "packaging/arch/PKGBUILD": "license=('MIT' 'MIT')",
		"LICENSE": "Example Org", kit.KitLicense: "MIT License"} {
		if data, err := os.ReadFile(filepath.Join(app, name)); err != nil || !strings.Contains(string(data), part) {
			t.Errorf("%s lacks %q: %v", name, part, err)
		}
	}
}

func TestDoctor(t *testing.T) {
	present := host.Environment{OS: "linux", Arch: "amd64",
		Getenv: func(string) string { return "" },
		Look:   func(name string) (string, error) { return name, nil },
		Output: func(string, ...string) (string, error) { return "1.100.1", nil }}
	run := func(env host.Environment) (bool, string) {
		var out strings.Builder
		report := &host.Report{Out: &out}
		if err := doctor(report, env); err != nil {
			t.Fatal(err)
		}
		return !report.Failed, out.String()
	}
	if ok, text := run(present); !ok {
		t.Errorf("complete host failed:\n%s", text)
	}
	noLibrary := present
	noLibrary.Output = func(name string, args ...string) (string, error) {
		if args[0] == "--modversion" {
			return "", errors.New("not found")
		}
		return "1.100.1", nil
	}
	if ok, text := run(noLibrary); ok || !strings.Contains(text, "libxcb1-dev") {
		t.Errorf("missing libraries passed:\n%s", text)
	}
	old, mac := present, present
	old.Output = func(string, ...string) (string, error) { return "1.99.0", nil }
	mac.OS = "darwin"
	for _, env := range []host.Environment{old, mac} {
		if ok, text := run(env); ok {
			t.Errorf("unsupported host passed:\n%s", text)
		}
	}
}
