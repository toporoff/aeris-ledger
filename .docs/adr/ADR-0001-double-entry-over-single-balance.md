# ADR-0001: Use double-entry accounting instead of mutable account balances

- Status: Accepted
- Date: 2026-04-23

## Context

The system is a ledger service intended for financial operations.
It must support auditability, traceability, and correctness under retries, failures, and future product expansion.
A simpler design would store only the current balance per account and update it in place.

However, mutable balances alone do not provide a complete audit trail.
They also make it harder to explain historical state transitions and to detect data corruption.

## Decision

Use a double-entry ledger model.

Every business transaction will create two or more immutable entries.
For each transaction, total debits must equal total credits.
Account balances are derived from entries, not treated as the primary source of truth.

## Consequences

### Positive

- Strong auditability: every balance change can be explained by journal entries.
- Easier reconciliation and debugging.
- Better alignment with real-world fintech and accounting systems.
- Safer foundation for future wallet, fees, reserves, and settlement flows.

### Negative

- More schema and business logic complexity than a mutable balance table.
- Balance reads can be more expensive unless optimized.
- Engineers unfamiliar with accounting need more onboarding.

## Alternatives considered

### Store only mutable balances

Rejected because it is simpler to implement but weak for audit, reconciliation, and historical analysis.

### Event sourcing without explicit double-entry model

Rejected for MVP because event sourcing adds significant conceptual overhead and still does not replace the accounting guarantees of double-entry.
