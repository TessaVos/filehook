# OpenSpec

OpenSpec is the source of truth for FileHook's durable application behavior.
The [filesystem watcher specification](./specs/filesystem-watcher/spec.md) defines the behavior of `filehook watch`.
The watcher configuration specification defines the YAML file that `filehook run` loads.

The repository is initialized for GitHub Copilot using the official OpenSpec CLI.
Generated project skills are in `.agents/skills/`; shared settings are in the [OpenSpec configuration](./config.yaml).

## Workflow

1. Read the relevant capability specifications.
2. Create and review a change proposal, design, requirements, and tasks.
3. Implement only agreed requirements and update their tests.
4. Validate the change with `openspec validate --all`.
5. Archive completed changes using the OpenSpec lifecycle.

The archived [`initialize-project-foundation` change](./changes/archive/2026-12-18-initialize-project-foundation/README.md) records the repository tooling and documentation setup.
