// Package main provides the FileHook command entry point.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"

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
	if args[0] != "watch" || len(args) != 2 {
		err = errors.New("usage: filehook watch <directory>")
	} else {
		err = watcher.Watch(ctx, args[1], stdout)
	}
	if err != nil {
		// The exit status still reports failure if stderr is unavailable.
		_, _ = fmt.Fprintf(stderr, "filehook: %v\n", err)
		return 1
	}
	return 0
}
