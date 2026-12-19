# Examples

This directory contains example FileHook configuration files.

## Watcher configuration

The [watcher configuration](./filehook.yaml) prints new and changed files in your Downloads folder.
Run it from the repository root after building FileHook:

```sh
./filehook run examples/filehook.yaml
```

Each configuration has a `watchers` list.
FileHook currently supports exactly one watcher and reports an error if the list contains more.

| Key | Required | Description |
| --- | --- | --- |
| `name` | Yes | Shown in the readiness line and before every event line. |
| `path` | Yes | The directory to watch, without its subdirectories. |
| `events` | No | Any of `create`, `modify`, `rename`, and `remove`; all four are used when omitted or null. |

The `modify` event is printed as `WRITE`.
FileHook rejects unknown keys, unknown event names, and missing values, and reports the file and either a line number or the affected field when available.

## Paths

Write `path` in the normal style of your operating system.

- On macOS and Linux, use paths such as `~/Downloads` or `/Users/you/Downloads`.
- On Windows, use paths such as `~/Downloads`, `C:/Users/you/Downloads`, or `C:\Users\you\Downloads`.
- A leading `~` means your home directory on every operating system, but `~otheruser` is not expanded.
- Relative paths such as `inbox` are resolved from the folder that contains the configuration file, not from the current directory.
- Environment variables such as `$HOME` and `%USERPROFILE%` are not expanded.

On Windows, do not put backslash paths in double quotes.
YAML treats a backslash inside double quotes as an escape, so `"C:\Users\you"` fails to load.
Leave the path unquoted, use single quotes such as `'C:\Users\you'`, or use forward slashes.
