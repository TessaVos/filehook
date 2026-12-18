// Package watcher reports filesystem notifications for a single directory.
package watcher

import (
	"fmt"
	"io"
	"path/filepath"

	"github.com/fsnotify/fsnotify"
)

func writeEvent(out io.Writer, directory string, event fsnotify.Event) error {
	directory = filepath.Clean(directory)
	if filepath.Clean(event.Name) == directory || filepath.Dir(event.Name) != directory {
		return nil
	}
	for _, op := range [...]fsnotify.Op{fsnotify.Create, fsnotify.Write, fsnotify.Rename, fsnotify.Remove} {
		if event.Has(op) {
			if _, err := fmt.Fprintf(out, "%-6s  %s\n", op, event.Name); err != nil {
				return fmt.Errorf("write filesystem notification: %w", err)
			}
		}
	}
	return nil
}
