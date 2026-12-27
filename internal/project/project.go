// Package project holds what every kit's generator shares: the rules for names,
// the record left in a generated app, and publishing without overwriting.
package project

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

var slugPattern = regexp.MustCompile(`^[a-z][a-z0-9]*(?:-[a-z0-9]+)*$`)

// WindowsReserved reports whether Windows refuses a file of this name.
func WindowsReserved(name string) bool {
	upper := strings.ToUpper(name)
	switch upper {
	case "CON", "PRN", "AUX", "NUL":
		return true
	}
	return len(upper) == 4 && (strings.HasPrefix(upper, "COM") || strings.HasPrefix(upper, "LPT")) &&
		upper[3] >= '1' && upper[3] <= '9'
}

// CheckSlug applies the naming rule that all kits share.
func CheckSlug(slug string) error {
	if !slugPattern.MatchString(slug) || len(slug) > 64 {
		return errors.New("slug must be 1–64 lowercase ASCII letters/digits with single hyphen separators, starting with a letter")
	}
	if WindowsReserved(slug) {
		return errors.New("slug is a Windows-reserved name")
	}
	return nil
}

// OneLine reports whether text is trimmed, single-line and 1–120 characters.
func OneLine(text string) bool {
	return utf8.ValidString(text) && text != "" && text == strings.TrimSpace(text) &&
		utf8.RuneCountInString(text) <= 120 &&
		strings.IndexFunc(text, func(r rune) bool { return unicode.In(r, unicode.Cc, unicode.Zl, unicode.Zp) }) < 0
}

// DisplayName returns name, or one made from the slug if name is empty.
func DisplayName(name, slug string) (string, error) {
	if name == "" {
		words := strings.Split(slug, "-")
		for i, word := range words {
			if word != "" {
				words[i] = strings.ToUpper(word[:1]) + word[1:]
			}
		}
		name = strings.Join(words, " ")
	}
	if !OneLine(name) {
		return "", errors.New("display name must be 1–120 characters on one line without controls or surrounding whitespace")
	}
	return name, nil
}

// RecordName is the file that marks a generated app.
const RecordName = "app-kit.json"

// Record says which kit an app came from.
type Record struct {
	Format  int    `json:"format"`
	Kit     string `json:"kit"`
	Version string `json:"kit_version"`
	Commit  string `json:"kit_commit"`
	// Files holds the checksums of the kit's own files as they were created, so
	// that later changes to them can be found.
	Files map[string]string `json:"kit_files,omitempty"`
}

// Digest returns the SHA-256 of a file. Line endings do not count, because Git
// may convert them.
func Digest(data []byte) string {
	sum := sha256.Sum256(bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n")))
	return hex.EncodeToString(sum[:])
}

// Track records the files at or below the given paths of a new project. Paths
// that the project does not have are skipped.
func (r *Record) Track(tree string, paths []string) error {
	r.Files = map[string]string{}
	for _, path := range paths {
		err := filepath.WalkDir(filepath.Join(tree, filepath.FromSlash(path)), func(file string, entry fs.DirEntry, err error) error {
			if errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			if err != nil || entry.IsDir() {
				return err
			}
			data, err := os.ReadFile(file)
			if err != nil {
				return err
			}
			name, err := filepath.Rel(tree, file)
			r.Files[filepath.ToSlash(name)] = Digest(data)
			return err
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// Save writes the record into a new project.
func (r Record) Save(tree string) error {
	r.Format = 1
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	return Write(filepath.Join(tree, RecordName), append(data, '\n'), 0o666)
}

// Find reads the record of the app that contains directory.
func Find(directory string) (Record, error) {
	var record Record
	directory, err := filepath.Abs(directory)
	if err != nil {
		return record, err
	}
	for {
		path := filepath.Join(directory, RecordName)
		data, err := os.ReadFile(path)
		if err == nil {
			if err := json.Unmarshal(data, &record); err != nil {
				return record, fmt.Errorf("%s: %w", path, err)
			}
			if record.Format != 1 {
				return record, fmt.Errorf("%s: unsupported format %d", path, record.Format)
			}
			return record, nil
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return record, err
		}
		parent := filepath.Dir(directory)
		if parent == directory {
			return record, fmt.Errorf("no %s here or in a parent directory", RecordName)
		}
		directory = parent
	}
}
