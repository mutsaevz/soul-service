# ADR 0001: Modular Monolith

## Status

Accepted.

## Decision

SOUL is implemented as a modular monolith in one Go application.

## Reason

The project does not justify microservices. A modular monolith reduces operational complexity while preserving module boundaries for later changes.

## Consequences

- Modules communicate through explicit services and interfaces.
- PostgreSQL remains the source of truth.
- Redis is only a cache or acceleration layer.
