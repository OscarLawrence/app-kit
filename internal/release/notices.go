// Package release prepares what distributing a Qt application takes: Qt's
// third-party notices, the source offer and the relink kit. Nothing here is
// legal review.
package release

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// NoticeOptions selects a staged package and the Qt it carries.
type NoticeOptions struct {
	Project, Stage, Qt, Sources string
	// Modules names the Qt modules of a static build, which leaves no files.
	Modules string
}

type spdxPackage struct {
	ID        string `json:"SPDXID"`
	Name      string `json:"name"`
	Version   string `json:"versionInfo"`
	License   string `json:"licenseConcluded"`
	Copyright string `json:"copyrightText"`
	Comment   string `json:"comment"`
}

type sbom struct {
	packages map[string]spdxPackage
	owners   map[string][]string // binary key to owning packages
	depends  map[string][]string
	shared   map[string]bool // packages that are a shared library of their own
	extract  map[string]string
}

var sharedSuffix = regexp.MustCompile(`\.so(\.[0-9]+)*$`)

// binaryKey drops the version of a shared library's name.
func binaryKey(name string) string {
	return sharedSuffix.ReplaceAllString(name, ".so")
}

// loadSBOM reads the SBOMs of one SDK, or of several separated by commas for a
// package with several architectures.
func loadSBOM(qt string) (*sbom, error) {
	var files []string
	for _, directory := range strings.Split(qt, ",") {
		found, err := filepath.Glob(filepath.Join(directory, "sbom", "*.spdx.json"))
		if err != nil {
			return nil, err
		}
		if len(found) == 0 {
			return nil, fmt.Errorf("no sbom/*.spdx.json in %s: use the Qt SDK that built the package", directory)
		}
		files = append(files, found...)
	}
	s := &sbom{map[string]spdxPackage{}, map[string][]string{}, map[string][]string{}, map[string]bool{},
		map[string]string{}}
	for _, name := range files {
		data, err := os.ReadFile(name)
		if err != nil {
			return nil, err
		}
		var document struct {
			Packages []spdxPackage `json:"packages"`
			Files    []struct {
				ID   string `json:"SPDXID"`
				Name string `json:"fileName"`
			} `json:"files"`
			Relationships []struct {
				From string `json:"spdxElementId"`
				Type string `json:"relationshipType"`
				To   string `json:"relatedSpdxElement"`
			} `json:"relationships"`
			Extracted []struct {
				ID   string `json:"licenseId"`
				Text string `json:"extractedText"`
			} `json:"hasExtractedLicensingInfos"`
		}
		if err := json.Unmarshal(data, &document); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		for _, p := range document.Packages {
			s.packages[p.ID] = p
		}
		for _, l := range document.Extracted {
			s.extract[l.ID] = l.Text
		}
		keys := map[string]string{}
		for _, f := range document.Files {
			keys[f.ID] = binaryKey(filepath.Base(f.Name))
		}
		for _, r := range document.Relationships {
			switch r.Type {
			case "CONTAINS":
				if key, ok := keys[r.To]; ok {
					if !slices.Contains(s.owners[key], r.From) {
						s.owners[key] = append(s.owners[key], r.From)
					}
					if strings.HasSuffix(key, ".so") || strings.HasSuffix(key, ".dll") ||
						strings.HasSuffix(key, ".dylib") || !strings.Contains(key, ".") {
						s.shared[r.From] = true
					}
				}
			case "DEPENDS_ON":
				s.depends[r.From] = append(s.depends[r.From], r.To)
			}
		}
	}
	return s, nil
}

func thirdParty(p spdxPackage) bool {
	return !strings.Contains(p.ID, "system-3rdparty") &&
		(strings.Contains(p.ID, "3rdparty-sources") || strings.Contains(p.ID, "bundled-3rdparty-module"))
}

func isModule(p spdxPackage) bool {
	return strings.Contains(p.ID, "-qt-module-")
}

// components walks from the owning packages to the third-party code compiled
// into them: attributions, and Qt's static helper modules.
func (s *sbom) components(roots []string) []spdxPackage {
	seen := map[string]bool{}
	var found []spdxPackage
	var walk func(string)
	walk = func(id string) {
		for _, next := range s.depends[id] {
			p, ok := s.packages[next]
			if !ok || seen[next] || !(thirdParty(p) || isModule(p) && !s.shared[next]) {
				continue
			}
			seen[next] = true
			if thirdParty(p) {
				found = append(found, p)
			}
			walk(next)
		}
	}
	for _, root := range roots {
		walk(root)
	}
	return found
}

func isBinary(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	magic := make([]byte, 4)
	if _, err := io.ReadFull(f, magic); err != nil {
		return false
	}
	switch {
	case bytes.Equal(magic, []byte("\x7fELF")), bytes.Equal(magic[:2], []byte("MZ")),
		bytes.Equal(magic, []byte{0xcf, 0xfa, 0xed, 0xfe}), bytes.Equal(magic, []byte{0xca, 0xfe, 0xba, 0xbe}):
		return true
	}
	return false
}

var (
	qtName  = regexp.MustCompile(`(?i)^(lib)?Qt6[A-Za-z0-9]*[._]|^lib(plugins|qml)_|^Qt[A-Z][A-Za-z0-9]*$`)
	icuName = regexp.MustCompile(`^libicu(i18n|uc|data)\.so(\.([0-9]+))?`)
)

// packaged returns the Qt binaries in the stage by file name, and the ICU
// libraries that Qt's Linux SDK carries.
func packaged(stage string, s *sbom) (qt []string, icu map[string]string, err error) {
	icu = map[string]string{}
	var unknown []string
	err = filepath.WalkDir(stage, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || !entry.Type().IsRegular() || !isBinary(path) {
			return err
		}
		name := entry.Name()
		switch {
		case icuName.MatchString(name):
			icu[name] = icuName.FindStringSubmatch(name)[3]
		case len(s.owners[binaryKey(name)]) > 0:
			qt = append(qt, name)
		default:
			relative := filepath.ToSlash(path[len(stage):])
			if qtName.MatchString(name) || strings.Contains(relative, "/plugins/") ||
				strings.Contains(relative, "/PlugIns/") || strings.Contains(relative, "/qml/Qt") {
				unknown = append(unknown, relative)
			}
		}
		return nil
	})
	if err == nil && len(unknown) > 0 {
		err = fmt.Errorf("files that look like Qt are not in this SDK's SBOM (wrong --qt?): %s",
			strings.Join(unknown, ", "))
	}
	return qt, icu, err
}

var (
	extracted   = regexp.MustCompile(`Information extracted from:\s*/src_dir/([^\s]+)/qt_attribution\.json`)
	licenseFile = regexp.MustCompile(`(?m)^\s*License file: (.+?)\s*$`)
	entryName   = regexp.MustCompile(`(?m)^\s*Name: (.+?)\s*$`)
	licenseID   = regexp.MustCompile(`[A-Za-z0-9.+-]+`)
)

// sourceRoot finds the unpacked sources of a module, such as qtbase or
// qtbase-everywhere-src-6.12.1.
func sourceRoot(sources, module string) (string, error) {
	candidates, err := filepath.Glob(filepath.Join(sources, module+"*"))
	if err != nil {
		return "", err
	}
	for _, path := range candidates {
		if info, err := os.Stat(filepath.Join(path, "LICENSES")); err == nil && info.IsDir() {
			return path, nil
		}
	}
	return "", fmt.Errorf("--qt-source has no %s sources with a LICENSES directory", module)
}

// texts returns the license texts of a component as name and content pairs.
func (s *sbom) texts(p spdxPackage, sources string) ([][2]string, error) {
	module := strings.Split(strings.TrimPrefix(p.ID, "SPDXRef-Package-"), "-")[0]
	root, err := sourceRoot(sources, module)
	if err != nil {
		return nil, err
	}
	if match, file := extracted.FindStringSubmatch(p.Comment), licenseFile.FindStringSubmatch(p.Comment); match != nil && file != nil {
		directory := strings.TrimPrefix(match[1], module)
		path := filepath.Join(root, filepath.FromSlash(directory), filepath.FromSlash(file[1]))
		if inside, err := filepath.Rel(root, path); err != nil || strings.HasPrefix(inside, "..") {
			return nil, fmt.Errorf("%s: license file outside the sources: %s", p.Name, file[1])
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", p.Name, err)
		}
		inside, _ := filepath.Rel(root, path)
		return [][2]string{{module + "/" + filepath.ToSlash(inside), string(data)}}, nil
	}
	var texts [][2]string
	for _, id := range licenseID.FindAllString(p.License, -1) {
		if id == "AND" || id == "OR" || id == "WITH" || id == "NOASSERTION" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(root, "LICENSES", id+".txt"))
		if text, ok := s.extract[id]; errors.Is(err, fs.ErrNotExist) && ok {
			data, err = []byte(text), nil
		}
		if err != nil {
			return nil, fmt.Errorf("%s: no text for license %s: %w", p.Name, id, err)
		}
		texts = append(texts, [2]string{id, string(data)})
	}
	if len(texts) == 0 {
		return nil, fmt.Errorf("%s: no license recorded", p.Name)
	}
	return texts, nil
}

// Notices writes licensing/qt-third-party/ for the Qt binaries in a package.
func Notices(o NoticeOptions) (string, error) {
	s, err := loadSBOM(o.Qt)
	if err != nil {
		return "", err
	}
	stage, err := filepath.EvalSymlinks(o.Stage)
	if err != nil {
		return "", err
	}
	stage = filepath.Clean(stage)
	files, icu, err := packaged(stage, s)
	if err != nil {
		return "", err
	}
	var roots []string
	for _, name := range files {
		roots = append(roots, s.owners[binaryKey(name)]...)
	}
	for _, module := range strings.Split(o.Modules, ",") {
		if module == "" {
			continue
		}
		found := false
		for id, p := range s.packages {
			if isModule(p) && p.Name == module {
				roots = append(roots, id)
				found = true
			}
		}
		if !found {
			return "", fmt.Errorf("no Qt module named %s in the SBOM", module)
		}
	}
	if len(roots) == 0 {
		return "", errors.New("the package holds no Qt binaries, so it needs no Qt notices")
	}
	slices.Sort(roots)
	roots = slices.Compact(roots)
	components := s.components(roots)
	// A plugin or static module may itself be the third-party entry.
	for _, root := range roots {
		if p := s.packages[root]; thirdParty(p) {
			components = append(components, p)
		}
	}
	key := func(p spdxPackage) string {
		name := p.Name
		if match := entryName.FindStringSubmatch(p.Comment); match != nil {
			name = match[1]
		}
		return strings.ToLower(name) + "\x00" + p.Version + "\x00" + p.Copyright
	}
	slices.SortFunc(components, func(a, b spdxPackage) int {
		return strings.Compare(key(a)+a.ID, key(b)+b.ID)
	})
	components = slices.CompactFunc(components, func(a, b spdxPackage) bool { return key(a) == key(b) })

	var list, appendix strings.Builder
	printed := map[string]bool{}
	for _, p := range components {
		name := p.Name
		if match := entryName.FindStringSubmatch(p.Comment); match != nil {
			name = match[1]
		}
		texts, err := s.texts(p, o.Sources)
		if err != nil {
			return "", err
		}
		var references []string
		for _, text := range texts {
			references = append(references, text[0])
			if !printed[text[0]] {
				printed[text[0]] = true
				fmt.Fprintf(&appendix, "\n### %s\n\n~~~~text\n%s\n~~~~\n", text[0],
					strings.TrimRight(strings.ReplaceAll(text[1], "\r\n", "\n"), "\n"))
			}
		}
		fmt.Fprintf(&list, "\n## %s %s\n\nLicense: %s\n\n%s\n\nText: %s\n", name, p.Version, p.License,
			strings.TrimSpace(p.Copyright), strings.Join(references, ", "))
	}
	for name, version := range icu {
		if !printed["ICU"] {
			printed["ICU"] = true
			root, err := sourceRoot(o.Sources, "qtbase")
			if err != nil {
				return "", err
			}
			text, err := os.ReadFile(filepath.Join(root, "LICENSES", "Unicode-3.0.txt"))
			if err != nil {
				return "", err
			}
			fmt.Fprintf(&list, "\n## ICU %s\n\nLicense: Unicode-3.0\n\nCopyright © Unicode, Inc. and others.\n\nText: Unicode-3.0 (ICU)\n", version)
			fmt.Fprintf(&appendix, "\n### Unicode-3.0 (ICU)\n\n~~~~text\n%s\n~~~~\n", bytes.TrimRight(text, "\n"))
		}
		files = append(files, name)
	}
	slices.Sort(files)
	files = slices.Compact(files)

	notices := "# Third-party code in Qt\n\n" +
		"Generated by app-kit-for-qt qt-notices from the Qt SBOM and sources for the Qt\n" +
		"files in this package. It lists what Qt's build records as compiled in.\n" +
		list.String() + "\n# License texts\n" + appendix.String()
	directory := filepath.Join(o.Project, "licensing", "qt-third-party")
	if _, err := os.Stat(filepath.Join(o.Project, "licensing")); err != nil {
		return "", fmt.Errorf("not a generated project: %w", err)
	}
	if err := os.MkdirAll(directory, 0o777); err != nil {
		return "", err
	}
	// files.txt goes last: the check needs both.
	for _, output := range [][2]string{{"NOTICES.md", notices}, {"files.txt", strings.Join(files, "\n") + "\n"}} {
		if err := replaceFile(filepath.Join(directory, output[0]), []byte(output[1])); err != nil {
			return "", err
		}
	}
	return fmt.Sprintf("%s: %d Qt files, %d third-party components\nBuild and stage again so the package carries them.",
		directory, len(files), len(components)+min(len(icu), 1)), nil
}

func replaceFile(path string, data []byte) error {
	temporary, err := os.CreateTemp(filepath.Dir(path), ".notices-*")
	if err != nil {
		return err
	}
	defer os.Remove(temporary.Name())
	_, err = temporary.Write(data)
	if closing := temporary.Close(); err == nil {
		err = closing
	}
	if err == nil {
		err = os.Chmod(temporary.Name(), 0o644)
	}
	if err == nil {
		err = os.Rename(temporary.Name(), path)
	}
	return err
}
