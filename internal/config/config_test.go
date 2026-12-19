package config

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/fsnotify/fsnotify"
)

func testHome() (string, error) {
	return filepath.Abs(filepath.Join(string(filepath.Separator)+"home", "tessa"))
}

func parseTest(t *testing.T, data string) (Config, error) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "hooks")
	return parse("filehook.yaml", dir, []byte(data), testHome)
}

func TestParseValid(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		data string
		want fsnotify.Op
	}{
		{"minimal watcher", "watchers:\n  - name: downloads\n    path: ~/Downloads\n", AllEvents},
		{"null events use defaults", "watchers:\n  - name: d\n    path: x\n    events: null\n", AllEvents},
		{"selected events", "watchers:\n  - name: downloads\n    path: ~/Downloads\n    events:\n      - create\n      - modify\n", fsnotify.Create | fsnotify.Write},
		{"modify selects write", "watchers:\n  - name: d\n    path: x\n    events: [modify]\n", fsnotify.Write},
		{"repeated event names", "watchers:\n  - name: d\n    path: x\n    events: [remove, remove, rename]\n", fsnotify.Remove | fsnotify.Rename},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			cfg, err := parseTest(t, tt.data)
			if err != nil {
				t.Fatal(err)
			}
			if len(cfg.Watchers) != 1 {
				t.Fatalf("watchers = %d, want 1", len(cfg.Watchers))
			}
			if got := cfg.Watchers[0].Events; got != tt.want {
				t.Errorf("events = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseKeepsNameAndPathAsWritten(t *testing.T) {
	t.Parallel()

	cfg, err := parseTest(t, "watchers:\n  - name: downloads\n    path: ~/Downloads\n")
	if err != nil {
		t.Fatal(err)
	}
	w := cfg.Watchers[0]
	home, _ := testHome()
	if w.Name != "downloads" || w.Path != "~/Downloads" || w.Directory != filepath.Join(home, "Downloads") {
		t.Errorf("watcher = %+v", w)
	}
}

func TestParseRejectsInvalidConfiguration(t *testing.T) {
	t.Parallel()

	valid := "watchers:\n  - name: d\n    path: x\n"
	tests := []struct {
		name string
		data string
		want string
	}{
		{"empty file", "", "filehook.yaml: at least one watcher is required"},
		{"comments only", "# nothing yet\n", "filehook.yaml: at least one watcher is required"},
		{"missing watchers", "{}\n", "filehook.yaml: at least one watcher is required"},
		{"null watchers", "watchers:\n", "at least one watcher is required"},
		{"empty watchers", "watchers: []\n", "filehook.yaml: at least one watcher is required"},
		{"two watchers", valid + "  - name: e\n    path: y\n", "filehook.yaml: only one watcher is currently supported"},
		{"watcher followed by null", valid + "  - null\n", "filehook.yaml: only one watcher is currently supported"},
		{"second document", valid + "---\nwatchers: []\n", "filehook.yaml:4: only one YAML document is supported"},
		{"malformed YAML", valid + "  oops\n", "line 4: could not find expected ':'"},
		{"unknown top-level key", valid + "actions: []\n", "line 4: field actions not found"},
		{"misspelled watcher key", valid + "    evnets: [create]\n", "line 4: field evnets not found"},
		{"duplicate key", valid + "    name: e\n", `line 4: mapping key "name" already defined at line 2`},
		{"root is a list", "- name: d\n", "line 1: cannot unmarshal !!seq"},
		{"watchers is a mapping", "watchers:\n  name: d\n", "line 2: cannot unmarshal !!map"},
		{"watcher is a string", "watchers:\n  - downloads\n", "line 2: cannot unmarshal !!str"},
		{"null watcher", "watchers: [null]\n", "watcher must be a mapping"},
		{"events is a string", valid + "    events: create\n", "line 4: cannot unmarshal !!str"},
		{"name is a list", "watchers:\n  - name: [d]\n    path: x\n", "line 2: cannot unmarshal !!seq into string"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if _, err := parseTest(t, tt.data); err == nil || !strings.HasPrefix(err.Error(), "filehook.yaml:") || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error = %v, want it to contain %q", err, tt.want)
			}
		})
	}
}

func TestParseValidatesWatcherFields(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		data string
		want string
	}{
		{"missing name", "watchers:\n  - path: x\n", `filehook.yaml: watcher name is required`},
		{"missing path", "watchers:\n  - name: d\n", `filehook.yaml: watcher path is required`},
		{"null name", "watchers:\n  - name:\n    path: x\n", `filehook.yaml: watcher name is required`},
		{"blank name", "watchers:\n  - name: '  '\n    path: x\n", `filehook.yaml: watcher name is required`},
		{"empty path", "watchers:\n  - name: d\n    path: \"\"\n", `filehook.yaml: watcher path is required`},
		{"name with line break", "watchers:\n  - name: \"down\\nloads\"\n    path: x\n", `filehook.yaml: watcher name "down\nloads" contains an invalid character`},
		{"empty events", "watchers:\n  - name: d\n    path: x\n    events: []\n", "filehook.yaml: at least one event is required"},
		{"null event entry", "watchers:\n  - name: d\n    path: x\n    events: [create, null]\n", "filehook.yaml: watcher events[1] is required"},
		{"unknown event", "watchers:\n  - name: d\n    path: x\n    events:\n      - create\n      - delete\n", `filehook.yaml: events[1]: unknown event "delete" (valid events: create, modify, rename, remove)`},
		{"capitalized event", "watchers:\n  - name: d\n    path: x\n    events: [Create]\n", `filehook.yaml: events[0]: unknown event "Create" (valid events: create, modify, rename, remove)`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if _, err := parseTest(t, tt.data); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error = %v, want it to contain %q", err, tt.want)
			}
		})
	}
}

func TestResolvePath(t *testing.T) {
	t.Parallel()

	home, _ := testHome()
	dir := filepath.Join(t.TempDir(), "hooks")
	absolute := filepath.Join(t.TempDir(), "inbox")
	tests := []struct {
		path string
		want string
	}{
		{"~", home},
		{"~/Downloads", filepath.Join(home, "Downloads")},
		{"~alice/Downloads", filepath.Join(dir, "~alice", "Downloads")},
		{"$HOME/Downloads", filepath.Join(dir, "$HOME", "Downloads")},
		{"inbox", filepath.Join(dir, "inbox")},
		{"../inbox/./new", filepath.Join(filepath.Dir(dir), "inbox", "new")},
		{absolute, absolute},
	}
	if runtime.GOOS == "windows" {
		tests = append(tests,
			struct{ path, want string }{`C:/Users/X/Downloads`, `C:\Users\X\Downloads`},
			struct{ path, want string }{`C:\Users\X\Downloads`, `C:\Users\X\Downloads`},
			struct{ path, want string }{`~\Downloads`, filepath.Join(home, "Downloads")},
		)
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			t.Parallel()
			got, err := resolvePath(tt.path, dir, testHome)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("resolvePath(%q) = %q, want %q", tt.path, got, tt.want)
			}
		})
	}
}

func TestResolvePathReportsMissingHome(t *testing.T) {
	t.Parallel()

	noHome := func() (string, error) { return "", errors.New("no home") }
	if _, err := resolvePath("~/x", t.TempDir(), noHome); err == nil || !strings.Contains(err.Error(), "expand ~") {
		t.Errorf("error = %v, want home expansion failure", err)
	}
}

func TestLoadResolvesRelativeToConfigurationFile(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	file := filepath.Join(dir, "filehook.yaml")
	if err := os.WriteFile(file, []byte("watchers:\n  - name: inbox\n    path: inbox\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(file)
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(dir, "inbox"); cfg.Watchers[0].Directory != want {
		t.Errorf("directory = %q, want %q", cfg.Watchers[0].Directory, want)
	}
}

func TestLoadNamesUnreadableFile(t *testing.T) {
	t.Parallel()

	file := filepath.Join(t.TempDir(), "missing.yaml")
	if _, err := Load(file); err == nil || !strings.Contains(err.Error(), file) {
		t.Errorf("error = %v, want it to name %q", err, file)
	}
}
