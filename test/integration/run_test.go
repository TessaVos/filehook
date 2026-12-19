//go:build integration

package integration_test

import (
	"bufio"
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestRunCommand(t *testing.T) {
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

	t.Run("prints selected events with the watcher name", func(t *testing.T) {
		_, output, _, directory := startRun(t, binary)
		first := filepath.Join(directory, "first.txt")
		if err := os.WriteFile(first, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		waitForLine(t, output, "[downloads] CREATE  "+first)

		// The remove notification arrives before the second create, so it would be seen first if it were printed.
		if err := os.Remove(first); err != nil {
			t.Fatal(err)
		}
		second := filepath.Join(directory, "second.txt")
		if err := os.WriteFile(second, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		for _, line := range waitForLine(t, output, "[downloads] CREATE  "+second) {
			if strings.Contains(line, "REMOVE") {
				t.Errorf("unselected event was printed: %q", line)
			}
		}
	})

	t.Run("exits cleanly on interrupt", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("Go cannot send os.Interrupt to a child process on Windows")
		}
		cmd, output, stderr, _ := startRun(t, binary)
		if err := cmd.Process.Signal(os.Interrupt); err != nil {
			t.Fatal(err)
		}
		for output.Scan() {
		}
		if err := output.Err(); err != nil {
			t.Fatal(err)
		}
		if err := cmd.Wait(); err != nil {
			t.Fatalf("run exit after interrupt: %v; stderr: %s", err, stderr)
		}
		if stderr.Len() != 0 {
			t.Errorf("stderr after interrupt = %q, want no output", stderr.String())
		}
	})
}

// startRun writes a configuration with a relative watch path and runs it from a different working directory.
func startRun(t *testing.T, binary string) (cmd *exec.Cmd, output *bufio.Scanner, stderr *bytes.Buffer, directory string) {
	t.Helper()

	hooks := t.TempDir()
	directory = filepath.Join(hooks, "inbox")
	if err := os.Mkdir(directory, 0o700); err != nil {
		t.Fatal(err)
	}
	config := filepath.Join(hooks, "filehook.yaml")
	data := "watchers:\n  - name: downloads\n    path: inbox\n    events:\n      - create\n      - modify\n"
	if err := os.WriteFile(config, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	t.Cleanup(cancel)
	//nolint:gosec // The binary is built by the test and the configuration is a test fixture.
	cmd = exec.CommandContext(ctx, binary, "run", config)
	cmd.Dir = t.TempDir()
	stderr = &bytes.Buffer{}
	cmd.Stderr = stderr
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

	output = bufio.NewScanner(stdout)
	if want := "Watching: downloads (inbox)"; !output.Scan() || output.Text() != want {
		t.Fatalf("run readiness = %q, want %q: %v; stderr: %s", output.Text(), want, output.Err(), stderr)
	}
	if !output.Scan() || output.Text() != "" {
		t.Fatalf("line after readiness = %q, want blank line: %v", output.Text(), output.Err())
	}
	return cmd, output, stderr, directory
}

// waitForLine reads output until want appears and returns the lines read before it.
func waitForLine(t *testing.T, output *bufio.Scanner, want string) []string {
	t.Helper()

	var before []string
	for output.Scan() {
		if output.Text() == want {
			return before
		}
		before = append(before, output.Text())
	}
	t.Fatalf("run stopped without %q after %q: %v", want, before, output.Err())
	return nil
}
