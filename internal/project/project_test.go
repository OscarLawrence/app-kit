package project

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestDisplayName(t *testing.T) {
	for _, test := range [][3]string{{"", "my-app", "My App"}, {"Été", "x", "Été"}} {
		if got, err := DisplayName(test[0], test[1]); err != nil || got != test[2] {
			t.Errorf("%q: %q, %v", test, got, err)
		}
	}
	if _, err := DisplayName("a\nb", "x"); err == nil {
		t.Error("a line break was accepted")
	}
}

func TestRecordIsFoundFromASubdirectory(t *testing.T) {
	root := t.TempDir()
	if _, err := Find(root); err == nil {
		t.Error("found a record in an empty directory")
	}
	for name, text := range map[string]string{"kit/deep/a.txt": "one\ntwo\n", "kit.txt": "x", "mine.txt": "y"} {
		if err := Write(filepath.Join(root, filepath.FromSlash(name)), []byte(text), 0o666); err != nil {
			t.Fatal(err)
		}
	}
	saved := Record{Kit: "pwa", Version: "v1", Commit: "abc"}
	if err := saved.Track(root, []string{"kit", "kit.txt", "absent"}); err != nil {
		t.Fatal(err)
	}
	if len(saved.Files) != 2 || saved.Files["kit/deep/a.txt"] != Digest([]byte("one\r\ntwo\r\n")) {
		t.Errorf("tracked %v", saved.Files)
	}
	if err := saved.Save(root); err != nil {
		t.Fatal(err)
	}
	deep := filepath.Join(root, "src", "app")
	if err := os.MkdirAll(deep, 0o777); err != nil {
		t.Fatal(err)
	}
	saved.Format = 1
	if got, err := Find(deep); err != nil || !reflect.DeepEqual(got, saved) {
		t.Errorf("%+v, %v", got, err)
	}
	if err := os.WriteFile(filepath.Join(root, RecordName), []byte(`{"format":2}`), 0o666); err != nil {
		t.Fatal(err)
	}
	if _, err := Find(deep); err == nil {
		t.Error("an unknown format was accepted")
	}
}
