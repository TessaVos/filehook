# Design

## Context

The [CLI entry point](../../../../cmd/filehook/main.go) was a no-op before this change, and the [integration smoke test](../../../../test/integration/smoke_test.go) checks that running it without arguments succeeds.
See the [proposal](./proposal.md) for motivation and the [watcher specification](./specs/filesystem-watcher/spec.md) for the CLI contract.

## Goals / Non-Goals

**Goals:**

- Keep signal handling and exit status at the CLI boundary.
- Give the watcher one owner and make its event loop testable without sending process signals.

**Non-Goals:**

- Introduce a CLI framework, a worker pool, or a separate event queue.
- Follow the watched directory to a new path, reattach to a replacement, or recover missed child notifications.

## Decisions

1. Use `fsnotify` instead of polling or implementing OS-specific backends.
   It exposes native filesystem notifications through event and error channels on Linux, macOS, and Windows.
   Polling for child events would add snapshot and diff logic and could miss short-lived changes.
2. Keep the command in the existing CLI and put watching in an internal package.
   Keep no-argument execution as a successful no-op to preserve the existing smoke behavior.
   Use `signal.NotifyContext` with `os.Interrupt` in the CLI, and pass the context and an output writer to the watcher.
   This keeps process concerns out of the watcher and lets tests cancel it directly.
3. Let the watcher own resource creation, registration, and cleanup.
   Check that the input is a directory because `fsnotify` can also register files.
   Close the watcher on every exit path after construction, including registration failures.
   Run one `select` loop over events, errors, and cancellation in the calling goroutine instead of starting a second FileHook goroutine.
   Check for channel closure to avoid a busy loop, treating closure during an active watch as a failure unless cancellation is already in effect.
   Return errors to the CLI for reporting rather than calling `os.Exit` before cleanup.
4. Decode operations as flags and output one line per supported flag.
   Before filtering for direct children, treat `Remove` and `Rename` notifications for the watched directory itself as terminal.
   Limit output to direct children, using native path handling to check scope while leaving the reported path unchanged for display.
   Do not correlate or normalize event sequences, because that would suggest guarantees the operating system does not provide.
5. Validate the original path even when there are no filesystem events.
   Capture the absolute startup path and a stable identity for the registered directory before reporting readiness.
   Keep the supplied argument for messages and preserve the existing child event paths.
   Recheck what the original path resolves to on a one-second ticker in the same event loop.
   If the path cannot be verified or no longer identifies the same directory, return an error naming the original path and use the existing cleanup and CLI exit handling.
   On Windows, read identity without keeping an extra handle open that would prevent moves or deletion.

## Risks / Trade-offs

- Editors and operating systems can produce different event sequences.
  Test exact formatting with controlled notifications and use a real filesystem test to check that an expected create notification arrives without requiring an exact sequence.
- Platform backends differ in which watch-path changes they report, and moving an ancestor may produce no event for the watched directory.
  Check only the watch path on each tick, not its contents, and test a move with no event for the watched directory.
- A slow output consumer can delay the event loop and cause notification loss.
  Keep output synchronous for this first version and report overflow instead of silently continuing.
- Process interrupt delivery differs by platform.
  Test cancellation independently of signal delivery on all supported platforms and test the actual CLI interrupt where the test runner can deliver it reliably.
