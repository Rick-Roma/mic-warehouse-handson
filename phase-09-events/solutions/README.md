# Phase 09 — Solutions

>
> ⚠️ **Spoiler warning.** Open this only after your own suite is green (or
> after honestly timing out on a task). Use it as a checklist, not a copy
> source: the value of the phase is writing the two ends of the contract
> yourself.

Reference files:

- [`hermes_publisher.expected.go.txt`](./hermes_publisher.expected.go.txt) — Task 1, full-file replacement for `events/hermes_publisher.go`
- [`consumer_map.expected.php.txt`](./consumer_map.expected.php.txt) — Task 2, paste-equivalent for `mapHermesArticleToMicProjection`

## Task 1 — the publisher side

**TL;DR.** Two switch branches. In `mapEventToSchema`: return
`"warehouse.article.v1"` and a payload with `article_id`, `sku`, `name`,
`price_cents`, `currency`, `updated_at` (RFC3339Nano). In `eventMetadata`:
return the event's `At` and the subject `"articles/" + ArticleID`.

**Reasoning.** The mapping is where the domain's language becomes the
contract's language: the event says `ArticleName` (a Go naming constraint),
the Data Product says `name`; the event carries a `time.Time`, the payload a
serialized timestamp. That translation is the whole job of the boundary, and
it is why the payload is built here and not by marshaling the event struct
directly: the contract must not move when the internal type does. The given
pipeline then enforces the deal: invalid payloads never become records, and
unmapped event types are refused loudly (`StockReserved` proves it in the
suite): nothing leaves the BC without a declared, versioned schema.

**Verification.** Suite green; a fresh create answers `201`; the record in
`/debug/hermes/records` carries your values under `data` and the
`articles/<id>` subject in the envelope.

## Task 2 — the consumer side

**TL;DR.** Read `$record['data']`, build the MIC row: `code` = sku, `name`
falls back to sku, `description` falls back to `''`, `amount_1` through
`centsToDecimal` (never a float), the fixed defaults
(`amount_2=1`, `text_1='WAREHOUSE-BC'`, `text_2='IVA22'`,
`status='attivo'`), and a `payload_json` that preserves `projection_kind`,
`article_id`, `currency` plus the envelope metadata as `source_*` fields.

**Reasoning.** This function is the consumer's anti-corruption layer in
miniature: the Data Product speaks the warehouse's language (cents, ids,
ISO currencies), the projection speaks MIC's (`amount_1` as a decimal,
default VAT class, `attivo`). The consumer owns the translation, so the
producer never needs to know MIC exists. Two details carry weight:
`centsToDecimal` avoids the float trap on money, and `payload_json` keeps
the link back to the exact Hermes record: when a projected row looks wrong,
the audit trail says which fact produced it. The fallbacks (`name` → sku,
`description` → empty) make the projection robust to optional fields
instead of crashing the loop.

**Verification.** One-shot consumer projects the record; order entry finds
the article with `source: hermes-projection`; with the loop consumer up, a
new article appears by itself and repeated polls do not duplicate rows.

## Flex — breaking the contract

Removing `sku` from `required` flips the meaning of the suite: the
"rejects empty SKU" test now fails because the registry ACCEPTS what should
be refused: the producer's safety net is gone, garbage can become records.
The rename is the sharper lesson: the schema and the Go mapping disagree, so
the producer-side validation fails fast and loud. But imagine the rename
shipped with a matching producer: the *consumer* still reads `data['sku']`,
gets null, and silently skips every record. Contract changes are breaking
changes; version the Data Product (`v1` → `v2`) instead of mutating it.

## The restitution questions

**Q1.** The dual-write bought immediate consistency and one-dial rollback
during the cutover, and charged for it forever: the BC's command path
permanently coupled to the legacy schema, a synchronous failure dependency
(legacy DB down = create down), exactly one consumer served, and ambiguous
ownership (two write models pretending to be one). Once the writes are
proven, the insurance is just debt: retire it and publish facts instead.

**Q2.** The envelope (`specversion`, `id`, `source`, `type`, `subject`,
`time`) is for the platform and for any consumer's routing: filter by
`type`, dedupe by `id`, order by `time`, without understanding the payload.
The `data` payload is for the consumer's business logic and is governed by
the schema. The split lets infrastructure evolve independently of contracts.

**Q3.** A fake `'articolo'` row would be a lie about ownership: legacy code
(and people debugging it) could no longer tell master data from derived
data, and cleanup or re-sync would be impossible to target. The labeled
projection says "derived, owned by this consumer, safe to rebuild": that is
what makes it a read model instead of a second write model.

**Q4.** The BC stays fully consistent: articles saved, records published.
MIC lags: the three articles are invisible to order entry until the consumer
returns. On restart the consumer re-reads the records and catches up; the
idempotent upsert makes the replay safe (at-least-once delivery + idempotent
consumer = the standard pair).

**Q5.** Save succeeded, publish refused, caller got an error: the row exists
but the fact never left. Save-then-publish is two operations pretending to
be one, and the failure window between them is real. Production closes it
with the outbox pattern: the event is written in the same transaction as the
row, and a relay publishes it afterwards, retrying until acknowledged.
