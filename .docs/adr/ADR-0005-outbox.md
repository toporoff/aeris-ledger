# ADR-0005: Prefer transactional outbox over direct Kafka publish

- Status: Accepted
- Date: 2026-04-23

## Context

Committed ledger transactions should emit domain events for downstream consumers.
If the service writes to PostgreSQL and publishes directly to Kafka in the same request path, there is a dual-write risk:

- DB commit succeeds, Kafka publish fails
- Kafka publish succeeds, DB commit fails

The system must preserve correctness first.

## Decision

Use a transactional outbox pattern.

When a ledger transaction is committed, write an outbox record in the same database transaction.
A separate relay process publishes outbox records to Kafka and marks them as sent.

## Consequences

### Positive

- Eliminates DB/Kafka dual-write inconsistency.
- Stronger correctness story for financial events.
- Easier retries and operational visibility.

### Negative

- More implementation complexity than direct publish.
- Requires relay worker and monitoring for outbox lag.
- Events become near-real-time rather than immediate in-process publish.

## Alternatives considered

### Direct Kafka publish in request path

Rejected because correctness is more important than lower implementation complexity.

### Two-phase commit across DB and Kafka

Rejected because it is operationally heavy and not a practical fit for this system.
