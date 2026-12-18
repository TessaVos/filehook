package watcher

import (
	"fmt"
	"os"
	"path/filepath"
)

type watchTarget struct {
	argument string
	path     string
	original os.FileInfo
}

func newWatchTarget(directory string) (watchTarget, error) {
	if directory == "" {
		return watchTarget{}, fmt.Errorf("inspect directory %q: %w", directory, os.ErrNotExist)
	}
	path, err := filepath.Abs(directory)
	if err != nil {
		return watchTarget{}, fmt.Errorf("resolve watch path %q: %w", directory, err)
	}
	info, err := statWatchPath(path)
	if err != nil {
		return watchTarget{}, fmt.Errorf("inspect directory %q: %w", directory, err)
	}
	if !info.IsDir() {
		return watchTarget{}, fmt.Errorf("%q is not a directory", directory)
	}
	return watchTarget{argument: directory, path: path, original: info}, nil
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
	return fmt.Errorf("watched directory %q is no longer available", target.argument)
}
