# watcher-configuration Specification

## Purpose

Let users describe a named, event-filtered directory watch in a YAML file they write themselves, and run it with `filehook run`.

## Requirements

### Requirement: Run a configuration file

`filehook run <config-file>` SHALL accept exactly one argument naming a YAML configuration file, resolved from the current working directory when relative.
The command SHALL read and validate the whole file before registering any watch.

#### Scenario: Valid configuration starts a watch

- **WHEN** the user runs `filehook run filehook.yaml` and the file defines one valid watcher
- **THEN** FileHook starts watching the configured directory.

#### Scenario: Missing argument

- **WHEN** the user runs `filehook run` without a configuration file, or with more than one argument
- **THEN** FileHook prints usage to stderr and exits nonzero.

#### Scenario: Configuration file cannot be read

- **WHEN** the named configuration file does not exist or cannot be read
- **THEN** FileHook names the file on stderr and exits nonzero without printing a readiness line.

#### Scenario: Existing watch command is unchanged

- **WHEN** the user runs `filehook watch <directory>`
- **THEN** the command behaves as the `filesystem-watcher` specification describes, without reading a configuration file.

### Requirement: Define watchers in YAML

The configuration file SHALL contain a top-level `watchers` list whose entries accept only the keys `name`, `path`, and `events`.
`name` and `path` SHALL be required non-empty strings, and `events` SHALL be optional.

#### Scenario: Minimal watcher

- **WHEN** the file contains a single watcher with only `name: downloads` and `path: ~/Downloads`
- **THEN** the configuration is valid.

#### Scenario: Missing watchers list

- **WHEN** the file is empty or has no `watchers` key, or `watchers` is an empty list
- **THEN** FileHook reports that at least one watcher is required and exits nonzero.

#### Scenario: Missing name or path

- **WHEN** a watcher omits `name` or `path`, or sets either to an empty or whitespace-only value
- **THEN** FileHook reports which field is missing and exits nonzero.

### Requirement: Limit configuration to one watcher

The command SHALL reject a configuration that defines more than one watcher, rather than ignoring the extra entries.

#### Scenario: Two watchers

- **WHEN** the `watchers` list contains two entries
- **THEN** FileHook reports that only one watcher is currently supported and exits nonzero without watching either directory.

### Requirement: Reject invalid configuration

The command SHALL reject YAML syntax errors, unknown keys, and values of the wrong type, naming the configuration file and the line of the problem when the line is known.
The command SHALL NOT start watching when the configuration is invalid.

#### Scenario: Misspelled key

- **WHEN** a watcher contains `evnets:` instead of `events:`
- **THEN** FileHook reports the unknown key `evnets` with its line number and exits nonzero.

#### Scenario: Unknown top-level key

- **WHEN** the file contains a top-level key other than `watchers`
- **THEN** FileHook reports the unknown key with its line number and exits nonzero.

#### Scenario: Malformed YAML

- **WHEN** the file is not valid YAML
- **THEN** FileHook reports a parse error that names the file and line and exits nonzero.

#### Scenario: Wrong value type

- **WHEN** `events` is a string instead of a list
- **THEN** FileHook reports the type problem with its line number and exits nonzero.

### Requirement: Accept OS-native watch paths

`path` SHALL use the native path syntax of the operating system running FileHook.
A leading `~` followed by nothing or a path separator SHALL expand to the current user's home directory.
A relative path SHALL resolve from the directory that contains the configuration file.
Environment variables SHALL NOT be expanded.

#### Scenario: Home directory shorthand

- **WHEN** `path` is `~/Downloads` and the user's home directory is `/Users/tessa`
- **THEN** FileHook watches `/Users/tessa/Downloads`.

#### Scenario: Windows drive path

- **WHEN** FileHook runs on Windows and `path` is `C:/Users/X/Downloads` or `C:\Users\X\Downloads`
- **THEN** FileHook watches `C:\Users\X\Downloads`.

#### Scenario: Relative path

- **WHEN** the configuration file is `/srv/hooks/filehook.yaml`, `path` is `inbox`, and the command runs from another directory
- **THEN** FileHook watches `/srv/hooks/inbox`.

#### Scenario: Other user's home is not expanded

- **WHEN** `path` is `~alice/Downloads`
- **THEN** FileHook treats it as a relative path and does not expand it to another user's home directory.

#### Scenario: Environment variable is not expanded

- **WHEN** `path` is `$HOME/Downloads`
- **THEN** FileHook treats `$HOME` literally as part of a relative path.

#### Scenario: Configured directory does not exist

- **WHEN** the resolved path does not exist or is not a directory
- **THEN** FileHook names the watcher and the configured path on stderr and exits nonzero without printing a readiness line.

### Requirement: Select watched events

`events` SHALL accept the lowercase names `create`, `modify`, `rename`, and `remove`, which select the `CREATE`, `WRITE`, `RENAME`, and `REMOVE` notifications.
When `events` is omitted or null, all four SHALL be selected.
Repeated names SHALL be accepted and treated as one selection.

#### Scenario: Only selected events are printed

- **WHEN** `events` lists `create` and `modify`, and a child file is created, written, and then removed
- **THEN** FileHook prints the `CREATE` and `WRITE` lines and no `REMOVE` line.

#### Scenario: Modify maps to write

- **WHEN** `events` lists only `modify` and a child file is written
- **THEN** FileHook prints a `WRITE` line for that file.

#### Scenario: Events omitted

- **WHEN** a watcher has no `events` key
- **THEN** FileHook prints `CREATE`, `WRITE`, `RENAME`, and `REMOVE` lines as they are reported.

#### Scenario: Null events

- **WHEN** a watcher sets `events` to null
- **THEN** FileHook selects all four event types, as if `events` were omitted.

#### Scenario: Unknown event name

- **WHEN** `events` contains `delete` or `Create`
- **THEN** FileHook reports the configuration file, event list index, unknown event name, and valid names, and exits nonzero.

#### Scenario: Empty event list

- **WHEN** `events` is an empty list
- **THEN** FileHook reports that at least one event is required and exits nonzero.

### Requirement: Show the watcher name in output

After registering the directory, the command SHALL print `Watching: <name> (<path>)` followed by a blank line to stdout, using `path` as written in the configuration.
Each event line SHALL start with `[<name>]` and one space, and otherwise use the event line format of `filehook watch`.
A name containing a line break or other control character SHALL be rejected.

#### Scenario: Readiness line

- **WHEN** the watcher `downloads` with `path: ~/Downloads` is registered
- **THEN** stdout begins with `Watching: downloads (~/Downloads)` followed by a blank line.

#### Scenario: Event line

- **WHEN** the watcher `downloads` receives a create notification for `report.pdf`
- **THEN** stdout includes the line `[downloads] CREATE  <path>`, where `<path>` is the path of `report.pdf` inside the resolved watch directory.

#### Scenario: Name with a line break

- **WHEN** `name` contains a line break
- **THEN** FileHook reports that the name contains an invalid character and exits nonzero.

### Requirement: Keep directory watch behavior

A configured watch SHALL observe only immediate children of the resolved directory, stop cleanly on Ctrl+C, and stop with a nonzero exit when the directory is lost, as the `filesystem-watcher` specification describes for `filehook watch`.
Failure messages SHALL name the configured path.

#### Scenario: Interrupt during a configured watch

- **WHEN** the user presses Ctrl+C during a configured watch
- **THEN** FileHook stops watching, releases watcher resources, and exits successfully.

#### Scenario: Configured directory is deleted

- **WHEN** the configured directory is deleted after the readiness line
- **THEN** FileHook names the configured path on stderr and exits nonzero.

#### Scenario: Nested activity is ignored

- **WHEN** a file changes in a subdirectory of the configured directory
- **THEN** no event line is printed for that nested file.
