package watcher

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/fsnotify/fsnotify"
)

func TestWriteEvent(t *testing.T) {
	t.Parallel()

	path := filepath.Join("example", "hello.txt")
	tests := []struct {
		name string
		path string
		op   fsnotify.Op
		want string
	}{
		{"create", path, fsnotify.Create, "CREATE  " + path + "\n"},
		{"write", path, fsnotify.Write, "WRITE   " + path + "\n"},
		{"rename", path, fsnotify.Rename, "RENAME  " + path + "\n"},
		{"remove", path, fsnotify.Remove, "REMOVE  " + path + "\n"},
		{"combined", path, fsnotify.Create | fsnotify.Write | fsnotify.Chmod, "CREATE  " + path + "\nWRITE   " + path + "\n"},
		{"attributes", path, fsnotify.Chmod, ""},
		{"nested", filepath.Join("example", "subdir", "hello.txt"), fsnotify.Create, ""},
		{"directory itself", "example", fsnotify.Remove, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out strings.Builder
			if err := writeEvent(&out, "."+string(filepath.Separator)+"example", fsnotify.Event{Name: tt.path, Op: tt.op}); err != nil {
				t.Fatal(err)
			}
			if got := out.String(); got != tt.want {
				t.Errorf("output = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestWriteEventIgnoresCurrentDirectory(t *testing.T) {
	t.Parallel()

	var out strings.Builder
	if err := writeEvent(&out, ".", fsnotify.Event{Name: ".", Op: fsnotify.Rename}); err != nil {
		t.Fatal(err)
	}
	if out.Len() != 0 {
		t.Errorf("output for watch root = %q, want no output", out.String())
	}
}

func TestWriteSelectedEvent(t *testing.T) {
	t.Parallel()

	directory := "example"
	path := filepath.Join(directory, "hello.txt")
	all := fsnotify.Create | fsnotify.Write | fsnotify.Rename | fsnotify.Remove
	tests := []struct {
		name   string
		events fsnotify.Op
		op     fsnotify.Op
		want   string
	}{
		{"selected create", fsnotify.Create | fsnotify.Write, fsnotify.Create, "[downloads] CREATE  " + path + "\n"},
		{"write only from combined", fsnotify.Write, fsnotify.Create | fsnotify.Write, "[downloads] WRITE   " + path + "\n"},
		{"unselected remove", fsnotify.Create | fsnotify.Write, fsnotify.Remove, ""},
		{"all events", all, fsnotify.Rename | fsnotify.Remove, "[downloads] RENAME  " + path + "\n[downloads] REMOVE  " + path + "\n"},
		{"zero selects all", 0, fsnotify.Remove, "[downloads] REMOVE  " + path + "\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out strings.Builder
			if err := writeSelectedEvent(&out, directory, "[downloads] ", tt.events, fsnotify.Event{Name: path, Op: tt.op}); err != nil {
				t.Fatal(err)
			}
			if got := out.String(); got != tt.want {
				t.Errorf("output = %q, want %q", got, tt.want)
			}
		})
	}
}
