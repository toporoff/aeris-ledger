# ADR-0003: Use Redis-first idempotency with database uniqueness as a safety net

- Status: Accepted
- Date: 2026-04-23

## Context

Clients may retry transaction requests due to timeouts, network issues, or upstream failures.
In a financial system, retries must not create duplicate postings.

The system needs a practical idempotency design that is fast, easy to reason about, and resilient to partial failures.

## Decision

Require an idempotency key for transaction-creation requests.

Use Redis as the first-line idempotency store for fast request deduplication and response replay.
Also enforce a unique constraint on the transaction `idempotency_key` in PostgreSQL as a final safety barrier.

## Consequences

### Positive

- Fast duplicate detection and replay path.
- Defense in depth: Redis handles the hot path, Postgres protects against duplication if Redis fails or is bypassed.
- Strong interview-ready story around practical fintech correctness.

### Negative

- More moving parts than DB-only idempotency.
- Need to define TTL and replay semantics carefully.
- Redis outages may degrade behavior, though DB uniqueness still protects correctness.

## Alternatives considered

### Database-only idempotency

Rejected for MVP because it is simpler but puts more load on the primary database and provides a weaker replay experience.

### Redis-only idempotency

Rejected because correctness should not depend solely on a cache-like external system.
