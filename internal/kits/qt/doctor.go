package qt

import (
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/OscarLawrence/app-kit/internal/host"
)

const (
	qtVersion  = "6.12.1"
	ndkVersion = "30.0.16248370"
)

var (
	javac = regexp.MustCompile(`(?m)^javac \S+`)
)

type report struct{ *host.Report }

// findQt returns the version and tool of the Qt that a build would likely use:
// the one CMAKE_PREFIX_PATH names, then PATH, then the Linux distribution's.
func findQt(env host.Environment) (version, tool string) {
	var candidates []string
	for _, prefix := range filepath.SplitList(env.Getenv("CMAKE_PREFIX_PATH")) {
		candidates = append(candidates, filepath.Join(prefix, "bin", "qtpaths"), filepath.Join(prefix, "bin", "qmake"))
	}
	candidates = append(candidates, "qtpaths6", "qtpaths", "qmake6")
	if env.OS == "linux" {
		candidates = append(candidates, "/usr/lib/qt6/bin/qtpaths", "/usr/lib64/qt6/bin/qtpaths")
	}
	for _, name := range candidates {
		path, err := env.Look(name)
		if err != nil {
			continue
		}
		args := []string{"--qt-version"}
		if strings.HasPrefix(filepath.Base(path), "qmake") {
			args = []string{"-query", "QT_VERSION"}
		}
		if output, err := env.Output(path, args...); err == nil {
			return output, path
		}
	}
	return "", ""
}

func (r *report) qt(env host.Environment) {
	fix := "Install Qt 6.8 or newer. For a Qt outside the system paths, set the CMAKE_PREFIX_PATH environment variable."
	output, path := findQt(env)
	if path == "" {
		r.Line(false, true, "Qt 6.8+", "not found", fix)
		return
	}
	version, ok := host.AtLeast(output, 6, 8)
	r.Line(ok, true, "Qt 6.8+", version+" at "+path, fix)
	r.Tool(env, false, "Qt LinguistTools (translations, packages)", "Install Qt's tools, such as qt6-tools (Arch).",
		filepath.Join(filepath.Dir(path), "lrelease"), "lrelease6", "lrelease", "/usr/lib/qt6/bin/lrelease")
}

func (r *report) desktop(env host.Environment) {
	r.Section("desktop")
	r.Version(env, "CMake 3.25+", "cmake", "Install CMake 3.25 or newer.", 3, 25)
	r.Tool(env, true, "Ninja or Make", "Install Ninja, or GNU Make and use the dev-make preset.", "ninja", "make")
	compilers := []string{"c++", "g++", "clang++"}
	fix := "Install a C++20 compiler."
	switch env.OS {
	case "windows":
		compilers = []string{"cl"}
		fix = "Run from an x64 MSVC developer prompt."
	case "darwin":
		fix = "Install the Xcode command line tools."
	}
	r.Tool(env, true, "C++20 compiler", fix, compilers...)
	r.qt(env)
	switch env.OS {
	case "linux":
		r.Tool(env, false, "desktop-file-validate (package check)", "Install desktop-file-utils.", "desktop-file-validate")
		r.Tool(env, false, "git (Arch source archive)", "Install git.", "git")
	case "windows":
		r.Tool(env, false, "makensis (Windows installer)", "Install NSIS 3.", "makensis")
	}
}

func (r *report) directory(env host.Environment, label, variable, relative, fix string) {
	root := env.Getenv(variable)
	if root == "" {
		r.Line(false, true, label, variable+" is not set", fix)
		return
	}
	path := filepath.Join(root, filepath.FromSlash(relative))
	ok := env.Exists(path)
	detail := path
	if !ok {
		detail = "not found: " + path
	}
	r.Line(ok, true, label, detail, fix)
}

func (r *report) android(env host.Environment) {
	r.Section("android")
	r.Tool(env, true, "Ninja", "Install Ninja; the Android presets use it.", "ninja")
	sdk := "Set ANDROID_SDK_ROOT and install the component with the Android sdkmanager."
	r.directory(env, "Android platform 36", "ANDROID_SDK_ROOT", "platforms/android-36", sdk)
	r.directory(env, "Build tools 37.0.0", "ANDROID_SDK_ROOT", "build-tools/37.0.0", sdk)
	r.directory(env, "NDK r30", "ANDROID_SDK_ROOT", "ndk/"+ndkVersion, sdk)
	r.directory(env, "Platform tools", "ANDROID_SDK_ROOT", "platform-tools", sdk)
	jdk := "Set JAVA_HOME to a JDK 21."
	if home := env.Getenv("JAVA_HOME"); home == "" {
		r.Line(false, true, "JDK 21", "JAVA_HOME is not set", jdk)
	} else {
		output, err := env.Output(filepath.Join(home, "bin", "javac"), "-version")
		// The JVM may print notices first, for example about JAVA_TOOL_OPTIONS.
		found := javac.FindString(output)
		r.Line(err == nil && strings.HasPrefix(found, "javac 21"), true, "JDK 21", found, jdk)
	}
	for _, kit := range []string{"gcc_64", "android_arm64_v8a", "android_x86_64"} {
		if kit == "gcc_64" && env.OS != "linux" {
			r.Line(false, false, "Qt host kit", "the presets assume a Linux host",
				"Set QT_HOST_PATH in CMakeUserPresets.json.")
			continue
		}
		r.directory(env, "Qt "+qtVersion+" "+kit, "NAK_ANDROID_QT", kit+"/lib/cmake/Qt6",
			"Set NAK_ANDROID_QT to the folder holding the Qt "+qtVersion+" kits, with qtsvg and qtdeclarative.")
	}
}

func (r *report) ios(env host.Environment) {
	r.Section("ios")
	if env.OS != "darwin" {
		r.Line(false, true, "macOS with Xcode", "this host is "+env.OS, "Build iOS targets on macOS.")
		return
	}
	r.Tool(env, true, "Xcode", "Install Xcode and select it with xcode-select.", "xcodebuild")
	for _, kit := range []string{"macos", "ios_simulator_arm64"} {
		r.directory(env, "Qt "+qtVersion+" "+kit, "NAK_IOS_QT", kit+"/lib/cmake/Qt6",
			"Set NAK_IOS_QT to the folder holding the Qt "+qtVersion+" kits.")
	}
}

func runDoctor(out *host.Report, env host.Environment, platforms []string) {
	r := &report{out}
	r.desktop(env)
	if slices.Contains(platforms, "android") {
		r.android(env)
	}
	if slices.Contains(platforms, "ios") {
		r.ios(env)
	}
}
