# Phase 06bis - Solutions

> Spoiler. Open this file only after completing the README parts yourself. The value of the lab is in noticing the two truths before reading the answer.

## Part 1 - The routing decision

**Answer (TL;DR)**

Reference implementation: [`facade_decide.expected.go.txt`](./facade_decide.expected.go.txt) (first block). Any non-GET returns `upstreamMonolith` (not migrated yet); a GET returns `upstreamWarehouseBC` only when the mode is `warehouse-bc`; everything else falls through to the monolith.

**Reasoning**

- The fallthrough is the fail-safe: when `ROUTE_MODE` holds anything unexpected, the safe answer is the legacy system. A router that fails toward the new system turns a typo into an outage.
- With the BC's `READ_MODE` still on `legacy`, routing the read is a **pure traffic migration**: the data source does not change, so the only risk you take is availability, and the facade dial is its rollback.
- The mode is read once at startup and fixed for the process lifetime: one backend per route for everyone at any given moment, moved by a restart. Same dial discipline as Phase 04's read mode.

**Verification**

- Suite green: `docker compose -f mic-integration/docker-compose.strangler.yml --profile test run --rm facade-test`.
- `git diff` touches only `decideUpstream` in `mic-integration/facade/main.go`.
- Runtime: the list flips `monolith` ↔ `warehouse-bc` with `ROUTE_MODE`; with `READ_MODE=legacy` the payloads are identical in both positions.

## Part 3 - The create cutover

**Answer (TL;DR)**

Reference implementation: [`facade_decide.expected.go.txt`](./facade_decide.expected.go.txt) (second block), after removing the `t.Skip` in `TestDecideUpstream_part3CreateCutover`. GET and POST are the migrated subset and follow the dial; every other method stays on the monolith.

**Reasoning**

- Migration proceeds **operation by operation**, and the dial rules change over time: that is why the decision lives in code you own, with tests as the changing specification.
- The facade dial keeps covering writes too: `ROUTE_MODE=legacy` pulls the create back to the monolith, so the rollback lever stays whole.
- Routing the create to the BC means routing it to the **Phase 04 dual-write**: legacy first, then warehouse with the same id. The staleness on creates disappears because both stores now see every new article.

**Verification**

- Whole facade suite green (Part 1 table, Part 3 table, HTTP scope test).
- A create from the MIC UI lands in `mic.business_data` AND `warehouse_db.articles` with the same id (Adminer).
- The legacy row's non-BC fields carry the write-side defaults (`text_1='WAREHOUSE'`, `text_2='IVA22'`, `status='attivo'`): the seam, seen from the write side.

## Q1 - Which URL does the MIC Articoli UI keep calling?

**Answer (TL;DR)**

The UI keeps calling `/api/articles`, as shown in `mic-monolith/php-app/public/js/articles.js`.

**Reasoning**

This stable browser contract is what makes the Strangler move safe: the user keeps using the same MIC screen and the same URL, while your facade decides whether the response comes from the monolith or from the Warehouse BC path.

**Verification**

- Code: `mic-monolith/php-app/public/js/articles.js`, `url: '/api/articles'`.
- Runtime: `curl.exe -i "http://localhost:8081/api/articles?limit=3"` shows `X-Strangler-Route`.

## Q2 - Two dials: what does each one decide?

**Answer (TL;DR)**

`ROUTE_MODE` (facade) decides **who serves the route**: monolith or BC path. `READ_MODE` (BC) decides **which store the BC trusts for reads**: the legacy `mic` DB (via the ACL) or `warehouse_db`.

**Reasoning**

They are independent layers of the same migration: traffic and data. Composing them is what makes the moves safe: you can put the BC in the path without changing the data source (Part 1), and you can change the data source without touching routing (Part 2). Every combination has a meaning, and two of them (`warehouse` reads without migrated writes) are dangerous: that is Q4.

**Verification**

- `/facade/health` reports the facade mode; the BC `/health` reports `read_mode`.
- Flip one dial at a time and watch which of the two things changes: who answers, or what the answer contains.

## Q3 - What exactly did you strangle?

**Answer (TL;DR)**

One operation at a time: the article list read (Part 1), then the article create (Part 3). Not a screen, not a CRUD module.

**Reasoning**

The migrated unit is one route+method with one behavior. That precision keeps every change observable, reversible, and small enough to reason about during an incident. Everything else is not migrated *yet*: updates, deletes, item routes, and all non-article screens keep flowing to the monolith until their turn comes.

**Verification**

- Code: `mic-integration/facade/main.go`, only `/api/articles` consults the decision, and your `decideUpstream` discriminates by method.
- Runtime: DevTools Network while clicking around: list `warehouse-bc`, detail and other screens `monolith`.

## Q4 - Where did your edit go, and why do list and detail disagree?

**Answer (TL;DR)**

Into the legacy `mic` DB only: the update is not migrated, so the monolith wrote it there. The migrated list reads `warehouse_db` (after the `READ_MODE` flip), which no write path feeds; the detail reads the monolith, hence the legacy DB. Two stores, two truths.

**Reasoning**

Every mid-migration state is eventually inconsistent for resources whose reads and writes live on different sides of the cut. The flip made it visible on purpose: reads moved to a store that writes do not reach yet. The cures are exactly the next moves of the migration: migrate the writes (Part 3 for the create; the dual-write keeps both stores fed), or keep reads on the store that all writes still reach (`READ_MODE=legacy`). What is never acceptable is not knowing the gap exists.

**Verification**

- Adminer: the edited value is in `mic.business_data`, not in `warehouse_db.articles`.
- UI: migrated list shows the old value; non-migrated detail shows the new one.

## Q5 - What breaks when `warehouse-bc` is down?

**Answer (TL;DR)**

Every migrated operation (the list; the create too, after Part 3); everything monolith-owned keeps working.

**Reasoning**

Once a route is migrated, the BC is in its path even when the data lives in the legacy DB: you added an availability dependency without a data dependency. The blast radius equals the migrated subset, nothing more: that is the argument for cutting small.

**Verification**

- `docker compose -f mic-integration/docker-compose.strangler.yml stop warehouse-bc` → list `502`, other screens fine.
- Facade logs: the failing upstream is named on every request.

## Q6 - Why did rollback not require touching MIC?

**Answer (TL;DR)**

Because the browser contract never changed: MIC still calls `/api/articles`, and the facade decision is the only thing that moved. `ROUTE_MODE=legacy` + recreate, and the monolith serves the list again, even while the BC is still down.

**Reasoning**

That is the practical value of putting the migration control point between the client and the backends: retreat is one dial move, not a deploy, not a JS change, and it works precisely when the new system is on fire.

**Verification**

- With the BC stopped: `ROUTE_MODE=legacy docker compose -f mic-integration/docker-compose.strangler.yml up -d strangler-facade` → list `200`, `X-Strangler-Route: monolith`.

## Q7 - Why does the dual-write write legacy first?

**Answer (TL;DR)**

Because the legacy store is the system of record: it must never be the one left behind. And concretely, in this lab, **the legacy DB mints the identity**: the article's id is the `business_data` autoincrement, assigned on the legacy insert and then used for the warehouse write, so both stores share the same id.

**Reasoning**

Write order is a correctness decision, not a style choice. Legacy-first means: if the legacy write fails, stop, nothing happened anywhere; if the warehouse write fails, the system of record is still correct and the warehouse can be reconciled later. The id minting makes the ordering tangible: you literally cannot write the warehouse row first, because you do not know its id yet.

**Verification**

- Code: `repositories/dual_write_article_repository.go` (the Phase 04 artifact, now given) and `repositories/legacy_article_repository.go` (`LAST_INSERT_ID` assigned to the aggregate).
- Adminer: same id in both stores after a Part 3 create.

## Q8 - Creates are safe now: can we leave `READ_MODE` on `warehouse`?

**Answer (TL;DR)**

Not yet. Updates (and deletes) still flow monolith → legacy only, so every edit re-opens the gap between the stores. Either migrate those writes too, or move reads back to `legacy` until you do.

**Reasoning**

A migration is finished for a resource only when **every** write path is migrated: until then, the read dial is a data-correctness decision, not a performance knob. This is also the honest answer to "when can we retire the legacy DB": when nothing writes it and nothing reads it: which is a checklist you can now audit route by route on your own facade.

**Verification**

- Repeat the Part 2 experiment after Part 3: an edit still produces the list/detail disagreement while `READ_MODE=warehouse`; a create does not.
