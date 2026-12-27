// Package host lets kits report which build requirements a machine is missing.
// It only looks: it installs nothing and reads no credentials.
package host

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strconv"
)

// Environment is the part of the host that the checks look at.
type Environment struct {
	OS, Arch string
	Getenv   func(string) string
	Look     func(string) (string, error)
	Output   func(name string, args ...string) (string, error)
	Exists   func(string) bool
}

// Current returns the environment of the running machine.
func Current() Environment {
	return Environment{
		OS:     runtime.GOOS,
		Arch:   runtime.GOARCH,
		Getenv: os.Getenv,
		Look:   exec.LookPath,
		Output: func(name string, args ...string) (string, error) {
			output, err := exec.Command(name, args...).CombinedOutput()
			return string(output), err
		},
		Exists: func(path string) bool { _, err := os.Stat(path); return err == nil },
	}
}

var number = regexp.MustCompile(`(\d+)\.(\d+)(?:\.(\d+))?`)

// AtLeast finds a version in text and compares it with the wanted parts.
func AtLeast(text string, wanted ...int) (string, bool) {
	found := number.FindStringSubmatch(text)
	if found == nil {
		return "unknown version", false
	}
	for i, part := range wanted {
		value, _ := strconv.Atoi(found[i+1])
		if value != part {
			return found[0], value > part
		}
	}
	return found[0], true
}

// Report prints checks and remembers whether a required one failed.
type Report struct {
	Out    io.Writer
	Failed bool
}

// Section starts a group of checks.
func (r *Report) Section(name string) { fmt.Fprintln(r.Out, name) }

// Line reports one check. The fix is shown only if it did not pass.
func (r *Report) Line(ok, required bool, name, detail, fix string) {
	state := "ok     "
	switch {
	case !ok && required:
		state, r.Failed = "missing", true
	case !ok:
		state = "note   "
	}
	fmt.Fprintf(r.Out, "  %s  %s", state, name)
	if detail != "" {
		fmt.Fprintf(r.Out, ": %s", detail)
	}
	if !ok && fix != "" {
		fmt.Fprintf(r.Out, "\n           %s", fix)
	}
	fmt.Fprintln(r.Out)
}

// Tool reports the first of the named programs on PATH.
func (r *Report) Tool(env Environment, required bool, label, fix string, names ...string) {
	for _, name := range names {
		if path, err := env.Look(name); err == nil {
			r.Line(true, required, label, path, "")
			return
		}
	}
	r.Line(false, required, label, "not on PATH", fix)
}

// Version reports whether a program on PATH is new enough.
func (r *Report) Version(env Environment, label, program, fix string, wanted ...int) {
	path, err := env.Look(program)
	if err != nil {
		r.Line(false, true, label, "not on PATH", fix)
		return
	}
	output, err := env.Output(path, "--version")
	found, ok := AtLeast(output, wanted...)
	r.Line(err == nil && ok, true, label, found, fix)
}
