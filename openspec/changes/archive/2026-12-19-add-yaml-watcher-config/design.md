# Design

## Context

The [CLI entry point](../../../cmd/filehook/main.go) dispatches only `filehook watch <directory>` and passes the argument to [`watcher.Watch`](../../../internal/watcher/watch.go).
The watcher stores that argument in a watch target, which uses it for registration, the readiness line, and failure messages.
It prints every supported operation for immediate children.
The module has no YAML dependency.
See the [proposal](./proposal.md) for motivation and the [watcher-configuration specification](./specs/watcher-configuration/spec.md) for the behavior contract.

## Goals / Non-Goals

**Goals:**

- Load and fully validate the configuration before any filesystem watch is registered.
- Give configuration errors a file name and either a YAML line number or a field name.
- Reuse the existing watch loop, readiness ordering, cleanup, and lost-directory detection for configured watches.
- Keep the configuration types shaped as a list so concurrent watchers can be added later without a format change.

**Non-Goals:**

- Run more than one watcher, reload the file while running, or search default locations for a configuration file.
- Generate a starter configuration file.
- Introduce a CLI framework or a general-purpose path templating system.

## Decisions

1. Use `go.yaml.in/yaml/v3` for decoding.
   It is the maintained continuation of the archived `gopkg.in/yaml.v3` and supports strict field checking with `Decoder.KnownFields(true)`.
   JSON and TOML were not considered because [ADR-0002](../../../docs/decisions/0002-yaml-configuration.md) designates YAML.
2. Add an internal `config` package that owns reading, decoding, validation, and path resolution.
   It returns a validated value with the watcher name, the path as written, the resolved directory, and the selected events.
   The CLI calls it and passes the result to the watcher, so the watcher stays unaware of YAML.
3. Decode into typed structs with strict field checking.
   The standard decoder rejects unknown fields, wrong types, malformed YAML, and duplicate keys without hand-written mapping validation.
   Use `go-playground/validator/v10` struct tags to check the watcher list, required fields, and event choices in one validation pass after decoding.
   Treat omitted and null `events` as the default, and reject empty lists and null list entries.
   Report field names and list indices for tag validation errors.
   Treat an empty file as having no watchers, and reject a second YAML document in the same file rather than silently ignoring it.
   Include the configuration path on every error and the YAML decoder's line number when it provides one.
4. Resolve paths with the operating system's own rules.
   Expand `~` only when it stands alone or is followed by a path separator, using `os.UserHomeDir` and accepting both `/` and `\` after `~` on Windows.
   Leave absolute paths as they are, join relative paths to the absolute directory of the configuration file, and clean the result.
   `filepath.Clean` converts `/` to `\` on Windows, so forward-slash Windows paths work without extra handling.
   Do not call `os.ExpandEnv`, so `$VAR` and `%VAR%` stay literal.
5. Extend the watcher with a configured entry point instead of changing `Watch`.
   Split the watch target's single argument into the registered directory and a display label.
   `filehook watch` sets both to the supplied argument, so its output and errors stay byte-for-byte unchanged.
   A configured watch registers the resolved directory, labels readiness and failures with the configured path as written, and prints `Watching: <name> (<path>)`.
   Pass the selected events as an `fsnotify.Op` mask and an optional `[<name>]` line prefix followed by one space into event formatting.
   Apply the mask only to printed lines, and keep checking for `Remove` and `Rename` on the watched directory itself, so a filter without `remove` still stops when the directory is lost.
6. Keep `watchers` as a list.
   Enforce the current size limit with a validation tag rather than changing the YAML structure.
7. Validate names for output safety.
   Reject names that are empty after trimming whitespace or that contain control characters, so a name cannot break or forge output lines.
   Print accepted names as written.

## Risks / Trade-offs

- [Windows users write `"C:\Users\X"` in double quotes, where YAML treats `\U` as an escape] → Document unquoted, single-quoted, and forward-slash forms in the example and README, and rely on the YAML error with its line number.
- [Windows drive-relative paths such as `C:foo` and rooted paths such as `\foo` are not absolute to `filepath.IsAbs`] → Join them to the configuration directory like other relative paths and let the existing directory check report a clear failure that names the configured path.
- [A typo such as a U+02DC small tilde in `˜/Downloads` does not expand] → The path is treated as relative and the missing-directory error shows the path as written, which makes the character visible.
- [Line numbers are unavailable for some errors, such as reading the file] → Name the file and omit the line in those cases, as the specification allows.
- [For some YAML syntax errors the library reports the line before the problem or the start of the enclosing block] → Preserve the library's diagnostic rather than guessing a more precise location.
- [Event paths are reported under the resolved directory, not under `~`] → Show the written path in the readiness line so users can relate the two.
