// Package main provides the FileHook command entry point.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"

	"github.com/TessaVos/filehook/internal/config"
	"github.com/TessaVos/filehook/internal/watcher"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	code := run(ctx, os.Args[1:], os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		return 0
	}
	var err error
	switch {
	case args[0] == "watch" && len(args) == 2:
		err = watcher.Watch(ctx, args[1], stdout)
	case args[0] == "watch":
		err = errors.New("usage: filehook watch <directory>")
	case args[0] == "run" && len(args) == 2:
		err = runConfig(ctx, args[1], stdout)
	case args[0] == "run":
		err = errors.New("usage: filehook run <config-file>")
	default:
		err = errors.New("usage: filehook watch <directory> | filehook run <config-file>")
	}
	if err != nil {
		// The exit status still reports failure if stderr is unavailable.
		_, _ = fmt.Fprintf(stderr, "filehook: %v\n", err)
		return 1
	}
	return 0
}

func runConfig(ctx context.Context, path string, stdout io.Writer) error {
	cfg, err := config.Load(path)
	if err != nil {
		return err
	}
	// Configuration validation currently guarantees exactly one watcher.
	w := cfg.Watchers[0]
	named := watcher.Named{Name: w.Name, Directory: w.Directory, Label: w.Path, Events: w.Events}
	if err := watcher.WatchNamed(ctx, named, stdout); err != nil {
		return fmt.Errorf("watcher %q: %w", w.Name, err)
	}
	return nil
}
