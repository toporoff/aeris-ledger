# ADR-0006: Stub authentication and authorization for MVP

- Status: Accepted
- Date: 2026-04-23

## Context

The current objective is to build a production-grade ledger core as a public showcase project.
Authentication and authorization matter in real systems, but they are not the primary architectural learning goal of this repository.

Adding full auth now would expand scope and slow delivery of the core ledger capabilities.

## Decision

Implement auth as a lightweight stub.

The service will be structured so middleware-based JWT authentication can be added later, but MVP will not implement full user identity, RBAC, or tenant isolation.

## Consequences

### Positive

- Keeps focus on ledger correctness, idempotency, observability, and eventing.
- Reduces scope and shortens time to a credible artifact.
- Leaves a clear extension point for future hardening.

### Negative

- Service is not production-ready from a security perspective.
- Some endpoints may imply trust assumptions that would not be acceptable in a real deployment.

## Alternatives considered

### Full JWT + RBAC in MVP

Rejected because it distracts from the primary purpose of the project.

### No mention of auth at all

Rejected because documenting the omission explicitly is more honest.
