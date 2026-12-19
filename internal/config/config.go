// Package config loads and validates FileHook YAML configuration files.
package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/fsnotify/fsnotify"
	"github.com/go-playground/validator/v10"
	"go.yaml.in/yaml/v3"
)

// Config is a validated FileHook configuration.
type Config struct {
	Watchers []Watcher
}

// Watcher is a validated watcher definition.
type Watcher struct {
	Name      string
	Path      string
	Directory string
	Events    fsnotify.Op
}

// AllEvents selects every event that a configuration can name.
const AllEvents = fsnotify.Create | fsnotify.Write | fsnotify.Rename | fsnotify.Remove

var eventOperations = map[string]fsnotify.Op{
	"create": fsnotify.Create,
	"modify": fsnotify.Write,
	"rename": fsnotify.Rename,
	"remove": fsnotify.Remove,
}

type rawConfig struct {
	// Pointer elements keep null entries in the slice so validation can reject them.
	Watchers []*rawWatcher `yaml:"watchers" validate:"min=1,max=1,dive,required"`
}

type rawWatcher struct {
	Name string `yaml:"name" validate:"notblank"`
	Path string `yaml:"path" validate:"notblank"`
	// Pointer elements keep null entries in the slice so validation can reject them.
	Events []*string `yaml:"events" validate:"omitnil,min=1,dive,required,oneof=create modify rename remove"`
}

var validate = func() *validator.Validate {
	v := validator.New(validator.WithRequiredStructEnabled())
	if err := v.RegisterValidation("notblank", func(field validator.FieldLevel) bool {
		return strings.TrimSpace(field.Field().String()) != ""
	}); err != nil {
		panic(err)
	}
	return v
}()

// Load reads, validates, and resolves the configuration file at path.
func Load(path string) (Config, error) {
	data, err := os.ReadFile(path) //nolint:gosec // The user names the configuration file to read.
	if err != nil {
		return Config{}, fmt.Errorf("read configuration %q: %w", path, err)
	}
	dir, err := filepath.Abs(filepath.Dir(path))
	if err != nil {
		return Config{}, fmt.Errorf("resolve configuration directory for %q: %w", path, err)
	}
	return parse(path, dir, data, os.UserHomeDir)
}

func parse(file, dir string, data []byte, home func() (string, error)) (Config, error) {
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)

	var raw rawConfig
	if err := decoder.Decode(&raw); err != nil && !errors.Is(err, io.EOF) {
		return Config{}, fmt.Errorf("%s: %w", file, err)
	}
	var extra yaml.Node
	if err := decoder.Decode(&extra); err == nil {
		return Config{}, fmt.Errorf("%s:%d: only one YAML document is supported", file, extra.Line)
	} else if !errors.Is(err, io.EOF) {
		return Config{}, fmt.Errorf("%s: %w", file, err)
	}

	if err := validate.Struct(raw); err != nil {
		return Config{}, fmt.Errorf("%s: %w", file, validationError(err))
	}

	w := raw.Watchers[0]
	if strings.IndexFunc(w.Name, unicode.IsControl) >= 0 {
		return Config{}, fmt.Errorf("%s: watcher name %q contains an invalid character", file, w.Name)
	}

	directory, err := resolvePath(w.Path, dir, home)
	if err != nil {
		return Config{}, fmt.Errorf("%s: %w", file, err)
	}
	events := AllEvents
	if w.Events != nil {
		events = 0
		for _, event := range w.Events {
			events |= eventOperations[*event]
		}
	}
	return Config{Watchers: []Watcher{{
		Name: w.Name, Path: w.Path, Directory: directory, Events: events,
	}}}, nil
}

func validationError(err error) error {
	var fields validator.ValidationErrors
	if !errors.As(err, &fields) {
		return err
	}

	field := fields[0]
	name := strings.ToLower(field.Field())
	switch field.Tag() {
	case "required":
		if strings.HasPrefix(name, "watchers[") {
			return errors.New("watcher must be a mapping")
		}
		fallthrough
	case "notblank":
		return fmt.Errorf("watcher %s is required", name)
	case "min":
		if name == "watchers" {
			return errors.New(`at least one watcher is required under "watchers"`)
		}
		return errors.New(`at least one event is required; omit "events" to watch all events`)
	case "max":
		return errors.New("only one watcher is currently supported")
	case "oneof":
		return fmt.Errorf("%s: unknown event %q (valid events: %s)", name, field.Value(), strings.ReplaceAll(field.Param(), " ", ", "))
	default:
		return err
	}
}

// resolvePath expands a leading home directory shorthand and resolves relative paths from dir.
func resolvePath(path, dir string, home func() (string, error)) (string, error) {
	if path == "~" || (len(path) > 1 && path[0] == '~' && os.IsPathSeparator(path[1])) {
		userHome, err := home()
		if err != nil {
			return "", fmt.Errorf("expand ~ in path %q: %w", path, err)
		}
		path = userHome + path[1:]
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(dir, path)
	}
	return filepath.Clean(path), nil
}
