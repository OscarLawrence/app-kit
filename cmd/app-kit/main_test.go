package main

import (
	"errors"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/OscarLawrence/app-kit/internal/kits"
	"github.com/OscarLawrence/app-kit/internal/project"
)

// The built executable, and the copy that comes with the skill, work on their
// own and treat every kit alike.
func TestCommandsWorkForEveryKit(t *testing.T) {
	work := t.TempDir()
	name := "app-kit"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	binary := filepath.Join(work, name)
	if output, err := exec.Command("go", "build", "-trimpath", "-buildvcs=false", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, output)
	}
	run := func(executable, directory string, wanted int, args ...string) string {
		t.Helper()
		command := exec.Command(executable, args...)
		command.Dir = directory
		output, err := command.CombinedOutput()
		code := 0
		var failed *exec.ExitError
		if errors.As(err, &failed) {
			code = failed.ExitCode()
		} else if err != nil {
			t.Fatal(err)
		}
		if code != wanted {
			t.Errorf("%q: exit %d, wanted %d\n%s", args, code, wanted, output)
		}
		return string(output)
	}
	run(binary, work, 1, "install-skill", "--skills-dir", filepath.Join(work, "missing"))
	run(binary, work, 0, "install-skill", "--skills-dir", work)
	run(binary, work, 1, "install-skill", "--skills-dir", work)
	installed := filepath.Join(work, "make-app", "bin", name)
	for _, file := range []string{"SKILL.md", "qt.md"} {
		if _, err := os.Stat(filepath.Join(work, "make-app", file)); err != nil {
			t.Error(err)
		}
	}

	for _, k := range kits.All {
		slug := "sample-" + k.Name
		run(installed, work, 0, "new", k.Name, slug)
		app := filepath.Join(work, slug)
		record, err := project.Find(app)
		if err != nil || record.Kit != k.Name || record.Version == "" || record.Commit == "" {
			t.Errorf("%s: %+v, %v", k.Name, record, err)
		}
		// A path that the kit no longer has would silently stop being tracked.
		for _, path := range k.Owned {
			tracked := slices.ContainsFunc(slices.Collect(maps.Keys(record.Files)), func(name string) bool {
				return name == path || strings.HasPrefix(name, path+"/")
			})
			if !tracked && path != "platforms" { // Only with mobile targets.
				t.Errorf("%s: nothing recorded for %s", k.Name, path)
			}
		}
		if _, err := os.Stat(filepath.Join(app, "README.md")); err != nil {
			t.Error(err)
		}
		// Nothing is overwritten, and bad input leaves nothing behind.
		run(binary, work, 1, "new", k.Name, slug)
		run(binary, work, 1, "new", k.Name, "Bad_Name")
		run(binary, work, 1, "new", k.Name, "other", "--parent", filepath.Join(work, "missing"))
		run(binary, work, 2, "new", k.Name)
		run(binary, work, 2, "new", k.Name, "other", "--unknown")
		if help := run(binary, work, 0, "new", k.Name, "--help"); !strings.Contains(help, "--parent") && !strings.Contains(help, "-parent") {
			t.Errorf("%s: help lacks --parent:\n%s", k.Name, help)
		}
		run(binary, work, 0, "doctor", k.Name, "--help")
		run(binary, work, 0, k.Name)
		run(binary, work, 2, k.Name, "unknown")
		// Inside an app, doctor knows the kit. The result depends on the host.
		output, _ := exec.Command(binary, "doctor").CombinedOutput()
		if !strings.Contains(string(output), "needs a kit") {
			t.Errorf("doctor outside of an app: %s", output)
		}
		inside := exec.Command(binary, "doctor")
		inside.Dir = app
		if output, _ := inside.CombinedOutput(); !strings.Contains(string(output), "  ok  ") && !strings.Contains(string(output), "missing") {
			t.Errorf("%s: doctor in the app: %s", k.Name, output)
		}
		if left, _ := filepath.Glob(filepath.Join(work, project.StagingPrefix+"*")); len(left) != 0 {
			t.Errorf("staging left behind: %v", left)
		}
	}
	for _, args := range [][]string{nil, {"unknown"}, {"new"}, {"new", "unknown", "x"}, {"version", "extra"}, {"install-skill"}} {
		run(binary, work, 2, args...)
	}
	for _, args := range [][]string{{"help"}, {"--help"}, {"version"}, {"--version"}, {"doctor", "--help"}} {
		run(binary, work, 0, args...)
	}
}
