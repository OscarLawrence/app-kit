// Command pack-kit pins a kit's repository at a commit. Run it from the
// repository root:
//
//	go run ./cmd/pack-kit --kit pwa --source ../pwa-app-kit --ref main
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/OscarLawrence/app-kit/internal/kits"
	"github.com/OscarLawrence/app-kit/internal/snapshot"
)

func run() error {
	name := flag.String("kit", "", "kit to pin (required)")
	source := flag.String("source", "", "Git checkout of the kit (required)")
	ref := flag.String("ref", "", "commit, branch or tag to read (required)")
	flag.Parse()
	if *name == "" || *source == "" || *ref == "" || flag.NArg() != 0 {
		return errors.New("--kit, --source and --ref are required")
	}
	k, err := kits.Find(*name)
	if err != nil {
		return err
	}
	archive, manifest, err := snapshot.Pack(k.Name, *source, *ref, k.Sources)
	if err != nil {
		return err
	}
	// Files that do not match each other fail verification, so an interrupted
	// run is noticed.
	archivePath, manifestPath := snapshot.Paths(k.Name)
	if err := os.WriteFile(archivePath, archive, 0o666); err != nil {
		return err
	}
	if err := os.WriteFile(manifestPath, manifest, 0o666); err != nil {
		return err
	}
	fmt.Printf("Wrote %s and %s\n", archivePath, manifestPath)
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "pack-kit: %v\n", err)
		os.Exit(1)
	}
}
