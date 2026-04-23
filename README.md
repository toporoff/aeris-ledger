# Aeris

> Double-entry ledger engine with idempotent transactions, event streaming, and full observability — Go & PostgreSQL

Aeris is a production-grade double-entry ledger service built as a platform primitive for money movement. Every financial operation is recorded as an immutable journal entry — debits always equal credits, every transaction is traceable, and the audit trail is never mutated.

***

## What It Does

- **Double-entry accounting** — every transaction produces two or more immutable ledger entries; the books always balance
- **Idempotent transactions** — Redis-backed idempotency keys guarantee safe retries with no duplicate postings
- **Event streaming** — committed transactions are published to Kafka for downstream consumers
- **Full observability** — distributed traces (OpenTelemetry), metrics (Prometheus), and dashboards (Grafana) out of the box

## What It Does Not Do

- No payment network integrations (Stripe, SWIFT, SEPA)
- No FX / multi-currency conversion
- No fraud or compliance engine
- No auth (JWT middleware stub — see [ADR-0006](.docs/adr/ADR-0006-auth-stub.md))

***

## Architecture

```mermaid
graph TD
    Client([Client / Test Suite])

    subgraph Docker Compose
        API[Aeris API\nGo · Chi Router]
        PG[(PostgreSQL\nLedger Store)]
        Redis[(Redis\nIdempotency Keys)]
        Kafka[Kafka\nEvent Bus]
        OTEL[OpenTelemetry\nCollector]
        Prometheus[Prometheus]
        Grafana[Grafana]
    end

    Client -->|REST / JSON| API
    API -->|pgx · ACID transactions| PG
    API -->|idempotency key GET/SET| Redis
    API -->|transaction.committed| Kafka
    API -->|OTLP gRPC| OTEL
    OTEL --> Prometheus
    Prometheus --> Grafana
```

***

## Data Model

Aeris uses a classic double-entry schema. Balances are derived — never stored — ensuring the ledger is always internally consistent.

```
accounts          transactions          entries
─────────         ────────────          ───────
id (uuid)         id (uuid)             id (uuid)
name              idempotency_key       transaction_id  →  transactions.id
currency          description           account_id      →  accounts.id
type              status                direction       (debit | credit)
metadata          metadata              amount          (bigint, minor units)
created_at        created_at            currency
updated_at                              created_at
```

**Key guarantees:**
- `amount` stored as `BIGINT` in minor units (cents) — no floating-point rounding errors
- `entries` are append-only — voiding a transaction inserts a reversal pair, never mutates rows
- `idempotency_key` carries a `UNIQUE` constraint at the DB level as a safety net behind Redis

***

## API Surface

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/v1/accounts` | Create an account |
| `GET` | `/v1/accounts/:id` | Get account + current balance |
| `GET` | `/v1/accounts/:id/entries` | Paginated ledger entries |
| `POST` | `/v1/transactions` | Execute a double-entry transaction (idempotent) |
| `GET` | `/v1/transactions/:id` | Get transaction + entries |
| `GET` | `/healthz` | Liveness probe |
| `GET` | `/readyz` | Readiness probe (DB + Redis + Kafka) |
| `GET` | `/metrics` | Prometheus scrape endpoint |

Idempotency: `POST /v1/transactions` requires an `Idempotency-Key: <uuid>` header.

***

## Project Layout

Follows the [Ardan Labs service](https://github.com/ardanlabs/service) pattern — strict layering with a one-way dependency rule:

```
.docs/adr/  → Architecture Decision Records
.infra/      → Docker, Compose, Kubernetes manifests
api/        → service entry points (binaries)
app/        → HTTP handlers, request/response models, middleware
business/   → pure domain logic, Storer interfaces, DB stores
foundation/ → reusable infra primitives (logger, web, otel)
```

`foundation` never imports `business`. `business` never imports `app`. The boundary is enforced by Go package rules.

***

## Getting Started

### Prerequisites

- Go 1.23+
- Docker & Docker Compose

### Run locally

```bash
# Clone
git clone https://github.com/yourhandle/aeris.git && cd aeris

# Start all dependencies (Postgres, Redis, Kafka, OTel, Prometheus, Grafana)
make up

# Run database migrations
make migrate

# Start the API
make run

# Run tests
make test
```

The API will be available at `http://localhost:3000`.
Grafana dashboard at `http://localhost:3001` (admin / admin).

### Quick smoke test

```bash
# Create a funding pool account (system account)
curl -s -X POST http://localhost:3000/v1/accounts \
  -H "Content-Type: application/json" \
  -d '{"name":"funding-pool","currency":"USD","type":"liability"}' | jq

# Create a user account
curl -s -X POST http://localhost:3000/v1/accounts \
  -H "Content-Type: application/json" \
  -d '{"name":"alice","currency":"USD","type":"asset"}' | jq

# Top up Alice (debit alice, credit funding-pool)
curl -s -X POST http://localhost:3000/v1/transactions \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: $(uuidgen)" \
  -d '{
    "description": "Top-up from bank transfer",
    "entries": [
      {"account_id": "<funding-pool-id>", "direction": "credit", "amount": 10000, "currency": "USD"},
      {"account_id": "<alice-id>",        "direction": "debit",  "amount": 10000, "currency": "USD"}
    ]
  }' | jq
```

***

## Architecture Decision Records

| ADR | Decision |
|-----|----------|
| [ADR-0001](.docs/adr/ADR-0001-double-entry-over-single-balance.md) | Double-entry over single-balance |
| [ADR-0002](.docs/adr/ADR-0002-derived-balance.md) | Derived balance vs. materialised view |
| [ADR-0003](.docs/adr/ADR-0003-idempotency.md) | Redis-first idempotency with DB fallback |
| [ADR-0004](.docs/adr/ADR-0004-minor-units.md) | BIGINT minor units for money |
| [ADR-0005](.docs/adr/ADR-0005-outbox.md) | Direct Kafka produce vs. transactional outbox |
| [ADR-0006](.docs/adr/ADR-0006-auth-stub.md) | Auth stubbed with JWT middleware |
| [ADR-0007](.docs/adr/ADR-0007-modular-monolith.md) | Modular monolith over microservices |

***

## Tech Stack

| Concern | Choice |
|---------|--------|
| Language | Go 1.23 |
| HTTP router | Chi |
| Database | PostgreSQL 16 + pgx v5 |
| Migrations | golang-migrate |
| Idempotency store | Redis 7 |
| Event streaming | Kafka (Confluent) |
| Tracing | OpenTelemetry → OTLP Collector |
| Metrics | Prometheus + Grafana |
| Config | ardanlabs/conf/v3 |
| Testing | testify + dockertest |
| CI/CD | GitHub Actions |
| Containerisation | Docker Compose (local) · Kubernetes (prod) |

***

## Roadmap

- [x] Project scaffold and layout
- [ ] DB schema and migrations
- [ ] Account and transaction business logic
- [ ] Idempotency (Redis + DB fallback)
- [ ] Kafka event producer
- [ ] OpenTelemetry traces and Prometheus metrics
- [ ] Grafana dashboard
- [ ] GitHub Actions CI pipeline
- [ ] Kubernetes manifests
- [ ] ADRs

***

## Related Projects

**[aeris-wallet](https://github.com/toporoff/aeris-wallet)** *(coming soon)* — a wallet service built on top of Aeris. Demonstrates saga-based distributed transactions and eventual consistency patterns across two independent services.

***

## License

MIT
