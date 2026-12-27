package project

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// StagingPrefix starts the name of the temporary directory next to a new project.
const StagingPrefix = ".app-kit-"

// Publish lets fill write a directory in private staging on the destination's
// filesystem, then moves it to parent/name without replacing anything.
func Publish(parent, name string, fill func(tree string) error) (string, error) {
	parent, err := filepath.Abs(parent)
	if err != nil {
		return "", err
	}
	if parent, err = filepath.EvalSymlinks(parent); err != nil {
		return "", err
	}
	destination := filepath.Join(parent, name)
	if _, err := os.Lstat(destination); err == nil {
		return "", fmt.Errorf("destination already exists: %s", destination)
	} else if !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	scratch, err := os.MkdirTemp(parent, StagingPrefix)
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(scratch)
	tree := filepath.Join(scratch, name)
	if err := os.Mkdir(tree, 0o777); err != nil {
		return "", err
	}
	if err := fill(tree); err != nil {
		return "", err
	}
	if err := renameExclusive(tree, destination); err != nil {
		return "", fmt.Errorf("cannot publish %s: %w", destination, err)
	}
	return destination, nil
}

// Write creates a file and its parent directories.
func Write(path string, data []byte, mode fs.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o777); err != nil {
		return err
	}
	return os.WriteFile(path, data, mode)
}
