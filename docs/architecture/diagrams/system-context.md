# System context

FileHook observes the local filesystem without using a network service.

```mermaid
flowchart LR
    User[User] -->|Starts or interrupts watch| FileHook[FileHook CLI]
    FileHook -->|Registers watch| Filesystem[Local filesystem]
    Filesystem -->|Notifications| FileHook
    FileHook -->|Prints status and events| User
```
