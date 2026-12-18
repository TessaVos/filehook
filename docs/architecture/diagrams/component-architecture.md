# Component architecture

The command entry point handles arguments, Ctrl+C, and exit status.
The watcher package registers the directory and reads filesystem notifications until cancellation or failure.

```mermaid
flowchart TB
    Entry[cmd/filehook] -->|Directory and context| Watcher[internal/watcher]
    Watcher -->|Register and close| Fsnotify[fsnotify]
    Fsnotify -->|Events and errors| Watcher
    Watcher -->|Readiness and event lines| Output[stdout]
    Watcher -->|Watch failure| Entry
```
