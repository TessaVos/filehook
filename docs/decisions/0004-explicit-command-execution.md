# ADR-0004: Execute configured commands without an implicit shell

- Status: Accepted
- Date: 2026-12-18

## Context

Configured actions may execute with the user's local permissions.
Shell interpretation can turn data into executable syntax and vary between platforms.

## Decision

The project execution policy requires an explicit executable and separate arguments; it prohibits implicit shell invocation.
The current executable does not run actions.

## Consequences

This policy avoids implicit shell expansion but does not replace input validation, least privilege, or other execution safeguards.
