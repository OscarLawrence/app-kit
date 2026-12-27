package qt

import (
	"errors"
	"strings"
	"testing"

	"github.com/OscarLawrence/app-kit/internal/host"
)

func machine(os string, present bool) host.Environment {
	return host.Environment{
		OS: os,
		Getenv: func(name string) string {
			if present {
				return "/sdk/" + name
			}
			return ""
		},
		Look: func(name string) (string, error) {
			if present {
				return "/bin/" + name, nil
			}
			return "", errors.New("not found")
		},
		Output: func(name string, _ ...string) (string, error) {
			switch {
			case strings.HasSuffix(name, "cmake"):
				return "cmake version 4.5.1", nil
			case strings.HasSuffix(name, "javac"):
				return "Picked up JAVA_TOOL_OPTIONS: -Dx=y\njavac 21.0.2\n", nil
			}
			return "6.12.1", nil
		},
		Exists: func(string) bool { return present },
	}
}

func TestReport(t *testing.T) {
	for _, test := range []struct {
		name      string
		env       host.Environment
		platforms []string
		passes    bool
		contains  []string
	}{
		{"complete Linux", machine("linux", true), []string{"desktop", "android"}, true, []string{"NDK r30"}},
		{"empty host", machine("linux", false), []string{"desktop", "android"}, false,
			[]string{"ANDROID_SDK_ROOT is not set", "Install CMake", "JAVA_HOME"}},
		{"iOS off macOS", machine("linux", true), []string{"desktop", "ios"}, false, []string{"Build iOS targets on macOS"}},
		{"complete macOS", machine("darwin", true), []string{"desktop", "ios"}, true, []string{"NAK_IOS_QT"}},
	} {
		var out strings.Builder
		report := &host.Report{Out: &out}
		runDoctor(report, test.env, test.platforms)
		if got := !report.Failed; got != test.passes {
			t.Errorf("%s: passed=%v\n%s", test.name, got, out.String())
		}
		for _, part := range test.contains {
			if !strings.Contains(out.String(), part) {
				t.Errorf("%s: missing %q\n%s", test.name, part, out.String())
			}
		}
	}
}

func TestOldVersionsAreRejected(t *testing.T) {
	env := machine("linux", true)
	env.Output = func(string, ...string) (string, error) { return "3.24.0", nil }
	var out strings.Builder
	report := &host.Report{Out: &out}
	runDoctor(report, env, []string{"desktop"})
	if !report.Failed {
		t.Errorf("old tools passed:\n%s", out.String())
	}
}

func TestQtOutsidePath(t *testing.T) {
	env := machine("linux", true)
	env.Look = func(name string) (string, error) {
		if name == "qtpaths6" || name == "qtpaths" || name == "qmake6" {
			return "", errors.New("not on PATH")
		}
		return name, nil
	}
	env.Getenv = func(string) string { return "" }
	if _, tool := findQt(env); tool != "/usr/lib/qt6/bin/qtpaths" {
		t.Errorf("found %q", tool)
	}
}
