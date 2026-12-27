package release

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func put(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// A small made-up SDK: Gui carries an attribution and a static helper module.
func fakeSDK(t *testing.T) (qt, sources string) {
	t.Helper()
	root := t.TempDir()
	qt, sources = filepath.Join(root, "qt"), filepath.Join(root, "src")
	id := func(kind, name string) string { return "SPDXRef-Package-qtbase-" + kind + "-" + name + "-1" }
	gui := id("qt-module", "Gui")
	helper := id("qt-module", "Helper")
	md4c := id("qt-3rdparty-sources", "md4c")
	png := id("qt-bundled-3rdparty-module", "png")
	other := id("qt-3rdparty-sources", "unused")
	document := map[string]any{
		"packages": []map[string]string{
			{"SPDXID": gui, "name": "Gui"},
			{"SPDXID": helper, "name": "Helper"},
			{"SPDXID": md4c, "name": "Gui_Attribution_md4c", "versionInfo": "0.6", "licenseConcluded": "MIT",
				"copyrightText": "Copyright M", "comment": "Information extracted from:\n     " +
					"/src_dir/qtbase/src/md4c/qt_attribution.json\n    Name: MD4C\n    License file: LICENSE.md\n"},
			{"SPDXID": png, "name": "BundledPng", "licenseConcluded": "Zlib", "copyrightText": "Copyright P"},
			{"SPDXID": other, "name": "Unused", "licenseConcluded": "MIT"},
		},
		"files": []map[string]string{{"SPDXID": "F", "fileName": "./lib/libQt6Gui.so.6.12.1"}},
		"relationships": []map[string]string{
			{"spdxElementId": gui, "relationshipType": "CONTAINS", "relatedSpdxElement": "F"},
			{"spdxElementId": gui, "relationshipType": "DEPENDS_ON", "relatedSpdxElement": md4c},
			{"spdxElementId": gui, "relationshipType": "DEPENDS_ON", "relatedSpdxElement": helper},
			{"spdxElementId": helper, "relationshipType": "DEPENDS_ON", "relatedSpdxElement": png},
		},
	}
	data, err := json.Marshal(document)
	if err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(qt, "sbom", "qtbase.spdx.json"), string(data))
	base := filepath.Join(sources, "qtbase-everywhere-src-1")
	put(t, filepath.Join(base, "src/md4c/LICENSE.md"), "md4c license text")
	put(t, filepath.Join(base, "LICENSES/Zlib.txt"), "zlib license text")
	return qt, sources
}

func TestNotices(t *testing.T) {
	qt, sources := fakeSDK(t)
	project, stage := t.TempDir(), t.TempDir()
	put(t, filepath.Join(project, "licensing", "licensing.json"), "{}")
	put(t, filepath.Join(stage, "lib", "libQt6Gui.so.6"), "\x7fELF data")
	put(t, filepath.Join(stage, "bin", "app"), "\x7fELF data")
	o := NoticeOptions{Project: project, Stage: stage, Qt: qt, Sources: sources}
	if _, err := Notices(o); err != nil {
		t.Fatal(err)
	}
	directory := filepath.Join(project, "licensing", "qt-third-party")
	notices := read(t, filepath.Join(directory, "NOTICES.md"))
	for _, part := range []string{"## MD4C 0.6", "md4c license text", "BundledPng", "zlib license text"} {
		if !strings.Contains(notices, part) {
			t.Errorf("notices lack %q", part)
		}
	}
	if strings.Contains(notices, "Unused") {
		t.Error("notices list code the package does not use")
	}
	if got := read(t, filepath.Join(directory, "files.txt")); got != "libQt6Gui.so.6\n" {
		t.Errorf("files.txt: %q", got)
	}

	// A Qt-looking library that the SDK does not know means a wrong SDK.
	put(t, filepath.Join(stage, "lib", "libQt6Mystery.so.6"), "\x7fELF data")
	if _, err := Notices(o); err == nil || !strings.Contains(err.Error(), "libQt6Mystery") {
		t.Errorf("got %v", err)
	}
	os.Remove(filepath.Join(stage, "lib", "libQt6Mystery.so.6"))
	o.Sources = t.TempDir()
	if _, err := Notices(o); err == nil || !strings.Contains(err.Error(), "qtbase sources") {
		t.Errorf("got %v", err)
	}
}

func TestSourceOffer(t *testing.T) {
	sources, output := t.TempDir(), filepath.Join(t.TempDir(), "new", "offer")
	put(t, filepath.Join(sources, "qtbase.tar.xz"), "archive")
	o := OfferOptions{Sources: sources, Output: output, App: "A <b>", Version: "1", Contact: "a@example.org"}
	if err := SourceOffer(o); err != nil {
		t.Fatal(err)
	}
	page := read(t, filepath.Join(output, "index.html"))
	if !strings.Contains(page, "A &lt;b&gt;") || !strings.Contains(page, "qtbase.tar.xz") {
		t.Errorf("page: %s", page)
	}
	if err := SourceOffer(o); err == nil {
		t.Error("an existing offer was overwritten")
	}
}

func TestRelinkScript(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("relink-kit is refused on Windows")
	}
	build, output := t.TempDir(), t.TempDir()
	put(t, filepath.Join(build, "objects", "main.o"), "object")
	put(t, filepath.Join(build, "libapp.a"), "archive")
	command := ": && /usr/bin/c++ -O2 objects/main.o -o app -Wl,-rpath,/sdk/lib /sdk/lib/libQt6Core.so " +
		"libapp.a " + build + "/libapp.a && :"
	script, err := relinkScript(command, build, "/sdk", output)
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{`"${CXX:-c++}" -O2 objects/main.o -o app`, `"$QT"/lib/libQt6Core.so`,
		`'-Wl,-rpath,$ORIGIN/../lib'`} {
		if !strings.Contains(script, part) {
			t.Errorf("script lacks %q:\n%s", part, script)
		}
	}
	if strings.Contains(script, build) || strings.Contains(script, "/sdk/") {
		t.Errorf("script keeps build or SDK paths:\n%s", script)
	}
	for _, name := range []string{"objects/main.o", "libapp.a"} {
		read(t, filepath.Join(output, name))
	}
	if _, err := relinkScript(`: && c++ main.o -o "my app" && :`, build, "/sdk", output); err == nil {
		t.Error("quoting was accepted")
	}
}
