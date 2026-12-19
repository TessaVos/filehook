# Tasks

## 1. Configuration loading

- [x] 1.1 Add the `go.yaml.in/yaml/v3` module dependency and verify `go build ./...` succeeds with the Go version declared in `go.mod`.
- [x] 1.2 Add the internal `config` package that reads one file and strictly decodes the `watchers` list, with table tests for a minimal valid file, an empty file, a missing or empty `watchers` list, two watchers, a second YAML document, malformed YAML, unknown top-level and watcher keys, and a wrong value type, each asserting the file name and line in the error where the specification requires them.
- [x] 1.3 Validate `name`, `path`, and `events` with struct tags, with tests for missing and whitespace-only name or path, a name with a line break, omitted or null events selecting all four, `modify` selecting write, repeated names, an empty list or null entry, and unknown names such as `delete` and `Create` reporting their list indices and the valid names.
- [x] 1.4 Resolve watch paths with home expansion and configuration-relative joining, with tests for `~`, `~/Downloads`, `~alice/Downloads`, `$HOME/Downloads`, absolute paths, and relative paths resolved from the configuration directory rather than the working directory, plus Windows-only tests for `C:/...`, `C:\...`, and `~\...`.

## 2. Configured watching

- [x] 2.1 Separate the watch target's registered directory from its display label and add a configured entry point with an event mask and name prefix, with unit tests for prefixed and filtered event lines and the `Watching: <name> (<path>)` readiness line, and verify the existing watcher tests pass unchanged.
- [x] 2.2 Add a unit test showing that a watch whose filter excludes `remove` still stops with an error naming the configured path when the watched directory is removed or renamed.

## 3. Command and documentation

- [x] 3.1 Wire `filehook run <config-file>` in the CLI, with command tests for no argument, extra arguments, an unreadable file, an invalid configuration, and a configured directory that does not exist, each verifying a nonzero exit, a stderr message, and no readiness line, and verify the existing `watch` command tests pass unchanged.
- [x] 3.2 Add tagged integration tests that run a configuration from a different working directory, wait for the readiness line, and verify a `[<name>] CREATE` line for a created file and no `REMOVE` line when `remove` is not selected, and that the command exits successfully on interrupt where the runner supports interrupt delivery.
- [x] 3.3 Add `examples/filehook.yaml` with the downloads watcher, explain macOS, Linux, and Windows path forms in `examples/README.md` including the double-quoted backslash pitfall, and verify the example loads with `filehook run` after pointing its path at an existing directory.
- [x] 3.4 Document `filehook run` in the README with sample output, update the component architecture diagram for the configuration package, note in ADR-0002 that the executable now loads configuration, mention the new specification in `openspec/README.md`, and verify `make lint-docs` passes.

## 4. Verification

- [x] 4.1 Run `make check`, `make test-race`, and `make test-integration`, rebuild the CLI, run the example configuration locally, and report any check that could not be run.
