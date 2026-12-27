// Package kit defines what the CLI needs to know about an app kit.
package kit

import (
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"

	"github.com/OscarLawrence/app-kit/internal/host"
)

// Fill writes a new project into an empty directory.
type Fill func(tree string) error

// Kit is one technology behind the shared commands. docs/CONTRACT.md describes
// the behavior that each function must have.
type Kit struct {
	Name, Summary string
	// Sources are the paths taken from the kit's repository into its snapshot.
	Sources []string
	// Owned are the paths in a new app that belong to the kit. An app should not
	// need to change them, so a change there says something about the kit.
	Owned []string
	// New registers the kit's own flags. After parsing, the returned function
	// checks all input and prepares the project without writing anything. It may
	// use the prompt for choices that only this kit has.
	New func(flags *flag.FlagSet) func(files fs.FS, app App, prompt *Prompt) (Fill, error)
	// Doctor registers the kit's own flags and returns the checks to run.
	Doctor func(flags *flag.FlagSet) func(report *host.Report, env host.Environment) error
	// Commands exist only for this kit: app-kit <kit> <command>.
	Commands []Command
}

// Command is an operation that only one technology needs.
type Command struct {
	Name, Summary string
	Run           func(flags *flag.FlagSet, args []string) error
}

// UsageError is a mistake in how the CLI was called.
type UsageError struct{ error }

// Usagef returns a UsageError.
func Usagef(format string, args ...any) error { return UsageError{fmt.Errorf(format, args...)} }

// Parse accepts flags before and after positional arguments. A wanted argument
// in brackets may be left out.
func Parse(flags *flag.FlagSet, args []string, wanted ...string) ([]string, error) {
	var positional []string
	flags.SetOutput(io.Discard)
	for {
		if err := flags.Parse(args); err != nil {
			if err == flag.ErrHelp {
				fmt.Println(strings.TrimSpace(fmt.Sprintf("usage: app-kit %s %s", flags.Name(), strings.Join(wanted, " "))))
				flags.SetOutput(os.Stdout)
				flags.PrintDefaults()
				return nil, flag.ErrHelp
			}
			return nil, UsageError{err}
		}
		if flags.NArg() == 0 {
			break
		}
		positional = append(positional, flags.Arg(0))
		args = flags.Args()[1:]
	}
	required := 0
	for _, name := range wanted {
		if !strings.HasPrefix(name, "[") {
			required++
		}
	}
	if len(positional) < required || len(positional) > len(wanted) {
		return nil, Usagef("%s takes %d argument(s), got %d", flags.Name(), len(wanted), len(positional))
	}
	// An explicitly empty value is a mistake, not a request for the default.
	var empty error
	flags.Visit(func(f *flag.Flag) {
		if f.Value.String() == "" {
			empty = Usagef("--%s must not be empty", f.Name)
		}
	})
	return positional, empty
}
