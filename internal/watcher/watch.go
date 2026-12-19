package watcher

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"time"

	"github.com/fsnotify/fsnotify"
)

// Watch reports notifications for the direct children of directory until ctx is canceled or the watch fails.
func Watch(ctx context.Context, directory string, out io.Writer) error {
	target, err := newWatchTarget(directory)
	if err != nil {
		return err
	}

	w, err := fsnotify.NewWatcher()
	if err != nil {
		return fmt.Errorf("create filesystem watcher: %w", err)
	}
	return watch(ctx, target, out, w)
}

// Named describes a watch defined in a configuration file.
type Named struct {
	// Name identifies the watch in the readiness line and prefixes every event line.
	Name string
	// Directory is the directory to register.
	Directory string
	// Label identifies the directory in the readiness line and in failure messages.
	Label string
	// Events selects the operations to print; zero selects all of them.
	Events fsnotify.Op
}

// WatchNamed reports the selected notifications for the direct children of named.Directory until ctx is canceled or the watch fails.
func WatchNamed(ctx context.Context, named Named, out io.Writer) error {
	target, err := newLabeledWatchTarget(named.Directory, named.Label)
	if err != nil {
		return err
	}
	target.name, target.events = named.Name, named.Events

	w, err := fsnotify.NewWatcher()
	if err != nil {
		return fmt.Errorf("create filesystem watcher: %w", err)
	}
	return watch(ctx, target, out, w)
}

func watch(ctx context.Context, target watchTarget, out io.Writer, w *fsnotify.Watcher) (err error) {
	defer func() {
		if closeErr := w.Close(); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("close filesystem watcher: %w", closeErr))
		}
	}()

	if err := w.Add(target.argument); err != nil {
		return fmt.Errorf("watch %q: %w", target.display(), err)
	}
	if err := target.check(); err != nil {
		return err
	}
	readiness := target.display()
	if target.name != "" {
		readiness = fmt.Sprintf("%s (%s)", target.name, readiness)
	}
	if _, err := fmt.Fprintf(out, "Watching: %s\n\n", readiness); err != nil {
		return fmt.Errorf("write watcher readiness: %w", err)
	}
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	return readEvents(ctx, target, out, w.Events, w.Errors, ticker.C)
}

func readEvents(ctx context.Context, target watchTarget, out io.Writer, events <-chan fsnotify.Event, errs <-chan error, checks <-chan time.Time) error {
	directory := filepath.Clean(target.argument)
	var prefix string
	if target.name != "" {
		prefix = "[" + target.name + "] "
	}
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-checks:
			if err := target.check(); err != nil {
				return err
			}
		case event, ok := <-events:
			if !ok {
				if ctx.Err() != nil {
					return nil
				}
				return errors.New("filesystem watcher event channel closed")
			}
			if event.Has(fsnotify.Remove|fsnotify.Rename) && filepath.Clean(event.Name) == directory {
				return target.unavailable()
			}
			if err := writeSelectedEvent(out, directory, prefix, target.events, event); err != nil {
				return err
			}
		case err, ok := <-errs:
			if !ok {
				if ctx.Err() != nil {
					return nil
				}
				return errors.New("filesystem watcher error channel closed")
			}
			return fmt.Errorf("filesystem watcher: %w", err)
		}
	}
}
