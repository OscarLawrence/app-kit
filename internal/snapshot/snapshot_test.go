package snapshot

import (
	"bytes"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

func TestPackAndLoad(t *testing.T) {
	source := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		command := exec.Command("git", append([]string{"-C", source, "-c", "user.name=T", "-c", "user.email=t@example.org",
			"-c", "commit.gpgsign=false", "-c", "core.autocrlf=false"}, args...)...)
		if output, err := command.CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, output)
		}
	}
	put := func(name, text string) {
		t.Helper()
		path := filepath.Join(source, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o777); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o666); err != nil {
			t.Fatal(err)
		}
	}
	run("init", "-q")
	put("kits/demo/kit/a.txt", "committed")
	put("kits/demo/other.txt", "not listed")
	put("kit/a.txt", "outside the kit")
	run("add", ".")
	run("commit", "-qm", "one")
	run("tag", "demo-v1.2.3")
	run("tag", "v9.0.0")
	put("kits/demo/kit/a.txt", "work in progress")

	archive, manifest, err := Pack("demo", source, "HEAD", []string{"kit"})
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := Pack("demo", source, "HEAD", []string{"kit"})
	if err != nil || !bytes.Equal(archive, again) {
		t.Errorf("packing twice differs: %v", err)
	}
	if _, _, err := Pack("demo", source, "HEAD", []string{"missing"}); err == nil {
		t.Error("a missing path was accepted")
	}
	files := fstest.MapFS{"snapshots/demo.zip": {Data: archive}, "snapshots/demo.json": {Data: manifest}}
	pinned, contents, err := Load(files, "demo")
	if err != nil || len(pinned.Files) != 1 {
		t.Fatalf("%+v, %v", pinned, err)
	}
	if pinned.Version != "v1.2.3" {
		t.Errorf("version %q", pinned.Version)
	}
	if data, err := fs.ReadFile(contents, "kit/a.txt"); err != nil || string(data) != "committed" {
		t.Errorf("%q, %v", data, err)
	}
	files["snapshots/demo.zip"].Data = append(bytes.Clone(archive), 0)
	if _, _, err := Load(files, "demo"); err == nil || !strings.Contains(err.Error(), "SHA-256 mismatch") {
		t.Errorf("damaged archive: %v", err)
	}
}
