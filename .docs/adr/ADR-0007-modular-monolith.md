# ADR-0007: Build the ledger MVP as a modular monolith

- Status: Accepted
- Date: 2026-04-23

## Context

The long-term ecosystem may include a separate wallet service that depends on the ledger.
A tempting option is to split services and repositories immediately.

However, early service decomposition would introduce distributed systems complexity before there is scale, team separation, or independent deployment pressure.

## Decision

Build the ledger MVP as a single deployable service with strict internal modular boundaries.

Use package boundaries to separate app, business, and foundation layers.
A future wallet service may be built as a separate repository that integrates with this ledger over an explicit API.

## Consequences

### Positive

- Faster delivery of a complete, credible artifact.
- Preserves ACID transaction boundaries inside the ledger.
- Easier local development, testing, and CI.
- Still creates a clean extraction path for future services.

### Negative

- Does not demonstrate distributed coordination patterns inside this repository.
- Future extraction work will still be required if the domain expands.

## Alternatives considered

### Split into ledger and wallet services immediately

Rejected because the operational and consistency overhead is not justified at MVP stage.

### Single package / tightly coupled codebase

Rejected because internal modular boundaries are still necessary for maintainability and future extraction.
