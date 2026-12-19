package watcher

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/fsnotify/fsnotify"
)

type watchTarget struct {
	// argument is the registered directory, which also prefixes reported event paths.
	argument string
	// label names the directory in messages; it defaults to argument.
	label string
	// name prefixes readiness and event lines when set.
	name string
	// events selects the printed operations; zero selects all of them.
	events   fsnotify.Op
	path     string
	original os.FileInfo
}

func newWatchTarget(directory string) (watchTarget, error) {
	return newLabeledWatchTarget(directory, directory)
}

func newLabeledWatchTarget(directory, label string) (watchTarget, error) {
	if directory == "" {
		return watchTarget{}, fmt.Errorf("inspect directory %q: %w", label, os.ErrNotExist)
	}
	path, err := filepath.Abs(directory)
	if err != nil {
		return watchTarget{}, fmt.Errorf("resolve watch path %q: %w", label, err)
	}
	info, err := statWatchPath(path)
	if err != nil {
		return watchTarget{}, fmt.Errorf("inspect directory %q: %w", label, err)
	}
	if !info.IsDir() {
		return watchTarget{}, fmt.Errorf("%q is not a directory", label)
	}
	return watchTarget{argument: directory, label: label, path: path, original: info}, nil
}

func (target watchTarget) display() string {
	if target.label != "" {
		return target.label
	}
	return target.argument
}

func (target watchTarget) check() error {
	current, err := statWatchPath(target.path)
	if err != nil {
		return fmt.Errorf("%w: %w", target.unavailable(), err)
	}
	if !current.IsDir() || !os.SameFile(target.original, current) {
		return target.unavailable()
	}
	return nil
}

func (target watchTarget) unavailable() error {
	return fmt.Errorf("watched directory %q is no longer available", target.display())
}
