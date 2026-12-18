# System context

Current runtime context.
The command performs no external operations.

```mermaid
flowchart LR
    Developer[Developer or user] -->|Starts command| FileHook[FileHook CLI]
    FileHook -->|Exits successfully| Developer
```
