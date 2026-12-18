# Component architecture

Current application structure.
The executable contains one package.

```mermaid
flowchart TB
    Module[github.com/TessaVos/filehook] --> Entry[cmd/filehook]
    Entry --> Main[main]
    Main --> Exit[Process exits successfully]
```
