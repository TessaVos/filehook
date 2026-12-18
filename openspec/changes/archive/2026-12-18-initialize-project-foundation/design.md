# Design

## Scope

Create a minimal, buildable Go module and repository workflows only.
The executable has no application behavior.
OpenSpec is the source of truth for application requirements.

## Decisions

- Use `github.com/TessaVos/filehook`, derived from the configured Git remote.
- Declare Go 1.27.5 in `go.mod`; CI reads that version from the module file.
- Use the official OpenSpec CLI with GitHub Copilot project skills and the `spec-driven` schema.
- Keep architecture documentation at the architectural level and preserve the OpenSpec separation between functional requirements and architecture.
- Use GitHub Actions for cross-platform builds/tests, quality checks, documentation linting, and tagged GoReleaser releases.

## Validation approach

Run compilation and unit/integration-tagged tests on Linux, macOS, and Windows.
Run race tests where supported and run code, documentation, vulnerability, and OpenSpec checks as separate quality steps.
Release snapshots remain local and must not publish.

## Risks

The toolchain and action versions are pinned and require periodic maintenance.
Filesystem semantics, configuration details, scheduling, and action behavior are absent from the current specification inventory.
