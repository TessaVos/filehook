# Component architecture

The command entry point handles arguments, Ctrl+C, and exit status.
The configuration package reads and validates a YAML file for `filehook run`.
The watcher package registers the directory and reads filesystem notifications until cancellation or failure.

```mermaid
flowchart TB
    Entry[cmd/filehook] -->|Configuration file path| Config[internal/config]
    Config -->|Validated watcher or error| Entry
    Entry -->|Directory, name, events, and context| Watcher[internal/watcher]
    Watcher -->|Register and close| Fsnotify[fsnotify]
    Fsnotify -->|Events and errors| Watcher
    Watcher -->|Readiness and event lines| Output[stdout]
    Watcher -->|Watch failure| Entry
```
