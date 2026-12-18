# filesystem-watcher Specification

## Purpose

Let users observe filesystem activity in one local directory from the command line without running actions.

## Requirements

### Requirement: Start a directory watch

`filehook watch <directory>` SHALL accept exactly one existing local directory and watch only its immediate children, without recursing into subdirectories.
After registering the directory and before printing any events, the command SHALL print `Watching: <directory>` to stdout using the supplied argument.

#### Scenario: Watch becomes ready

- **WHEN** the user runs `filehook watch ./example` and the directory is successfully registered
- **THEN** stdout begins with `Watching: ./example` followed by a blank line.

#### Scenario: Activity inside a nested directory

- **WHEN** a file changes inside a subdirectory of the watched directory
- **THEN** no event line is printed for that nested file.

### Requirement: Print supported filesystem notifications

For each supported operation reported on an immediate child, the command SHALL print one line to stdout with the uppercase operation left-aligned in six columns, followed by two spaces and the reported path.
The supported operations are `CREATE`, `WRITE`, `RENAME`, and `REMOVE`.
The command SHALL NOT reconstruct rename destinations, deduplicate notifications, or infer unreported events.

#### Scenario: Create notification

- **WHEN** the watcher receives a create notification with the path `example/hello.txt`
- **THEN** stdout includes `CREATE  example/hello.txt`.

#### Scenario: Multiple supported operations in one notification

- **WHEN** a notification reports both create and write operations for the same path
- **THEN** stdout includes separate `CREATE` and `WRITE` lines for that path.

#### Scenario: Unsupported operation

- **WHEN** a notification reports only an attribute change
- **THEN** no event line is printed for that notification.

### Requirement: Stop cleanly on interrupt

The command SHALL stop watching, release the watcher resources, and exit successfully when the user presses Ctrl+C during an active watch.

#### Scenario: Interrupt while waiting for events

- **WHEN** the user presses Ctrl+C while the watch is active and no events are arriving
- **THEN** the command exits successfully without waiting for another filesystem event or reporting the interrupt as an error.

### Requirement: Report watch failures

The command SHALL report invalid arguments, watcher startup failures, and runtime watcher failures to stderr and exit nonzero.
If the original watch path no longer resolves to the directory that was registered, the command SHALL stop watching, release watcher resources, and name the original path on stderr.
The command SHALL NOT wait for another filesystem event or interrupt, follow the directory to a different path, or switch to a replacement.

#### Scenario: Directory cannot be watched

- **WHEN** the supplied directory does not exist or cannot be registered
- **THEN** the command reports the failure to stderr and exits nonzero without printing a readiness message.

#### Scenario: Event stream overflows

- **WHEN** the watcher reports an event queue overflow
- **THEN** the command reports the failure to stderr and exits nonzero rather than continuing with an incomplete stream.

#### Scenario: The watched directory is deleted

- **WHEN** the watched directory itself is deleted after the readiness message
- **THEN** the command explains on stderr that the named directory is no longer available and exits nonzero without waiting for another event or an interrupt.

#### Scenario: The watched directory is renamed or moved

- **WHEN** the watched directory is renamed or moved elsewhere, including when it is moved to Trash
- **THEN** the command exits nonzero, naming the original path on stderr rather than following the directory.

#### Scenario: An ancestor of the watched directory is moved

- **WHEN** an ancestor directory is moved and the original watch path no longer resolves to the watched directory
- **THEN** the command exits nonzero and names the original path on stderr even if the backend does not emit an event for the watched directory.

#### Scenario: The original watch path is replaced

- **WHEN** the original watch path points to a different directory during an active watch
- **THEN** the command exits nonzero and names the original path on stderr instead of watching the replacement.

#### Scenario: An immediate child is deleted

- **WHEN** the watcher receives a remove notification for an immediate child of the watched directory
- **THEN** the command prints a `REMOVE` line for that child and continues watching.
