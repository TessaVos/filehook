# ADR-0003: Keep operation local-first

- Status: Accepted
- Date: 2026-12-18

## Context

FileHook's project scope is local filesystem automation.
The repository has no database, external-service, or telemetry dependencies.

## Decision

The project has no database, external-service, or mandatory-telemetry dependency.

## Consequences

The executable does not need a network service to watch a local directory.
