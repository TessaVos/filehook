package watcher

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/fsnotify/fsnotify"
)

type readinessWriter chan string

func (w readinessWriter) Write(p []byte) (int, error) {
	w <- string(p)
	return len(p), nil
}

func TestWatchCancelsAndCloses(t *testing.T) {
	t.Parallel()

	directory := t.TempDir()
	target, err := newWatchTarget(directory)
	if err != nil {
		t.Fatal(err)
	}
	w, err := fsnotify.NewWatcher()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	timeout, stop := context.WithTimeout(t.Context(), 5*time.Second)
	defer stop()
	ready := make(readinessWriter, 1)
	done := make(chan error, 1)
	go func() { done <- watch(ctx, target, ready, w) }()

	select {
	case got := <-ready:
		if want := "Watching: " + directory + "\n\n"; got != want {
			t.Fatalf("readiness = %q, want %q", got, want)
		}
	case err := <-done:
		t.Fatalf("watch exited before readiness: %v", err)
	case <-timeout.Done():
		t.Fatal("watch did not become ready")
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-timeout.Done():
		t.Fatal("idle watch did not stop after cancellation")
	}
	assertWatcherClosed(t, w, directory)
}

func TestWatchClosesAfterRegistrationFailure(t *testing.T) {
	t.Parallel()

	target, err := newWatchTarget(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(target.path); err != nil {
		t.Fatal(err)
	}
	w, err := fsnotify.NewWatcher()
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	if err := watch(t.Context(), target, &out, w); err == nil {
		t.Fatal("watch did not report registration failure")
	}
	if out.Len() != 0 {
		t.Errorf("stdout on registration failure = %q, want no output", out.String())
	}
	assertWatcherClosed(t, w, t.TempDir())
}

func assertWatcherClosed(t *testing.T, w *fsnotify.Watcher, directory string) {
	t.Helper()
	if err := w.Add(directory); !errors.Is(err, fsnotify.ErrClosed) {
		t.Errorf("register after watch exit = %v, want %v", err, fsnotify.ErrClosed)
	}
}

func TestReadEventsReportsOverflow(t *testing.T) {
	t.Parallel()

	errs := make(chan error, 1)
	errs <- fsnotify.ErrEventOverflow
	if err := readEvents(t.Context(), watchTarget{argument: "."}, io.Discard, nil, errs, nil); !errors.Is(err, fsnotify.ErrEventOverflow) {
		t.Errorf("readEvents error = %v, want %v", err, fsnotify.ErrEventOverflow)
	}
}

func TestReadEventsStopsOnlyOnWatchedDirectoryLoss(t *testing.T) {
	t.Parallel()

	child := filepath.Join("example", "child.txt")
	for _, op := range []fsnotify.Op{fsnotify.Remove, fsnotify.Rename} {
		t.Run(op.String(), func(t *testing.T) {
			events := make(chan fsnotify.Event, 2)
			events <- fsnotify.Event{Name: child, Op: op}
			events <- fsnotify.Event{Name: "example", Op: op | fsnotify.Chmod}
			close(events)

			var out strings.Builder
			err := readEvents(t.Context(), watchTarget{argument: "./example"}, &out, events, nil, nil)
			if want := `watched directory "./example" is no longer available`; err == nil || err.Error() != want {
				t.Errorf("readEvents error = %v, want %q", err, want)
			}
			if want := op.String() + "  " + child + "\n"; out.String() != want {
				t.Errorf("stdout = %q, want %q", out.String(), want)
			}
		})
	}
}

func TestReadEventsDetectsMissingWatchPathWithoutEvent(t *testing.T) {
	t.Parallel()

	target, err := newWatchTarget(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(target.path); err != nil {
		t.Fatal(err)
	}
	checks := make(chan time.Time, 1)
	checks <- time.Time{}
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	if err := readEvents(ctx, target, io.Discard, nil, nil, checks); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("readEvents error = %v, want missing original path", err)
	}
}

func TestWatchTargetDistinguishesReplacementFromOriginal(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	directory := filepath.Join(root, "example")
	if err := os.Mkdir(directory, 0o700); err != nil {
		t.Fatal(err)
	}
	target, err := newWatchTarget(directory)
	if err != nil {
		t.Fatal(err)
	}
	if err := target.check(); err != nil {
		t.Fatalf("unchanged directory failed verification: %v", err)
	}
	if err := os.Rename(directory, filepath.Join(root, "moved")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(directory, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := target.check(); err == nil {
		t.Error("replacement directory passed verification")
	}
}

func TestWatchNamedReadinessUsesNameAndLabel(t *testing.T) {
	t.Parallel()

	target, err := newLabeledWatchTarget(t.TempDir(), "~/Downloads")
	if err != nil {
		t.Fatal(err)
	}
	target.name = "downloads"
	w, err := fsnotify.NewWatcher()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	ready := make(readinessWriter, 1)
	done := make(chan error, 1)
	go func() { done <- watch(ctx, target, ready, w) }()

	select {
	case got := <-ready:
		if want := "Watching: downloads (~/Downloads)\n\n"; got != want {
			t.Errorf("readiness = %q, want %q", got, want)
		}
	case err := <-done:
		t.Fatalf("watch exited before readiness: %v", err)
	case <-time.After(5 * time.Second):
		t.Fatal("watch did not become ready")
	}
	cancel()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestLabeledWatchTargetNamesLabelInErrors(t *testing.T) {
	t.Parallel()

	missing := filepath.Join(t.TempDir(), "missing")
	if _, err := newLabeledWatchTarget(missing, "~/missing"); err == nil || !strings.Contains(err.Error(), `"~/missing"`) {
		t.Errorf("error = %v, want it to name the label", err)
	}
	if err := WatchNamed(t.Context(), Named{Name: "d", Directory: missing, Label: "~/missing"}, io.Discard); err == nil || !strings.Contains(err.Error(), `"~/missing"`) {
		t.Errorf("WatchNamed error = %v, want it to name the label", err)
	}
}

func TestReadEventsFiltersAndPrefixesNamedEvents(t *testing.T) {
	t.Parallel()

	directory := filepath.Join("parent", "example")
	child := filepath.Join(directory, "child.txt")
	events := make(chan fsnotify.Event, 3)
	events <- fsnotify.Event{Name: child, Op: fsnotify.Create}
	events <- fsnotify.Event{Name: child, Op: fsnotify.Write}
	events <- fsnotify.Event{Name: child, Op: fsnotify.Remove}
	close(events)
	target := watchTarget{argument: directory, label: "~/example", name: "downloads", events: fsnotify.Create | fsnotify.Write}

	var out strings.Builder
	if err := readEvents(t.Context(), target, &out, events, nil, nil); err == nil {
		t.Fatal("readEvents did not report the closed event channel")
	}
	if want := "[downloads] CREATE  " + child + "\n[downloads] WRITE   " + child + "\n"; out.String() != want {
		t.Errorf("stdout = %q, want %q", out.String(), want)
	}
}

func TestReadEventsStopsOnDirectoryLossWhenRemoveIsNotSelected(t *testing.T) {
	t.Parallel()

	for _, op := range []fsnotify.Op{fsnotify.Remove, fsnotify.Rename} {
		t.Run(op.String(), func(t *testing.T) {
			events := make(chan fsnotify.Event, 1)
			events <- fsnotify.Event{Name: "example", Op: op}
			target := watchTarget{argument: "example", label: "~/example", name: "downloads", events: fsnotify.Create}

			var out strings.Builder
			err := readEvents(t.Context(), target, &out, events, nil, nil)
			if want := `watched directory "~/example" is no longer available`; err == nil || err.Error() != want {
				t.Errorf("readEvents error = %v, want %q", err, want)
			}
			if out.Len() != 0 {
				t.Errorf("stdout = %q, want no output", out.String())
			}
		})
	}
}
