# FileHook contributor instructions

## Project overview

FileHook is a cross-platform Go CLI project focused on local filesystem automation.
The current command entry point exits without processing files or executing actions.
Describe repository behavior accurately and do not claim capabilities absent from the source.

## Repository organization

- `cmd/filehook/`: executable entry point.
- `internal/`: private application packages.
- `docs/architecture/`: current implementation structure.
- `docs/decisions/`: accepted architectural decisions (ADRs).
- `examples/`: example FileHook configurations.
- `test/integration/`: integration tests tagged with `integration`.
- `openspec/`: source of truth for application behavior and change proposals.

## Development commands

- `make help`: list shortcuts.
- `make build`: build the CLI.
- `make test`: run unit tests.
- `make test-race`: run tests with the race detector where supported.
- `make test-integration`: run integration-tagged tests.
- `make lint` / `make lint-docs`: run code or documentation checks.
- `make fmt`: format Go code.
- `make check`: run local pre-submission quality checks.
- `make release-snapshot`: build a local, unpublished release snapshot.

Use the Go version in `go.mod` as the source of truth.
Underlying Go commands must remain usable without Make, including on Windows.

## Go conventions

- Prefer idiomatic Go and the standard library where practical.
- Avoid premature abstractions; use composition and focused interfaces.
- Keep package responsibilities clear and errors explicit.
- Propagate `context.Context` where cancellation is necessary.
- Ensure goroutines have a defined lifecycle.
- Avoid unbounded queues and uncontrolled concurrency.
- Keep operating-system differences in mind.
- Favor maintainability over cleverness.

## Architecture and security

- Never implicitly invoke a shell to execute user-configured actions.
- Never log secrets or sensitive environment variables.
- Design for least privilege, local operation, graceful shutdown, and safe resource management.
- Do not add a database, external service, mandatory telemetry, or runtime dependency without an approved requirement.
- Document significant accepted decisions in `docs/decisions/`.
  Do not mark an undecided choice as accepted.

## Specifications and behavior changes

- Read relevant OpenSpec specifications before modifying behavior.
- Use OpenSpec as the source of truth for durable application requirements.
- Propose a change with `/openspec-propose`, then implement it with the corresponding OpenSpec apply workflow after review.
- Add concrete requirement scenarios for agreed behavior; do not invent requirements or duplicate them in architecture documentation.
- Update OpenSpec tasks to reflect actual progress and validate changes before completion.
- The initial repository foundation is tooling and documentation only and intentionally has no behavior delta.

## Testing

- Add unit tests beside Go source files.
- Put integration tests in `test/integration/` with the `integration` build tag.
- Cover cross-platform filesystem behavior on Linux, macOS, and Windows.
- Prefer deterministic tests; avoid timing assumptions and external services.
- Test cancellation, graceful shutdown, and resource cleanup for concurrent behavior.
- Map tests to OpenSpec requirement scenarios where applicable.
- Do not introduce arbitrary coverage thresholds.

## Documentation

- Use concise, accessible language and explain user-visible behavior.
- Write one sentence per source line in repository-authored Markdown prose, including list items.
- Break lines at sentence boundaries rather than wrapping to a fixed width.
- Use blank lines only to separate paragraphs.
- Update public documentation when behavior changes.
- Distinguish implemented behavior from project constraints and requirements.
- Keep architecture documentation proportional to project maturity.

## Definition of done

A change is complete when its agreed requirements are met, tests and relevant documentation are updated, significant decisions are recorded, and the applicable formatting, lint, test, security, and OpenSpec checks pass.
Report any check that could not be run and why.
