package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/OscarLawrence/app-kit-for-qt/internal/release"
	"github.com/OscarLawrence/app-kit-for-qt/internal/scaffold"
)

// interactive reports whether a person is likely to answer questions.
func interactive() bool {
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

// askLicensing asks for the licensing choices that no flag supplied. An empty
// answer keeps the default.
func askLicensing(input io.Reader, output io.Writer, o *scaffold.Options, set map[string]bool) error {
	lines := bufio.NewScanner(input)
	ask := func(flagName, question, fallback string, target *string) error {
		if set[flagName] {
			return nil
		}
		fmt.Fprintf(output, "%s [%s]: ", question, fallback)
		if !lines.Scan() {
			if err := lines.Err(); err != nil {
				return err
			}
			return errors.New("input ended while asking about licensing")
		}
		if answer := strings.TrimSpace(lines.Text()); answer != "" {
			*target = answer
		}
		return nil
	}
	fmt.Fprintln(output, "Licensing choices (docs: LICENSING.md). This is not legal advice.")
	if err := ask("copyright-holder", "Copyright holder (your name or company)", "set later",
		&o.CopyrightHolder); err != nil {
		return err
	}
	if err := ask("license", "License of your app: proprietary or mit", "proprietary", &o.License); err != nil {
		return err
	}
	return ask("qt-license", "Qt license you use: lgpl (free, with duties) or commercial (bought)", "lgpl",
		&o.QtLicense)
}

func runLicense(flags *flag.FlagSet, args []string) error {
	stage := flags.String("stage", "", "installed package to inspect")
	positional, err := parse(flags, args, "[project]")
	if err != nil {
		return err
	}
	project := "."
	if len(positional) == 1 {
		project = positional[0]
	}
	script := filepath.Join(project, "packaging", "licenses.cmake")
	if _, err := os.Stat(script); err != nil {
		return fmt.Errorf("not a generated project (no packaging/licenses.cmake): %s", project)
	}
	arguments := []string{"-P", script, "--", "explain"}
	if *stage != "" {
		arguments = append(arguments, *stage)
	}
	command := exec.Command("cmake", arguments...)
	command.Stdout, command.Stderr = os.Stdout, os.Stderr
	return command.Run()
}

func runQtNotices(flags *flag.FlagSet, args []string) error {
	var o release.NoticeOptions
	flags.StringVar(&o.Stage, "stage", "", "installed package, APK or AAB contents (required)")
	flags.StringVar(&o.Qt, "qt", "", "SDK directory of the Qt in the package, with its sbom/; several separated by commas (required)")
	flags.StringVar(&o.Sources, "qt-source", "", "directory with the unpacked Qt sources (required)")
	flags.StringVar(&o.Modules, "static-modules", "", "for a static Qt: comma-separated modules linked")
	positional, err := parse(flags, args, "[project]")
	if err != nil {
		return err
	}
	o.Project = "."
	if len(positional) == 1 {
		o.Project = positional[0]
	}
	if o.Stage == "" || o.Qt == "" || o.Sources == "" {
		return usageError{errors.New("--stage, --qt and --qt-source are required")}
	}
	summary, err := release.Notices(o)
	if err != nil {
		return err
	}
	fmt.Println(summary)
	return nil
}

func runSourceOffer(flags *flag.FlagSet, args []string) error {
	var o release.OfferOptions
	flags.StringVar(&o.Sources, "sources", "", "directory with the Qt source archives you ship (required)")
	flags.StringVar(&o.Output, "output", "", "new directory for the page and archives (required)")
	flags.StringVar(&o.App, "app", "", "application name (required)")
	flags.StringVar(&o.Version, "app-version", "", "application version (required)")
	flags.StringVar(&o.Contact, "contact", "", "where to ask for the source (required)")
	if _, err := parse(flags, args); err != nil {
		return err
	}
	if o.Sources == "" || o.Output == "" || o.App == "" || o.Version == "" || o.Contact == "" {
		return usageError{errors.New("--sources, --output, --app, --app-version and --contact are required")}
	}
	if err := release.SourceOffer(o); err != nil {
		return err
	}
	fmt.Println(o.Output)
	return nil
}

func runRelinkKit(flags *flag.FlagSet, args []string) error {
	var o release.RelinkOptions
	flags.StringVar(&o.Build, "build", "", "build directory of the release (required)")
	flags.StringVar(&o.Output, "output", "", "new directory for the kit (required)")
	flags.StringVar(&o.Target, "target", "starter_app", "CMake target of the application")
	flags.StringVar(&o.Qt, "qt", "", "Qt SDK the build used (required)")
	if _, err := parse(flags, args); err != nil {
		return err
	}
	if o.Build == "" || o.Output == "" || o.Qt == "" {
		return usageError{errors.New("--build, --output and --qt are required")}
	}
	if err := release.RelinkKit(o); err != nil {
		return err
	}
	fmt.Println(o.Output)
	return nil
}
