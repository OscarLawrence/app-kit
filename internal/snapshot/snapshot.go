// Package snapshot packs the files that the CLI needs from a kit's directory
// at one commit, and verifies them before use.
package snapshot

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"io/fs"
	"os/exec"
	"regexp"
	"slices"
	"strings"
)

var commitPattern = regexp.MustCompile(`^(?:[0-9a-f]{40}|[0-9a-f]{64})$`)

// Manifest pins the content of a snapshot.
type Manifest struct {
	Format        int               `json:"format"`
	Kit           string            `json:"kit"`
	Version       string            `json:"version"`
	Commit        string            `json:"commit"`
	ArchiveSHA256 string            `json:"archive_sha256"`
	Files         map[string]string `json:"files"`
}

// Paths returns where a kit's archive and manifest are stored.
func Paths(kit string) (archive, manifest string) {
	return "snapshots/" + kit + ".zip", "snapshots/" + kit + ".json"
}

// Dir returns the directory of a kit in this repository.
func Dir(kit string) string { return "kits/" + kit }

func digest(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// Load verifies a kit's snapshot and returns its files.
func Load(files fs.FS, kit string) (Manifest, fs.FS, error) {
	var manifest Manifest
	fail := func(format string, args ...any) (Manifest, fs.FS, error) {
		return Manifest{}, nil, fmt.Errorf(kit+" snapshot: "+format, args...)
	}
	archivePath, manifestPath := Paths(kit)
	metadata, err := fs.ReadFile(files, manifestPath)
	if err != nil {
		return fail("%w", err)
	}
	data, err := fs.ReadFile(files, archivePath)
	if err != nil {
		return fail("%w", err)
	}
	if err := json.Unmarshal(metadata, &manifest); err != nil {
		return fail("%w", err)
	}
	if manifest.Format != 1 || manifest.Kit != kit || manifest.Version == "" || !commitPattern.MatchString(manifest.Commit) {
		return fail("invalid metadata")
	}
	if digest(data) != manifest.ArchiveSHA256 {
		return fail("archive SHA-256 mismatch")
	}
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return fail("%w", err)
	}
	if len(archive.File) != len(manifest.Files) {
		return fail("file list mismatch")
	}
	for _, member := range archive.File {
		if !fs.ValidPath(member.Name) {
			return fail("unsafe path %q", member.Name)
		}
		content, err := fs.ReadFile(archive, member.Name)
		if err != nil {
			return fail("%w", err)
		}
		if digest(content) != manifest.Files[member.Name] {
			return fail("file SHA-256 mismatch: %s", member.Name)
		}
	}
	return manifest, archive, nil
}

func git(source string, args ...string) ([]byte, error) {
	output, err := exec.Command("git", append([]string{"--no-replace-objects", "-C", source}, args...)...).Output()
	var failed *exec.ExitError
	if errors.As(err, &failed) {
		return nil, fmt.Errorf("git %s: %s", args[0], strings.TrimSpace(string(failed.Stderr)))
	}
	return output, err
}

// Pack reads paths in the kit's directory at ref. The names in the result are
// relative to that directory. It takes committed content, so
// uncommitted changes in the checkout are neither included nor an obstacle. The
// result does not depend on the host.
func Pack(kit, source, ref string, paths []string) (archive, manifest []byte, err error) {
	output, err := git(source, "rev-parse", "--verify", "--end-of-options", ref+"^{commit}")
	if err != nil {
		return nil, nil, err
	}
	pinned := Manifest{Format: 1, Kit: kit, Commit: strings.TrimSpace(string(output)), Files: map[string]string{}}
	if output, err = git(source, "describe", "--tags", "--always", "--match", kit+"-v*", pinned.Commit); err != nil {
		return nil, nil, err
	}
	// A kit has its own tags, such as qt-v0.2.0.
	pinned.Version = strings.TrimPrefix(strings.TrimSpace(string(output)), kit+"-")

	var blob bytes.Buffer
	writer := zip.NewWriter(&blob)
	for _, path := range paths {
		listing, err := git(source, "ls-tree", "-r", "-z", pinned.Commit+":"+Dir(kit), "--", path)
		if err != nil {
			return nil, nil, err
		}
		if len(listing) == 0 {
			return nil, nil, fmt.Errorf("%s does not contain %s/%s", pinned.Commit, Dir(kit), path)
		}
		entries := strings.Split(strings.TrimSuffix(string(listing), "\x00"), "\x00")
		slices.Sort(entries)
		for _, entry := range entries {
			info, name, _ := strings.Cut(entry, "\t")
			fields := strings.Fields(info)
			if len(fields) != 3 || fields[0] != "100644" {
				return nil, nil, fmt.Errorf("not a regular, non-executable file: %q", entry)
			}
			if _, ok := pinned.Files[name]; ok {
				return nil, nil, fmt.Errorf("listed twice: %s", name)
			}
			data, err := git(source, "cat-file", "blob", fields[2])
			if err != nil {
				return nil, nil, err
			}
			pinned.Files[name] = digest(data)
			// Stored without compression, which may differ between Go versions.
			file, err := writer.CreateRaw(&zip.FileHeader{
				Name: name, Method: zip.Store,
				CreatorVersion: 3 << 8, ExternalAttrs: 0o100644 << 16, // UNIX
				ModifiedDate:     1<<5 | 1, // 1980-01-01
				CRC32:            crc32.ChecksumIEEE(data),
				CompressedSize64: uint64(len(data)), UncompressedSize64: uint64(len(data)),
			})
			if err != nil {
				return nil, nil, err
			}
			if _, err := file.Write(data); err != nil {
				return nil, nil, err
			}
		}
	}
	if err := writer.Close(); err != nil {
		return nil, nil, err
	}
	pinned.ArchiveSHA256 = digest(blob.Bytes())
	manifest, err = json.MarshalIndent(pinned, "", "  ")
	return blob.Bytes(), append(manifest, '\n'), err
}
