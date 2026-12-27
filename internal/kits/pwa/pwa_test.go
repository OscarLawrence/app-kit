package pwa

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	appkit "github.com/OscarLawrence/app-kit"
	"github.com/OscarLawrence/app-kit/internal/host"
	"github.com/OscarLawrence/app-kit/internal/kits/kit"
	"github.com/OscarLawrence/app-kit/internal/project"
	"github.com/OscarLawrence/app-kit/internal/snapshot"
)

func kitFiles(t *testing.T) fs.FS {
	t.Helper()
	_, files, err := snapshot.Load(appkit.Files, "pwa")
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func TestProjectGetsItsOwnIdentity(t *testing.T) {
	name := `Tom's "A&B" <é> $1`
	fill, err := prepare(kitFiles(t), kit.App{Slug: "my-app", License: kit.Proprietary, Holder: "Example Org"}, name)
	if err != nil {
		t.Fatal(err)
	}
	app, err := project.Publish(t.TempDir(), "my-app", fill)
	if err != nil {
		t.Fatal(err)
	}
	read := func(path string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(app, path))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	var manifest, pkg, lock map[string]any
	for path, value := range map[string]*map[string]any{"public/manifest.webmanifest": &manifest, "package.json": &pkg, "package-lock.json": &lock} {
		if err := json.Unmarshal([]byte(read(path)), value); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
	}
	root := lock["packages"].(map[string]any)[""].(map[string]any)
	if manifest["name"] != name || manifest["short_name"] != name || pkg["name"] != "my-app" || pkg["license"] != "UNLICENSED" ||
		lock["name"] != "my-app" || root["name"] != "my-app" || root["license"] != "UNLICENSED" {
		t.Errorf("identity: %v %v %v", manifest, pkg, root)
	}
	if !strings.Contains(read("index.html"), "<title>Tom&#39;s &#34;A&amp;B&#34; &lt;é&gt; $1</title>") {
		t.Error("title is not escaped")
	}
	if !strings.Contains(read("src/app/data.ts"), `APP_ID = "my-app"`) || !strings.HasPrefix(read("README.md"), "# "+name) {
		t.Error("APP_ID or README")
	}
	if !strings.Contains(read("LICENSE-APP-KIT"), "MIT License") {
		t.Error("the kit's license notice is missing")
	}
	if !strings.Contains(read("LICENSE"), "Example Org. All rights reserved.") {
		t.Error("the app's own license is missing")
	}
}

func TestChangedKitIsAnError(t *testing.T) {
	files := fstest.MapFS{}
	original := kitFiles(t)
	if err := fs.WalkDir(original, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, err := fs.ReadFile(original, path)
		files[path] = &fstest.MapFile{Data: data}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	files["src/app/data.ts"].Data = []byte("export const APP_ID = 'renamed';")
	if _, err := prepare(files, kit.App{Slug: "my-app", License: kit.MIT}, ""); err == nil {
		t.Error("a kit without the expected APP_ID was accepted")
	}
	delete(files, "src/app/data.ts")
	if _, err := prepare(files, kit.App{Slug: "my-app", License: kit.MIT}, ""); err == nil {
		t.Error("a kit without data.ts was accepted")
	}
}

func TestDoctorRejectsOldNode(t *testing.T) {
	for version, wanted := range map[string]bool{"v24.0.0": true, "v22.9.0": false} {
		report := &host.Report{Out: &strings.Builder{}}
		if err := doctor(report, host.Environment{Look: func(name string) (string, error) { return name, nil },
			Output: func(string, ...string) (string, error) { return version, nil }}); err != nil {
			t.Fatal(err)
		}
		if report.Failed == wanted {
			t.Errorf("%s: failed=%v", version, report.Failed)
		}
	}
}
