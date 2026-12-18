package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWatchCommandRejectsInvalidInput(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	file := filepath.Join(dir, "file.txt")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"missing argument", []string{"watch"}, "usage: filehook watch <directory>"},
		{"extra argument", []string{"watch", dir, dir}, "usage: filehook watch <directory>"},
		{"unknown command", []string{"other", dir}, "usage: filehook watch <directory>"},
		{"missing directory", []string{"watch", filepath.Join(dir, "missing")}, "inspect directory"},
		{"regular file", []string{"watch", file}, "is not a directory"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr strings.Builder
			if code := run(t.Context(), tt.args, &stdout, &stderr); code == 0 {
				t.Error("command succeeded with invalid input")
			}
			if !strings.Contains(stderr.String(), tt.want) {
				t.Errorf("stderr = %q, want it to contain %q", stderr.String(), tt.want)
			}
			if stdout.Len() != 0 {
				t.Errorf("stdout = %q, want no output", stdout.String())
			}
		})
	}
}
