package kit

import (
	"bufio"
	_ "embed"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/OscarLawrence/app-kit/internal/project"
)

// App is what every kit needs to know about a new app.
type App struct {
	Slug string
	// License is proprietary or mit.
	License string
	// Holder is empty until someone names the copyright holder.
	Holder string
}

const (
	Proprietary = "proprietary"
	MIT         = "mit"
	// KitLicense is where an app keeps the notice for code copied from its kit.
	KitLicense = "LICENSE-APP-KIT"
)

//go:embed LICENSE.mit.in
var mitText string

//go:embed LICENSE.proprietary.in
var proprietaryText string

// Flags registers the choices that are the same for every kit.
func (a *App) Flags(flags *flag.FlagSet) {
	flags.StringVar(&a.License, "license", Proprietary, "license of the new app: proprietary or mit")
	flags.StringVar(&a.Holder, "copyright-holder", "", "name written into the app's LICENSE")
}

// Ask asks for the choices that no flag supplied.
func (a *App) Ask(prompt *Prompt) error {
	if err := prompt.Ask("license", "License of your app: proprietary or mit", Proprietary, &a.License); err != nil {
		return err
	}
	if err := a.check(); err != nil {
		return err
	}
	return prompt.Ask("copyright-holder", "Copyright holder (your name or company)", "set later", &a.Holder)
}

func (a *App) check() error {
	if a.License != Proprietary && a.License != MIT {
		return fmt.Errorf("license must be mit or proprietary, not %q", a.License)
	}
	if a.Holder != "" && !project.OneLine(a.Holder) {
		return errors.New("copyright holder must be 1–120 characters on one line without surrounding whitespace")
	}
	return nil
}

// LicenseText returns the LICENSE file of the app.
func (a App) LicenseText() (string, error) {
	if err := a.check(); err != nil {
		return "", err
	}
	text, holder := proprietaryText, a.Holder
	if a.License == MIT {
		text = mitText
	}
	if holder == "" {
		holder = "[COPYRIGHT HOLDER]"
	}
	return strings.NewReplacer("@YEAR@", strconv.Itoa(time.Now().Year()), "@HOLDER@", holder).Replace(text), nil
}

// Prompt asks a person questions that flags left open. Without a person, it
// keeps the defaults.
type Prompt struct {
	lines  *bufio.Scanner
	output io.Writer
	set    map[string]bool
}

// NewPrompt asks through input and output, except about flags that were set. A
// nil input means that nobody can answer.
func NewPrompt(input io.Reader, output io.Writer, flags *flag.FlagSet) *Prompt {
	p := &Prompt{output: output, set: map[string]bool{}}
	if input != nil {
		p.lines = bufio.NewScanner(input)
	}
	flags.Visit(func(f *flag.Flag) { p.set[f.Name] = true })
	return p
}

// Ask replaces target with the answer. An empty answer keeps the default.
func (p *Prompt) Ask(flagName, question, fallback string, target *string) error {
	if p.lines == nil || p.set[flagName] {
		return nil
	}
	fmt.Fprintf(p.output, "%s [%s]: ", question, fallback)
	if !p.lines.Scan() {
		if err := p.lines.Err(); err != nil {
			return err
		}
		return errors.New("input ended while asking about licensing")
	}
	if answer := strings.TrimSpace(p.lines.Text()); answer != "" {
		*target = answer
	}
	return nil
}

// Interactive reports whether a person is likely to answer questions.
func Interactive() bool {
	for _, file := range []*os.File{os.Stdin, os.Stderr} {
		info, err := file.Stat()
		if err != nil || info.Mode()&os.ModeCharDevice == 0 {
			return false
		}
	}
	// The null device is a character device too.
	info, err := os.Stdin.Stat()
	null, nullErr := os.Stat(os.DevNull)
	return err == nil && (nullErr != nil || !os.SameFile(info, null))
}
