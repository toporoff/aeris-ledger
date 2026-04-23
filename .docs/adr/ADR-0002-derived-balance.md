# ADR-0002: Derive balances from ledger entries instead of storing mutable balances

- Status: Accepted
- Date: 2026-04-23

## Context

The ledger must expose current account balances.
There are two main options:

1. Store current balance in the `accounts` table and update it transactionally.
2. Derive balance from immutable ledger entries.

Stored balances improve read performance but introduce a second source of truth.
If the entries and stored balance diverge, the system becomes harder to trust.

## Decision

Treat ledger entries as the source of truth and derive balances from them.

For MVP, balances will be computed from entries with SQL queries and/or views.
If read performance becomes a bottleneck, add projection tables or materialized read models later without changing the source-of-truth model.

## Consequences

### Positive

- Avoids dual-write consistency problems.
- Preserves a single authoritative source of truth.
- Simplifies reconciliation and debugging.

### Negative

- Balance queries are more expensive than reading a denormalized balance column.
- Large ledgers may need read optimization later.

## Alternatives considered

### Store current balance on account rows

Rejected for MVP because the consistency risk is more damaging than the read-performance benefit.

### Maintain balance snapshots only

Deferred.
This may be introduced later as a read optimization, but not as the primary record of truth.
