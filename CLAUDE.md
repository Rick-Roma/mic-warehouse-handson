# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this repository is

A teaching lab (**Lesson 7**) for extracting the **Warehouse** Bounded Context out of **MIC** — a
deliberately ugly legacy PHP invoicing monolith — into a clean Go microservice, using the
**Strangler Fig** pattern. It is not production software: much of the "bad design" is intentional,
and the primary deliverables are analysis artifacts and a hand-built Go domain layer, not features.

The repo is organized as three sequential checkpoints, each a self-contained folder:

- **`phase-01-monolith/`** — the running MIC monolith (PHP + MySQL + Adminer via Docker). You explore it and produce five markdown maps (page map, architecture, repo guide, coupling map, worst-of list).
- **`phase-02-analysis/`** — docs-only DDD analysis (Event Storming, Ubiquitous Language, context mapping, tactical DDD, dependency map). No code, no Docker.
- **`phase-03-skeleton/`** — currently a **copy of the phase-01 monolith** (byte-identical `php-app/`). The task is to extract the Warehouse domain into a *new Go module from scratch*; the reference Go solution lives only on the `lezione-7-soluzione` branch.

`docs/adr/` holds the ADRs that justify the patterns (Strangler Fig, PHP baseline, Go clean
architecture, Event Storming, DDD building blocks). Every prose doc has an `-IT.md` Italian twin;
the plain `.md` is the canonical English version — keep them in sync when editing.

## Working conventions specific to this lab

- **Start scoped to a phase folder.** Open work in `phase-01-monolith/` (or `.../php-app/`) or
  `phase-03-skeleton/`, not the repo root — the phases share port numbers and near-identical code, so
  full-repo context is mostly noise.
- **The `lezione-7` branch (checked out) is the starting point with no solutions.** Solutions live
  on `lezione-7-soluzione`. Don't fabricate or copy solution content into the working branch unless asked.
- **The "antipatterns" are load-bearing.** When touching monolith code, preserve the generic-table
  design rather than "fixing" it — the coupling *is* the lesson. Fixes happen by extraction in later phases, not in place.

## The monolith architecture (phase-01 / phase-03)

A single PHP 8.2 image (nginx + php-fpm via supervisord, see [Dockerfile](phase-01-monolith/Dockerfile)) serving:
`/api/*` → JSON API, `/` → static SPA shell, `/css` `/js` → assets. Entry point
[index.php](phase-01-monolith/php-app/index.php) contains a hand-rolled PSR-style autoloader and
registers every route inline.

Request flow: `index.php` → [Router](phase-01-monolith/php-app/src/Router.php) (tiny regex router,
`:id` params) → a `*Controller` → [Repository](phase-01-monolith/php-app/src/Repository.php) → PDO → MySQL.

**The central design (the anti-pattern to understand before changing anything):**

- **Every business entity** — customers, articles, orders, invoices, warehouses, ~19 `record_type`s —
  lives in **one table, `business_data`**, with generic columns `amount_1..4`, `text_1..5`,
  `date_1..3`, `status`, `payload_json`. All relationships live in **one table,
  `business_relations`** (`source_id`, `target_id`, `relation_type`). See
  [schema.sql](phase-01-monolith/database/schema.sql) — its comments are the authoritative map of
  what each generic column means per type.
- **`Repository`** is a single generic data-access class over those two tables (`findByType`,
  `create`, `update`, relations helpers). It knows nothing about domain meaning.
- **Meaning lives only in the controllers.** [BaseController](phase-01-monolith/php-app/src/Controllers/BaseController.php)
  gives generic CRUD; each concrete controller declares its `record_type` via `type()` and translates
  friendly field names ↔ generic columns via `toDto()` / `fromPayload()`. E.g.
  [ArticleController](phase-01-monolith/php-app/src/Controllers/ArticleController.php): `record_type='articolo'`,
  `code`=SKU, `amount_1`=list price. **This scattering of column semantics across controllers is the
  coupling a Strangler Fig extraction must break** — it's why `ArticleController` is annotated as the
  Warehouse extraction target.
- API responses use an envelope: lists return `{ data, meta }`, single items `{ data }`.
- Domain vocabulary and stored `status` values are **Italian** (`cliente`, `ordine`, `fattura`,
  `bozza`, `confermato`). Keep that language when adding to the monolith.

## The Go target (phase-03, to be built)

There is **no Go code and no test suite in this branch** — the shape is yours to choose. The spec is
the set of invariants in [phase-03-skeleton/README.md](phase-03-skeleton/README.md), not a fixed
structure. Suggested module `warehouse.local/core`, Go 1.22, Echo for a `GET /health` endpoint only.
Build the **domain layer only**: `Article` (aggregate root, price > 0, factory fails loud), `SKU` and
`Money` (value objects, no identity, `^[A-Z0-9-]{3,32}$` / cents ≥ 0 + ISO-4217), `InventoryLevel`
(entity inside Article, `reserved ≤ quantity`), past-tense domain events that are **recorded not
published**, and exactly one `ArticleRepository` port (no `InventoryRepository` — it would break the
aggregate boundary). Domain packages must import no DB driver and no web framework. Persistence, HTTP
handlers, and use cases belong to later lessons — do not build them.

## Commands

All commands are run from inside a phase folder. Everything is containerized (Rancher Desktop / Docker
engine); nothing app-level is installed on the host.

```bash
# --- Monolith (phase-01-monolith/) ---
docker compose up --build            # start mic-app + mysql + adminer
docker compose down                  # stop
docker compose down -v && docker compose up --build   # wipe DB volume and reseed from scratch

# URLs: GUI http://localhost:8088 · Adminer http://localhost:8082 (server=mysql, db=mic, root/root) · MySQL localhost:3306
# Smoke check (needs curl + jq):
curl -s http://localhost:8088/api/dashboard/kpi | jq '.data | keys'
curl -s "http://localhost:8088/api/articles?limit=5" | jq '{first: .data[0], total: .meta.total}'

# --- Go Warehouse (phase-03-skeleton/, once you've built it) ---
docker compose up --build            # boots service on :8081 (+ an unused MySQL, deliberate for phase-04)
curl http://localhost:8081/health    # → {"status":"ok"}
docker compose run --rm test         # run your Go tests in the container
go test ./... -v                     # ...or directly if Go 1.22+ is installed locally
go test ./entities -run TestName     # a single package / test
```

Phases reuse host ports (8088/8082/3306 for phase-01; 8081/3306 for phase-03). **Free ports before
starting another phase**: run `docker compose down` in the other phase folder first. Check with
`docker ps --filter "publish=3306"` (expect no rows).

The MySQL schema and seed load automatically on first container boot from `database/*.sql` mounted
into `/docker-entrypoint-initdb.d/`; changing those files only takes effect after `docker compose down -v`.
