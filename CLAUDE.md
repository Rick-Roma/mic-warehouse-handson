# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this repo is

A hands-on training lab (Italian-language slides, English code) that walks through extracting a
**Warehouse** Bounded Context out of **MIC** — a legacy PHP invoicing monolith — into a clean **Go**
microservice, applying Strangler Fig, DDD, Clean Architecture, and event-driven integration. It is a
teaching artifact, not a single deployable product: each lesson is a checkpoint, and the point is the
method, not shipping the code.

## Repository shape

The repo is organized as **phase folders**, each a self-contained snapshot of the system at one
checkpoint (it includes everything from prior phases, so a phase folder is meant to be worked on in
isolation — open the agent on the phase folder, not the repo root):

| Folder | Stack | What it is |
|---|---|---|
| `phase-01-monolith/`, `phase-03-skeleton/` | PHP (`php-app/`) + MySQL | The MIC legacy monolith baseline |
| `phase-02-analysis/` | Markdown only | DDD analysis deliverables (event storming, context map, ubiquitous language) — no code |
| `phase-04-db/` … `phase-09-events/` | Go (`warehouse.local/core`) | The Warehouse BC, growing one Clean Architecture concern per phase |

Each phase also carries integration pieces beyond the Go service: `mic-integration/` (PHP consumer,
Go projection adapter, nginx facade), `iam-mock/` (C# IdP), and a `docker-compose.yml` that wires the
whole stack. `docs/adr/` holds the Architecture Decision Records that justify every pattern — read the
relevant ADR before reasoning about *why* something is structured the way it is.

### Branch model

Every phase exists as **two branches**: a starting point (`lezione-N-fase-M`) with TODOs to complete,
and a reference solution (`lezione-N-fase-M-soluzione`). On a starting-point branch, solution files may
also be shipped under a phase's `solutions/` folder as `.txt` — these are checklists to compare against
*after* solving, not sources to copy from.

## Go service architecture (phase-04 onward)

Clean Architecture, single Go module `warehouse.local/core`, dependencies point inward. The layers are
flat packages (deliberately, for didactic visibility — not an `internal/` tree):

```
handlers · middleware · policies · events   (edge adapters: HTTP, auth, OPA, event transport)
                      ↓
                  usecases                    (application workflows; orchestrate + dispatch events)
                      ↓
        interfaces (repository ports)          (ArticleRepository)
                      ↓
              entities                         (Article aggregate root, Money/SKU/InventoryLevel VOs)
```

Load-bearing rules (see ADR-007, ADR-011, ADR-002):

- **`Article` is the aggregate root.** `InventoryLevel` is owned by it and only mutated through
  aggregate behavior. The repository port exposes aggregate-level operations only — no per-VO methods.
- **Aggregates record pending events; they do not publish them.** Use cases dispatch through the
  `dispatcher`/`events` boundary. Handlers call use cases, never repositories directly.
- **Auth, policy (OPA/Rego), events, and observability are edge concerns**, wired outside the domain in
  `main.go`. Inner layers stay free of transport/framework details.
- Repositories come in variants across phases: in-memory (for tests), MySQL adapter, and (phase-04) a
  dual-write decorator against the legacy MIC DB. The dual-write is **retired in phase-09** — the BC
  then writes only its own store and publishes facts as Hermes Data Products (CloudEvents envelope +
  JSON-schema-validated payload from `schemas/`) that a MIC-side PHP consumer projects.

## Running and testing (per phase)

Everything runs in Docker (Rancher Desktop / Docker engine); no local Go/.NET/PHP toolchain needed.
Commands are run **from inside a phase folder**.

```bash
docker compose up -d --build      # start the full integrated stack
docker compose ps                 # check what's healthy
docker compose down               # tear down (add --profile consumer if the loop consumer is running)
```

Tests (Go, via the `test` compose service which runs `go test ./... -v`):

```bash
docker compose run --build --rm test
```

If a Go toolchain is available locally, tests can also run directly inside the phase folder with
`go test ./...` (single package: `go test ./usecases/`; single test: `go test ./usecases/ -run TestName`).

Some phases gate optional services behind compose profiles, e.g. `--profile tools` (one-shot jobs like
`backfill-articles`, syntax checks), `--profile consumer` (the continuous MIC consumer loop). Check the
phase's `docker-compose.yml` and README for the exact service and port map (typically MIC UI, Adminer,
Warehouse BC, and IAM mock on distinct ports; free them from a prior phase before starting).

### Corporate proxy (Netskope)

On `x509: certificate signed by unknown authority` build errors, set `NETSKOPE_CA_BUNDLE` to the
`netskope-cert-bundle.pem` path and append `-f docker-compose.netskope.yml` to build/up commands.

## Working discipline

- **Respect the phase's declared scope.** Each phase README names exactly which files the exercise is
  meant to change (usually a couple of TODO blocks) and marks the rest — dispatcher, schemas, polling
  loops, upserts, the BC wiring — as *given and off limits*. Do not edit given/scaffolding code to make
  something work; if a change seems to require it, that is a signal to reconsider, not to touch it.
- The **phase README is the source of truth** for that lesson's task, run steps, and acceptance
  criteria ("Green when…"). Read it before acting.
