# ADR-0002: Use YAML workflow configuration

- Status: Accepted
- Date: 2026-12-18

## Context

Users need a human-editable way to describe local automation workflows.

## Decision

The project requirements designate YAML as the workflow configuration format.
`filehook run <config-file>` loads a YAML configuration that defines one watcher.

## Consequences

Configuration is approachable and easy to review.
The `watcher-configuration` OpenSpec capability defines the supported keys and validation rules.
