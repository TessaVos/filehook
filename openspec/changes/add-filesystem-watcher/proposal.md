# Proposal

## Why

FileHook does not yet observe filesystem activity.
A small watcher that prints events makes filesystem notifications, error handling, and Ctrl+C shutdown easy to see before FileHook starts acting on those events.

## What Changes

- Add `filehook watch <directory>` to watch one local directory and report when the watch is ready.
- Print create, write, rename, and remove notifications for immediate children.
- Stop cleanly on Ctrl+C and report setup or runtime watcher failures, including loss of the watched directory at its original path.
- Do not follow a renamed or moved directory, or switch to a replacement at the original path.
- Leave recursive watching, configuration, filtering, event coalescing, and action execution out of scope.

## Capabilities

### New Capabilities

- `filesystem-watcher`: Watch a single local directory and report filesystem notifications until interrupted or a watcher failure occurs.

### Modified Capabilities

## Impact

- Add the watch command and an internal watcher implementation using `fsnotify`.
- Add focused tests for event output, errors, cancellation, and loss of the original watch path, and document how to try the command locally.
