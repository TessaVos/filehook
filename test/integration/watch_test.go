//go:build integration

package integration_test

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestWatchCommand(t *testing.T) {
	t.Parallel()

	executable := "filehook"
	if runtime.GOOS == "windows" {
		executable += ".exe"
	}
	binary := filepath.Join(t.TempDir(), executable)
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	//nolint:gosec // The build output path is inside the test's temporary directory.
	if out, err := exec.CommandContext(ctx, "go", "build", "-o", binary, "../../cmd/filehook").CombinedOutput(); err != nil {
		t.Fatalf("build FileHook: %v\n%s", err, out)
	}

	t.Run("prints create event", func(t *testing.T) {
		cmd, output, _ := startWatch(t, binary, "./example")
		path := filepath.Join("example", "hello.txt")
		if err := os.WriteFile(filepath.Join(cmd.Dir, path), nil, 0o600); err != nil {
			t.Fatal(err)
		}
		want := "CREATE  " + path
		for output.Scan() {
			if output.Text() == want {
				return
			}
		}
		t.Fatalf("watch stopped without %q: %v", want, output.Err())
	})

	for _, tt := range []struct {
		name        string
		directory   string
		from        string
		destination string
		replace     bool
	}{
		{name: "directory deleted", directory: "./example", from: "example"},
		{name: "directory renamed", directory: "./example", from: "example", destination: "renamed"},
		{name: "directory moved", directory: "./example", from: "example", destination: "elsewhere/example"},
		{name: "ancestor moved", directory: "./parent/example", from: "parent", destination: "moved"},
		{name: "path replaced", directory: "./parent/example", from: "parent", destination: "moved", replace: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			directory, source := tt.directory, tt.from
			if runtime.GOOS == "windows" && tt.replace {
				// Windows can rename the watched directory itself, but can deny renaming its ancestor.
				directory, source = "./example", "example"
			}
			cmd, output, stderr := startWatch(t, binary, directory)
			from := filepath.Join(cmd.Dir, source)
			if tt.destination == "" {
				if err := os.Remove(from); err != nil {
					t.Fatal(err)
				}
			} else {
				to := filepath.Join(cmd.Dir, tt.destination)
				if err := os.MkdirAll(filepath.Dir(to), 0o700); err != nil {
					t.Fatal(err)
				}
				if err := os.Rename(from, to); err != nil {
					if runtime.GOOS == "windows" && filepath.Clean(directory) != source && errors.Is(err, os.ErrPermission) {
						t.Skipf("Windows disallows renaming an ancestor of the open watch directory: %v", err)
					}
					t.Fatal(err)
				}
			}
			if tt.replace {
				if err := os.MkdirAll(filepath.Join(cmd.Dir, directory), 0o700); err != nil {
					t.Fatal(err)
				}
			}

			if output.Scan() {
				t.Fatalf("unexpected event for watched directory: %q", output.Text())
			}
			if err := output.Err(); err != nil {
				t.Fatal(err)
			}
			var exitErr *exec.ExitError
			if err := cmd.Wait(); !errors.As(err, &exitErr) || exitErr.ExitCode() <= 0 {
				t.Fatalf("expected a nonzero exit after losing the watch path, got %v; stderr: %s", err, stderr)
			}
			want := fmt.Sprintf("filehook: watched directory %q is no longer available", directory)
			if !bytes.Contains(stderr.Bytes(), []byte(want)) {
				t.Errorf("stderr = %q, want it to contain %q", stderr.String(), want)
			}
		})
	}

	t.Run("exits cleanly on interrupt", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("Go cannot send os.Interrupt to a child process on Windows")
		}
		cmd, output, stderr := startWatch(t, binary, "./example")
		if err := cmd.Process.Signal(os.Interrupt); err != nil {
			t.Fatal(err)
		}
		for output.Scan() {
		}
		if err := output.Err(); err != nil {
			t.Fatal(err)
		}
		if err := cmd.Wait(); err != nil {
			t.Fatalf("watch exit after interrupt: %v; stderr: %s", err, stderr)
		}
		if stderr.Len() != 0 {
			t.Errorf("stderr after interrupt = %q, want no output", stderr.String())
		}
	})
}

func startWatch(t *testing.T, binary, directory string) (*exec.Cmd, *bufio.Scanner, *bytes.Buffer) {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	t.Cleanup(cancel)
	//nolint:gosec // The binary is built by the test and the watched path is a test fixture.
	cmd := exec.CommandContext(ctx, binary, "watch", directory)
	cmd.Dir = t.TempDir()
	if err := os.MkdirAll(filepath.Join(cmd.Dir, directory), 0o700); err != nil {
		t.Fatal(err)
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cancel()
		_ = stdout.Close()
		if cmd.ProcessState == nil {
			_ = cmd.Wait()
		}
	})

	output := bufio.NewScanner(stdout)
	if want := "Watching: " + directory; !output.Scan() || output.Text() != want {
		t.Fatalf("watch readiness = %q, want %q: %v", output.Text(), want, output.Err())
	}
	if !output.Scan() || output.Text() != "" {
		t.Fatalf("line after readiness = %q, want blank line: %v", output.Text(), output.Err())
	}
	return cmd, output, &stderr
}
