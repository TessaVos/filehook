// Package watcher reports filesystem notifications for a single directory.
package watcher

import (
	"fmt"
	"io"
	"path/filepath"

	"github.com/fsnotify/fsnotify"
)

func writeEvent(out io.Writer, directory string, event fsnotify.Event) error {
	return writeSelectedEvent(out, directory, "", 0, event)
}

// writeSelectedEvent prints the selected operations of event with prefix; zero events selects every supported operation.
func writeSelectedEvent(out io.Writer, directory, prefix string, events fsnotify.Op, event fsnotify.Event) error {
	directory = filepath.Clean(directory)
	if filepath.Clean(event.Name) == directory || filepath.Dir(event.Name) != directory {
		return nil
	}
	for _, op := range [...]fsnotify.Op{fsnotify.Create, fsnotify.Write, fsnotify.Rename, fsnotify.Remove} {
		if event.Has(op) && (events == 0 || events.Has(op)) {
			if _, err := fmt.Fprintf(out, "%s%-6s  %s\n", prefix, op, event.Name); err != nil {
				return fmt.Errorf("write filesystem notification: %w", err)
			}
		}
	}
	return nil
}
