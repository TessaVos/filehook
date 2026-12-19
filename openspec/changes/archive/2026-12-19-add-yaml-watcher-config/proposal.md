# Proposal

## Why

FileHook can only watch a directory that is typed on the command line, so a watch cannot be named, filtered, saved, or reviewed.
[ADR-0002](../../../docs/decisions/0002-yaml-configuration.md) designates YAML as the configuration format, but the executable does not load configuration yet.
Reading a user-written YAML file is the first step toward configured automation.

## What Changes

- Add `filehook run <config-file>` to load a YAML configuration file that the user writes and start the watcher it describes.
- Define a `watchers` list where each entry has a required `name`, a required `path`, and an optional `events` list.
- Accept exactly one watcher for now and reject a file with more than one, so the list format stays stable when concurrent watchers are added later.
- Accept OS-native paths, expand a leading `~` to the user's home directory, and resolve relative paths from the folder that contains the configuration file.
- Support the event names `create`, `modify`, `rename`, and `remove`, watch all four when `events` is omitted or null, and print only the selected events.
- Prefix the readiness line and every event line with the watcher name.
- Reject unknown keys, missing or invalid values, and unknown event names with an error that names the configuration file and, where available, the line.
- Keep `filehook watch <directory>` unchanged.
- Leave multiple concurrent watchers, a generated starter file (`filehook init`), environment variable expansion, recursive watching, and action execution out of scope.

## Capabilities

### New Capabilities

- `watcher-configuration`: Load a user-written YAML configuration file, validate its watcher definition, and run the configured watch with name-prefixed, event-filtered output.

### Modified Capabilities

## Impact

- Add the `run` command to the [CLI entry point](../../../cmd/filehook/main.go).
- Add an internal configuration package for loading, validation, and path resolution.
- Extend the [watcher package](../../../internal/watcher/) with an event filter and an optional name prefix without changing `filehook watch` output.
- Add `go.yaml.in/yaml/v3` for decoding and `go-playground/validator/v10` for validating fields.
- Add an example configuration in [examples/](../../../examples/), document the command in the README, update the architecture diagram, and note in ADR-0002 that configuration is now loaded.
