# FileHook

FileHook is a cross-platform Go CLI project focused on local filesystem automation.

## Build from source

Install the Go version declared in the [module definition](./go.mod) or a newer compatible release.
From the repository root, use the project build target:

```sh
make build
```

If Make is unavailable, the equivalent Go command is:

```sh
go build ./cmd/filehook
```

This creates `filehook` in the repository root on macOS and Linux, or `filehook.exe` on Windows.

## Watch a directory

Create an `example` directory in the repository root, or substitute the path to an existing directory.
On macOS or Linux, run:

```sh
./filehook watch ./example
```

On Windows, run:

```powershell
.\filehook.exe watch .\example
```

Once the watcher is ready, make a change in `example` from another terminal or your file manager.
For example, creating `hello.txt` can produce:

```text
Watching: ./example

CREATE  example/hello.txt
```

FileHook prints `CREATE`, `WRITE`, `RENAME`, and `REMOVE` notifications for immediate children only.
The exact events and path format depend on the operating system and how the file was changed.
FileHook does not run actions in response to events.
Press Ctrl+C to stop watching.
If the watched directory is deleted, renamed, moved (including to Trash), or replaced at its original path, FileHook stops, names the original path on stderr, and exits with a nonzero status.
It does not follow the moved directory or start watching a replacement.
