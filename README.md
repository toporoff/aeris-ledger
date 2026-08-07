# go-ledger-core

> Deterministic double-entry ledger core for Go.

`go-ledger-core` is an open-source, production-oriented financial ledger core built for applications that need correctness, auditability, and clear extension boundaries.

It provides immutable double-entry journal posting, idempotent transaction handling, append-only auditability, and asynchronous integration events derived from committed ledger state.

> **Status:** pre-1.0, architecture and contracts are still being refined. The current repository includes a reference HTTP service around the core, but the long-term product direction is a reusable ledger kernel with optional modules and integrations layered on top.

## Core Guarantees

- **Balanced double-entry accounting** — every posting must balance; total debits equal total credits.
- **Immutable journal history** — posted journal entries are never updated or deleted.
- **Idempotent command handling** — safe retries are supported without duplicate financial effects.
- **Append-only audit trail** — actions and outcomes are recorded without mutating historical records.
- **Derived balances** — balances are calculated from journal entries; the journal is the source of truth.
- **Asynchronous integration events** — external events are produced from committed state using an outbox-based model.
- **Full observability** — tracing, metrics, structured logs, and health signals are part of the default operating model.

## Non-Goals

`go-ledger-core` is intentionally narrow.

It is **not**:

- a payment gateway or payment orchestration platform
- a bank integration layer for Stripe, SEPA, SWIFT, ACH, or card networks
- an FX engine or cross-currency conversion system
- an AML, KYC, sanctions, or fraud product
- a country-specific tax or compliance engine
- an AI-first workflow framework
- an ERP or accounting user interface

Those concerns may later be implemented as separate modules, services, or companion repositories, but they are not part of the core.

## Architecture Principles

The project is designed around a few hard rules:

1. **The ledger core must remain correct with only Go and PostgreSQL.**
   Redis, Kafka, HTTP, and future modules are adapters — not part of accounting truth.

2. **The journal is the source of truth.**
   Read models, cached balances, and downstream consumers are derived views.

3. **Committed state comes before integration.**
   The system records ledger state first, then publishes integration events asynchronously from an outbox.

4. **Extensions must use contracts, not internal coupling.**
   Future modules should integrate through stable APIs, events, and explicit interfaces — never by writing core tables directly.

5. **Domain language matters.**
   Client requests, journals, entries, audit records, and integration events are related but distinct concepts.

## Logical Architecture

```mermaid
flowchart TB
    Client[Client / Test / Consumer]

    subgraph Service[Reference Service Layer]
        API[HTTP API]
        App[Application Use Cases]
    end

    subgraph Core[Ledger Core]
        Accounts[Accounts]
        Journals[Journals & Journal Entries]
        Posting[Posting & Reversal]
        Audit[Audit Trail]
        Idempotency[Idempotency]
        Events[Domain Events]
        Outbox[Outbox]
    end

    PG[(PostgreSQL)]
    Redis[(Redis)]
    Relay[Outbox Relay]
    Kafka[(Kafka)]
    Obs[OTel / Prometheus / Grafana]
    Future[Future Modules\nRules · Payments · Fraud · AI · Country Packs]

    Client --> API --> App --> Core
    Core --> PG
    App --> Redis
    Core --> Outbox --> PG
    Relay --> Kafka
    Core --> Obs
    Kafka --> Future
```

## Runtime Architecture

```mermaid
flowchart LR
    Client[Client]

    subgraph DockerCompose[Docker Compose]
        API[go-ledger-core API]
        Worker[Outbox Relay Worker]
        PG[(PostgreSQL)]
        Redis[(Redis)]
        Kafka[(Kafka)]
        OTel[OpenTelemetry Collector]
        Prom[Prometheus]
        Grafana[Grafana]
    end

    Client --> API
    API --> PG
    API --> Redis
    API --> OTel
    Worker --> PG
    Worker --> Kafka
    Worker --> OTel
    Prom --> Grafana
    OTel --> Prom
```

## Target Data Model

The target model separates accounting truth from transport and orchestration concerns.

| Table | Purpose |
|---|---|
| `accounts` | Account definitions and classification metadata |
| `journals` | Immutable accounting event headers |
| `journal_entries` | Debit and credit lines belonging to journals |
| `transactions` | Client or application request lifecycle metadata |
| `audit_records` | Append-only operational and business audit history |
| `outbox_events` | Integration events persisted in the same DB transaction as ledger state |
| `organizations` | Optional future tenant boundary |

### Invariants

- Every journal posting must balance.
- Every journal entry amount uses integer minor units.
- Posted entries are immutable.
- Reversals append compensating entries; they do not mutate prior state.
- Integration events may only originate from committed DB state.
- Redis may optimize idempotency handling, but PostgreSQL remains the final correctness backstop.

## API Surface

The repository currently includes a reference HTTP service around the core.

| Method | Path | Description |
|---|---|---|
| `POST` | `/v1/accounts` | Create an account |
| `GET` | `/v1/accounts/:id` | Get account and current derived balance |
| `GET` | `/v1/accounts/:id/entries` | List journal entries for an account |
| `POST` | `/v1/transactions` | Submit an idempotent transaction request |
| `GET` | `/v1/transactions/:id` | Get transaction and related ledger effects |
| `GET` | `/healthz` | Liveness probe |
| `GET` | `/readyz` | Readiness probe |
| `GET` | `/metrics` | Prometheus metrics endpoint |

The HTTP API is a delivery layer, not the long-term product boundary. Future workers, CLIs, modules, and integrations should be able to reuse the same core logic without depending on HTTP semantics.

## Current vs Target Layout

The repository is evolving toward a clearer separation between delivery, domain, and infrastructure layers.

```text
.docs/                 Documentation, ADRs, architecture notes
api/                   Service entry points and transport wiring
app/                   Application orchestration and use cases
business/              Core domain model and business rules
foundation/            Infrastructure adapters and reusable primitives
```

## Event Model

The event model follows a strict separation:

- **Domain events** are internal facts used inside the core.
- **Integration events** are stable, versioned external contracts.
- **Outbox records** are written in the same DB transaction as the journal and audit state.
- **Relay workers** publish integration events asynchronously.
- **Consumers must be idempotent** because delivery is expected to be at-least-once.

This avoids the failure mode where ledger state commits successfully but Kafka publication fails, or vice versa.

## Getting Started

### Prerequisites

- Go 1.26+
- Docker and Docker Compose
- PostgreSQL, Redis, and Kafka via local containers

### Local development

```bash
# Clone
git clone https://github.com/toporoff/go-ledger-core.git
cd go-ledger-core

# Start local infrastructure
make up

# Run migrations
make migrate

# Start the API
make run

# Run tests
make test
```

### Local endpoints

- API: `http://localhost:3000`
- Grafana: `http://localhost:3001`

## Example Flow

A typical transaction flow should look like this:

1. A client submits a transaction request with an idempotency key.
2. The application validates the command and ensures the posting balances.
3. The journal, journal entries, audit record, and outbox event are persisted atomically.
4. The transaction commits.
5. A relay worker publishes the integration event asynchronously.
6. Downstream consumers process the event idempotently.

## ADRs

| ADR | Decision |
|---|---|
| ADR-0001 | Double-entry over single-balance state |
| ADR-0002 | Derived balances as source-of-truth read model strategy |
| ADR-0003 | Redis-assisted idempotency with PostgreSQL backstop |
| ADR-0004 | BIGINT minor units for money |
| ADR-0005 | Transactional outbox for integration events |
| ADR-0006 | Authentication and authorization at the service boundary |
| ADR-0007 | Modular monolith core before extracted services |
| ADR-0008 | Core scope and non-goals |
| ADR-0009 | Domain events vs integration events |
| ADR-0010 | Journals separate from client transaction requests |
| ADR-0011 | Public extension contracts and future module repositories |
| ADR-0012 | Provisional naming strategy |
| ADR-0013 | Tenant boundary decision |

## Roadmap

### Phase 1 — Planning and architecture

- Lock documentation and ADRs
- Finalize core boundaries, event model, and target data model
- Clarify extension strategy and module contracts

### Phase 2 — Ledger kernel

- Implement journals, journal entries, posting, and reversal
- Harden idempotency semantics and invariants
- Add audit persistence and balance queries

### Phase 3 — Integration model

- Implement transactional outbox
- Add relay worker and stable integration event envelopes
- Add replay-safe, idempotent consumer examples

### Phase 4 — Platform readiness

- Publish module contracts
- Add example companion modules
- Expand documentation, examples, CI, and operational runbooks

## Why this project exists

Most finance-related projects either start too high in the stack or mix accounting truth with workflow, infrastructure, or vendor concerns.

`go-ledger-core` takes the opposite approach: keep the accounting kernel small, explicit, and deterministic; push integrations and special cases to the edges; and build future extensibility on contracts rather than coupling.

That makes it a stronger foundation for payment systems, internal finance tools, wallet platforms, reconciliation workflows, and other money-moving applications.

## License

MIT