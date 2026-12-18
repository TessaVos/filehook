# ADR-0001: Use Go

- Status: Accepted
- Date: 2026-12-18

## Context

FileHook must be a lightweight, cross-platform command-line application distributed as a standalone executable.

## Decision

Implement FileHook in Go and prefer its standard library where practical.

## Consequences

Go provides native cross-compilation and a straightforward distribution model.
Contributors use the Go toolchain; platform-specific filesystem behavior must still be tested.
