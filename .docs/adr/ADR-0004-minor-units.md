# ADR-0004: Store money in minor units using BIGINT

- Status: Accepted
- Date: 2026-04-23

## Context

Financial amounts must be represented exactly.
Floating-point types can introduce rounding errors and are not acceptable for ledger correctness.

The system must support precise arithmetic and straightforward persistence in PostgreSQL and Go.

## Decision

Store all monetary values as integer minor units using `BIGINT`.

Examples:
- 100 USD cents = 100
- 10.99 USD = 1099
- 0.01 EUR = 1

Currency is stored separately as an ISO-style code.
Application code will expose helpers for formatting and validation.

## Consequences

### Positive

- Exact arithmetic with no floating-point precision errors.
- Simple and efficient storage/indexing.
- Common and defensible fintech practice.

### Negative

- Requires explicit conversion at boundaries (API/UI).
- Minor-unit rules vary by currency and need validation when multi-currency support is added.

## Alternatives considered

### FLOAT / DOUBLE

Rejected because precision errors are unacceptable for ledger data.

### DECIMAL / NUMERIC

Not chosen for MVP because integer minor units are simpler in Go domain code and sufficient for the current scope.
