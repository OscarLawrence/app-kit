// Command app-kit creates and supports apps from several app kits.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	appkit "github.com/OscarLawrence/app-kit"
	"github.com/OscarLawrence/app-kit/internal/host"
	"github.com/OscarLawrence/app-kit/internal/kits"
	"github.com/OscarLawrence/app-kit/internal/kits/kit"
	"github.com/OscarLawrence/app-kit/internal/project"
	"github.com/OscarLawrence/app-kit/internal/snapshot"
)

// version is set by the release build.
var version = "dev"

const skillName = "make-app"

func usage() string {
	var text strings.Builder
	text.WriteString(`usage: app-kit <command> [options]

commands:
  new <kit> <slug>                 create an app in an existing parent directory
  doctor [kit]                     check the tools needed to build; inside an app, the kit is known
  install-skill --skills-dir PATH  install the agent skill into an existing skills directory
  version                          verify and list the bundled kits
  <kit>                            list the commands that only this kit has

kits:
`)
	for _, k := range kits.All {
		fmt.Fprintf(&text, "  %-6s %s\n", k.Name, k.Summary)
	}
	text.WriteString("\nRun \"app-kit new <kit> --help\" or \"app-kit doctor <kit> --help\" for the options of a kit.\n")
	return text.String()
}

// takeKit removes a leading kit name from the arguments.
func takeKit(args []string) (name string, rest []string) {
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		return "", args
	}
	return args[0], args[1:]
}

func runNew(args []string) error {
	name, args := takeKit(args)
	if name == "" {
		return kit.Usagef("new needs a kit first: app-kit new <kit> <slug>\n\n%s", usage())
	}
	k, err := kits.Find(name)
	if err != nil {
		return err
	}
	flags := flag.NewFlagSet("new "+k.Name, flag.ContinueOnError)
	parent := flags.String("parent", ".", "existing directory to create the project in")
	var app kit.App
	app.Flags(flags)
	prepare := k.New(flags)
	positional, err := kit.Parse(flags, args, "<slug>")
	if err != nil {
		return err
	}
	pinned, files, err := snapshot.Load(appkit.Files, k.Name)
	if err != nil {
		return err
	}
	app.Slug = positional[0]
	if err := project.CheckSlug(app.Slug); err != nil {
		return err
	}
	var input io.Reader
	if kit.Interactive() {
		input = os.Stdin
	}
	prompt := kit.NewPrompt(input, os.Stderr, flags)
	if err := app.Ask(prompt); err != nil {
		return err
	}
	fill, err := prepare(files, app, prompt)
	if err != nil {
		return err
	}
	destination, err := project.Publish(*parent, app.Slug, func(tree string) error {
		if err := fill(tree); err != nil {
			return err
		}
		record := project.Record{Kit: k.Name, Version: pinned.Version, Commit: pinned.Commit}
		if err := record.Track(tree, k.Owned); err != nil {
			return err
		}
		return record.Save(tree)
	})
	if err != nil {
		return err
	}
	fmt.Println(destination)
	if app.Holder == "" {
		fmt.Fprintf(os.Stderr, "License: %s, without a copyright holder. Put the name into LICENSE.\n", app.License)
	}
	return nil
}

func runDoctor(args []string) error {
	name, args := takeKit(args)
	if name == "" {
		// Help must work anywhere.
		for _, arg := range args {
			if arg == "-h" || arg == "-help" || arg == "--help" {
				fmt.Print(usage())
				return nil
			}
		}
		record, err := project.Find(".")
		if err != nil {
			return kit.Usagef("doctor needs a kit outside of an app: %w", err)
		}
		name = record.Kit
	}
	k, err := kits.Find(name)
	if err != nil {
		return err
	}
	flags := flag.NewFlagSet("doctor "+k.Name, flag.ContinueOnError)
	check := k.Doctor(flags)
	if _, err := kit.Parse(flags, args); err != nil {
		return err
	}
	report := &host.Report{Out: os.Stdout}
	if err := check(report, host.Current()); err != nil {
		return err
	}
	if report.Failed {
		return errors.New("required tools or SDKs are missing")
	}
	return nil
}

// runInstallSkill installs the instructions and a copy of this executable,
// which carries the kits.
func runInstallSkill(args []string) error {
	flags := flag.NewFlagSet("install-skill", flag.ContinueOnError)
	directory := flags.String("skills-dir", "", "existing skills directory (required)")
	if _, err := kit.Parse(flags, args); err != nil {
		return err
	}
	if *directory == "" {
		return kit.Usagef("--skills-dir is required")
	}
	// An installed copy of a damaged executable would be useless.
	for _, k := range kits.All {
		if _, _, err := snapshot.Load(appkit.Files, k.Name); err != nil {
			return err
		}
	}
	instructions, err := fs.Sub(appkit.Files, "skills/"+skillName)
	if err != nil {
		return err
	}
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	program, err := os.ReadFile(executable)
	if err != nil {
		return err
	}
	name := "app-kit"
	if strings.EqualFold(filepath.Ext(executable), ".exe") {
		name += ".exe"
	}
	// An upgrade is an explicit removal, so that local edits are never lost.
	if existing := filepath.Join(*directory, skillName); exists(existing) {
		return fmt.Errorf("destination already exists: %s\nto upgrade, remove that directory and install again", existing)
	}
	destination, err := project.Publish(*directory, skillName, func(tree string) error {
		if err := os.CopyFS(tree, instructions); err != nil {
			return err
		}
		return project.Write(filepath.Join(tree, "bin", name), program, 0o777)
	})
	if err != nil {
		return err
	}
	fmt.Println(destination)
	return nil
}

func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

func runVersion(args []string) error {
	if _, err := kit.Parse(flag.NewFlagSet("version", flag.ContinueOnError), args); err != nil {
		return err
	}
	fmt.Println("app-kit", version)
	for _, k := range kits.All {
		pinned, _, err := snapshot.Load(appkit.Files, k.Name)
		if err != nil {
			return err
		}
		fmt.Printf("  %-6s %s (%.12s, %d files verified)\n", k.Name, pinned.Version, pinned.Commit, len(pinned.Files))
	}
	return nil
}

func runKit(name string, args []string) error {
	k, err := kits.Find(name)
	if err != nil {
		return kit.Usagef("unknown command or kit %q\n\n%s", name, usage())
	}
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		fmt.Printf("%s: %s\n", k.Name, k.Summary)
		if len(k.Commands) == 0 {
			fmt.Println("This kit has no commands of its own.")
		}
		for _, command := range k.Commands {
			fmt.Printf("  app-kit %s %-13s %s\n", k.Name, command.Name, command.Summary)
		}
		return nil
	}
	for _, command := range k.Commands {
		if command.Name == args[0] {
			return command.Run(flag.NewFlagSet(k.Name+" "+command.Name, flag.ContinueOnError), args[1:])
		}
	}
	return kit.Usagef("the %s kit has no command %q; run \"app-kit %s\" for a list", k.Name, args[0], k.Name)
}

func run(args []string) error {
	if len(args) == 0 {
		return kit.Usagef("a command is required\n\n%s", usage())
	}
	switch command, args := args[0], args[1:]; command {
	case "help", "-h", "--help":
		fmt.Print(usage())
		return nil
	case "new":
		return runNew(args)
	case "doctor":
		return runDoctor(args)
	case "install-skill":
		return runInstallSkill(args)
	case "version", "--version":
		return runVersion(args)
	default:
		return runKit(command, args)
	}
}

func main() {
	err := run(os.Args[1:])
	if err == nil || errors.Is(err, flag.ErrHelp) {
		return
	}
	fmt.Fprintf(os.Stderr, "app-kit: %v\n", err)
	var bad kit.UsageError
	if errors.As(err, &bad) {
		os.Exit(2)
	}
	os.Exit(1)
}
