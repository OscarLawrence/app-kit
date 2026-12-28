// Command pack-kit pins a kit in kits/ at a commit. Run it from the
// repository root:
//
//	go run ./cmd/pack-kit --kit pwa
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
	ref := flag.String("ref", "HEAD", "commit, branch or tag to read")
	flag.Parse()
	if *name == "" || *ref == "" || flag.NArg() != 0 {
		return errors.New("--kit is required")
	}
	k, err := kits.Find(*name)
	if err != nil {
		return err
	}
	archive, manifest, err := snapshot.Pack(k.Name, ".", *ref, k.Sources)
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
