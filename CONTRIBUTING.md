# Contributing

Thank you for considering a contribution to FileHook. The repository contains project documentation and development tooling.

## Before you start

- Read [AGENTS.md](./AGENTS.md) for repository conventions and the definition of done.
- Read the relevant [OpenSpec](./openspec/README.md) requirements before proposing or changing behavior.
- Ensure behavior is specified in OpenSpec before changing it.
  If the requirements are absent, propose an OpenSpec change first.
- Use an issue for substantial changes so the scope can be agreed before work begins.

## Development setup

Install the Go version declared in the [module definition](./go.mod) or a newer compatible release.
Install Make for the shortcut commands. Go commands work directly on Windows even when Make is unavailable.

Run `make help` to discover commands.
Before submitting a pull request, run `make check` and, on a platform supported by the race detector, `make test-race`.
The [testing guide](./docs/guides/testing.md) lists the pinned tools and equivalent commands.

## Pull requests

- Keep changes focused and explain the motivation and testing performed.
- Update tests and user-facing documentation alongside behavior changes.
- Add or update an ADR for a significant architectural decision.
- Keep OpenSpec tasks accurate and validate the change before requesting review.

Use lightweight [Conventional Commits](https://www.conventionalcommits.org/) for commit subjects, such as `docs: clarify build instructions`, `test: verify command startup`, or `ci: validate release configuration`.
Use `!` to mark a breaking change. A commit type does not replace review or release decisions.

## Versioning

FileHook uses [Semantic Versioning](https://semver.org/). No release has
established public behavior or compatibility guarantees.

## Code of conduct

Participation is governed by the [Code of Conduct](./CODE_OF_CONDUCT.md).
