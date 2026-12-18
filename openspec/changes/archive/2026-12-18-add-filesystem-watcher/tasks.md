# Tasks

## 1. Watcher loop

- [x] 1.1 Add the `fsnotify` Go module dependency and verify the watcher package builds with the Go version declared by the project.
- [x] 1.2 Implement notification formatting and direct-child filtering, with unit tests for all four operations, combined flags, ignored attribute changes, and nested paths.
- [x] 1.3 Register one directory and run the cancellable event loop, with focused tests for readiness, idle cancellation, cleanup, and propagation of a watcher error such as overflow.

## 2. Command and documentation

- [x] 2.1 Wire `filehook watch <directory>` to the watcher and translate Ctrl+C to context cancellation, with command tests for invalid arguments, a missing directory, and a file passed as the directory.
- [x] 2.2 Add a tagged integration test that starts the watch, waits for readiness, creates a file, and verifies a matching `CREATE` line without asserting the full event sequence.
- [x] 2.3 Verify successful CLI exit after an interrupt with a tagged process test where the runner supports interrupt delivery, using readiness to synchronize instead of a sleep.
- [x] 2.4 Document the watch command and its limits in the README and update the current architecture diagram, then run the documented example locally.

## 3. Verification

- [x] 3.1 Run the applicable repository checks, including unit, race, integration, formatting, lint, dependency security, and OpenSpec validation, and report any unavailable checks.

## 4. Watched directory deletion

- [x] 4.1 Stop through the existing error and cleanup path when the watched directory itself is removed, with unit tests that distinguish removal of the watched directory from removal of a child.
- [x] 4.2 Document the deletion behavior in the README and add a tagged process test that waits for readiness, deletes the watched directory, and verifies a bounded nonzero exit and a diagnostic naming the directory.
- [x] 4.3 Rerun the applicable verification checks for the deletion behavior and report any unavailable checks.

## 5. Loss of the original watch path

- [x] 5.1 Handle watched-directory rename notifications and check the original path and directory identity in the existing event loop, with focused tests for unchanged and replaced paths and loss without a filesystem event.
- [x] 5.2 Document the stop behavior in the README and add tagged process tests that cover renaming, moving, and replacing the watched path, including moving an ancestor, while retaining deletion and Ctrl+C coverage.
- [x] 5.3 Run the applicable repository checks, rebuild the CLI, and verify the original command exits nonzero when its watched directory is moved.
