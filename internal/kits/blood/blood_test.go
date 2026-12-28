package blood

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/OscarLawrence/app-kit/internal/kits/kit"
	"github.com/OscarLawrence/app-kit/internal/project"
)

// Read the current sources so these tests can run before the kit is packed.
func templateFiles(t *testing.T) fstest.MapFS {
	t.Helper()
	source := os.DirFS("../../../kits/blood")
	files := fstest.MapFS{}
	for _, root := range Kit.Sources {
		err := fs.WalkDir(source, root, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() {
				switch path {
				case "e2e/node_modules", "packaging/arch/src", "packaging/arch/pkg":
					return fs.SkipDir
				}
				return nil
			}
			data, err := fs.ReadFile(source, path)
			files[path] = &fstest.MapFile{Data: data}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	return files
}

func TestGeneratedChecklist(t *testing.T) {
	const slug = "sample-list"
	const name = `A&B "Checkliste" <é>`
	fill, err := prepare(templateFiles(t), kit.App{Slug: slug, License: kit.MIT, Holder: "Example"}, name)
	if err != nil {
		t.Fatal(err)
	}
	tree, err := project.Publish(t.TempDir(), slug, fill)
	if err != nil {
		t.Fatal(err)
	}
	read := func(path string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(tree, filepath.FromSlash(path)))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	var identity struct {
		Name        string
		ShortName   string `json:"short_name"`
		Description string
	}
	if err := json.Unmarshal([]byte(read("web/manifest.webmanifest")), &identity); err != nil {
		t.Fatal(err)
	}
	for field, got := range map[string]string{"name": identity.Name, "short name": identity.ShortName} {
		if got != name {
			t.Errorf("%s = %q, want %q", field, got, name)
		}
	}
	if identity.Description != "A local-first starter app in Blood" {
		t.Errorf("manifest description = %q", identity.Description)
	}
	want := map[string]string{
		"src/kit/platform.blood":             `APP_SLUG: str = "sample-list"`,
		"src/desktop.blood":                  `ui.run("A&B \"Checkliste\" <é>",`,
		"package.blood":                      `name: "sample-list"`,
		"web/index.html":                     `<title>A&amp;B &#34;Checkliste&#34; &lt;é&gt;</title>`,
		"packaging/arch/sample-list.desktop": "Exec=/usr/bin/sample-list",
		"README.md":                          "./dist/sample-list",
	}
	for path, needle := range want {
		if !strings.Contains(read(path), needle) {
			t.Errorf("%s lacks %q", path, needle)
		}
	}
	for _, path := range []string{"e2e/browser.cjs", "e2e/package-lock.json", "src/view_tests.blood"} {
		read(path)
	}
	record := project.Record{}
	if err := record.Track(tree, Kit.Owned); err != nil {
		t.Fatal(err)
	}
	for _, owned := range []string{"src/kit/platform.blood", "src/kit/ui.blood", "web/js/bridge.js", "web/sw.js"} {
		if record.Files[owned] == "" {
			t.Errorf("kit file %s was not tracked", owned)
		}
	}
	for _, editable := range []string{"src/view.blood", "src/checklist_backup.blood", "e2e/browser.cjs"} {
		if record.Files[editable] != "" {
			t.Errorf("example file %s was tracked", editable)
		}
	}
}

func TestMissingPlatformIdentityIsAnError(t *testing.T) {
	files := templateFiles(t)
	files["src/kit/platform.blood"].Data = []byte(`pub const APP_SLUG: str = "surprise"`)
	if _, err := prepare(files, kit.App{Slug: "sample-list", License: kit.MIT, Holder: "Example"}, ""); err == nil {
		t.Fatal("generator accepted a missing platform identity")
	}
}
