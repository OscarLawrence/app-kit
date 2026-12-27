package release

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// RelinkOptions selects the build whose application code users may relink.
type RelinkOptions struct {
	Build, Output, Target, Qt string
}

func copyInto(build, output, relative string) error {
	if !filepath.IsLocal(relative) {
		return fmt.Errorf("link input outside the build directory: %s", relative)
	}
	destination := filepath.Join(output, relative)
	if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
		return err
	}
	_, err := copyHashed(filepath.Join(build, relative), destination)
	if errors.Is(err, fs.ErrExist) {
		return nil
	}
	return err
}

// linkCommand returns the last command Ninja runs for the target.
func linkCommand(build, target string) (string, error) {
	output, err := exec.Command("ninja", "-C", build, "-t", "commands", target).Output()
	if err != nil {
		return "", fmt.Errorf("ninja could not list the commands of %s: %w", target, err)
	}
	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	// Deployment and other post-build steps may follow the link.
	for i := len(lines) - 1; i >= 0; i-- {
		if strings.Contains(lines[i], " -o ") && !strings.Contains(lines[i], " -c ") &&
			(strings.Contains(lines[i], ".o ") || strings.Contains(lines[i], ".a ")) {
			return lines[i], nil
		}
	}
	return "", fmt.Errorf("found no link command for %s", target)
}

// relinkScript copies the command's inputs from the build and returns a shell
// script that links them against the Qt given as its argument.
func relinkScript(command, build, qt, output string) (string, error) {
	command = strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(command), ": && "), " && :")
	if strings.ContainsAny(command, "\"'\\`$;|<>\n") || strings.Contains(command, "&&") ||
		strings.Contains(command, " @") {
		return "", errors.New("the link command uses quoting or response files that the kit cannot rewrite")
	}
	words := strings.Fields(command)
	if len(words) < 2 {
		return "", errors.New("the link command is empty")
	}
	words[0] = `"${CXX:-c++}"`
	var product string
	for i := 1; i < len(words); i++ {
		word := words[i]
		if inside, err := filepath.Rel(build, word); err == nil && filepath.IsAbs(word) && filepath.IsLocal(inside) {
			word = inside
		}
		switch {
		case strings.HasPrefix(word, "-Wl,-rpath,"):
			// The relinked program looks for Qt where the package keeps it.
			word = `'-Wl,-rpath,$ORIGIN/../lib'`
		case words[i-1] == "-o":
			product = word
		case !filepath.IsAbs(word) && (strings.HasSuffix(word, ".o") || strings.HasSuffix(word, ".a")):
			if err := copyInto(build, output, word); err != nil {
				return "", err
			}
		case !filepath.IsAbs(word) && !strings.HasPrefix(word, "-") && strings.Contains(word, ".so"):
			return "", fmt.Errorf("the application links a shared library it built itself: %s", word)
		}
		// Point everything that came from the Qt SDK at the user's Qt.
		for _, directory := range []string{"lib", "plugins", "qml", "include"} {
			word = strings.ReplaceAll(word, filepath.Join(qt, directory), `"$QT"/`+directory)
		}
		words[i] = word
	}
	if product == "" || !filepath.IsLocal(product) {
		return "", errors.New("the link command names no output in the build directory")
	}
	return fmt.Sprintf(`#!/bin/sh
# Links the application's object code against your Qt:
#   ./relink.sh /path/to/your/qt
# Needs the compiler and Qt major.minor version that build-info.json names.
set -e
QT=$(cd "${1:?usage: relink.sh <Qt prefix>}" && pwd)
cd "$(dirname "$0")"
mkdir -p "$(dirname %[1]s)"
%[2]s
echo "Linked %[1]s. Replace the executable in your copy of the package with it."
`, product, strings.Join(words, " ")), nil
}

const xcodeReadme = `# Relinking (Xcode build)

This directory holds the application's object files, static libraries and
link file lists. To relink with your own static Qt for iOS:

1. Build Qt for iOS of the version in build-info.json from the offered source.
2. Create an iOS application project in Xcode with the same bundle settings.
3. Add the object files and libraries here, and your Qt's libraries, frameworks
   and static plugins, to "Link Binary With Libraries".
4. Sign with your own Apple account and install on your own device.

The application developer must check these steps on a clean Mac before
offering this kit. It has not been verified by App Kit for Qt.
`

// RelinkKit collects the application's object code and link inputs into a new
// directory, so users can relink it with a modified Qt.
func RelinkKit(o RelinkOptions) error {
	// The kit is a POSIX shell script, and Windows link commands cannot be
	// rewritten into one.
	if runtime.GOOS == "windows" {
		return errors.New("relink-kit needs a build made on Linux or macOS")
	}
	build, err := filepath.Abs(o.Build)
	if err != nil {
		return err
	}
	qt, err := filepath.Abs(o.Qt)
	if err != nil {
		return err
	}
	projects, err := filepath.Glob(filepath.Join(build, "*.xcodeproj"))
	if err != nil {
		return err
	}
	var command string
	if len(projects) == 0 {
		if command, err = linkCommand(build, o.Target); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(filepath.Dir(o.Output), 0o755); err != nil {
		return err
	}
	if err := os.Mkdir(o.Output, 0o755); err != nil {
		return err
	}
	name, text := "relink.sh", ""
	if len(projects) == 0 {
		if text, err = relinkScript(command, build, qt, o.Output); err != nil {
			return err
		}
	} else {
		name, text = "README.md", xcodeReadme
		objects := 0
		err := filepath.WalkDir(build, func(path string, entry fs.DirEntry, err error) error {
			if err != nil || !entry.Type().IsRegular() {
				return err
			}
			switch filepath.Ext(path) {
			case ".o", ".a":
				objects++
			case ".LinkFileList":
			default:
				return nil
			}
			relative, err := filepath.Rel(build, path)
			if err != nil {
				return err
			}
			return copyInto(build, o.Output, relative)
		})
		if err != nil {
			return err
		}
		if objects == 0 {
			return errors.New("the Xcode build directory holds no object files: build it first")
		}
	}
	if err := os.WriteFile(filepath.Join(o.Output, name), []byte(text), 0o755); err != nil {
		return err
	}
	info, err := os.ReadFile(filepath.Join(build, "build-info.json"))
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(o.Output, "build-info.json"), info, 0o644)
}
