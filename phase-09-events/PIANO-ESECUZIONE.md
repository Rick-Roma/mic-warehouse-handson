# Phase 09 — Piano di esecuzione

Fase: **il dual-write va in pensione, il fatto esce dal BC come evento.**
Obiettivo: scrivi entrambi i lati del contratto (publisher Go + consumer PHP),
lo schema JSON sta in mezzo. Tempo stimato ~45 min.

## Scope — cosa puoi toccare (SOLO questo)

| File | Punto | Task |
|---|---|---|
| `events/hermes_publisher.go` | branch `ArticleCreated` in `mapEventToSchema` (riga ~120) | Task 1a |
| `events/hermes_publisher.go` | branch `ArticleCreated` in `eventMetadata` (riga ~156) | Task 1b |
| `mic-integration/consumer/consumer.php` | funzione `mapHermesArticleToMicProjection` (riga ~66) | Task 2 |

⛔ **Off limits**: `Dispatch`, gli `schemas/*.json`, il polling loop, l'upsert,
l'adapter, il resto del BC. Se serve toccarli → fermati, stai sbagliando approccio.
Il worked example è il branch `InventoryAdjusted`: pattern-match su quello.

---

## Step 0 — Prep ambiente

- [ ] Libera le porte (8081, 8082, 8083, 9001):
  ```bash
  cd ../phase-07-auth && docker compose -f mic-integration/docker-compose.auth.yml down
  cd ../phase-09-events
  docker ps --filter "publish=8081" --filter "publish=8083" --filter "publish=9001"   # atteso: 0 righe
  ```
- [ ] Avvia lo stack (compila Go/C#/PHP, minuti): `docker compose up -d --build`
- [ ] Verifica salute: `docker compose ps` → attesi healthy: `integration-mysql`,
  `iam-mock`, `mic-app`, `warehouse-bc`, `mic-projection-adapter`,
  `strangler-facade`, `adminer`
- [ ] Backfill articoli legacy: `docker compose --profile tools run --rm backfill-articles`
- [ ] (Netskope) su errori x509: esporta `NETSKOPE_CA_BUNDLE` e aggiungi
  `-f docker-compose.netskope.yml` ai comandi build/up

> I test del Task 1 non richiedono lo stack: puoi iniziare mentre builda.

Mappa porte: `8081` MIC UI (facade) · `8082` Adminer (server `integration-mysql`, root/root) · `8083` Warehouse BC · `9001` IAM mock.

---

## Task 1 — Pubblica il fatto (`events/hermes_publisher.go`)

- [ ] **Osserva il fallimento.** Prendi il token di Alice e prova a creare un articolo:
  ```bash
  TOKEN=$(curl -s -X POST http://localhost:9001/oauth/token \
    -d "grant_type=password&username=alice&password=demo&client_id=11111111-2222-4333-8444-555555555555&scope=openid profile" \
    | sed -E 's/.*"access_token":"([^"]+)".*/\1/')

  curl -s -X POST http://localhost:8083/articles \
    -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
    -d '{"sku":"ART-GAP-001","name":"Born in the BC","price_cents":990,"currency":"EUR"}'
  ```
  Atteso: **400**, l'errore nomina il tuo task (nessun contratto per l'evento).

- [ ] **Task 1a** — branch `ArticleCreated` in `mapEventToSchema`:
  - schema id: `"warehouse.article.v1"`
  - payload dalle chiavi richieste di `schemas/article-entity-record-v1.json`
  - ⚠️ attenzione ai nomi: l'evento dice `ArticleName`, il contratto dice altro
- [ ] **Task 1b** — branch `ArticleCreated` in `eventMetadata`:
  - time = il time dell'evento
  - subject = `"articles/<article id>"`
- [ ] **Test** (no stack): `docker compose run --build --rm test` → verde
- [ ] **Verifica sul filo.** Rebuild + create con SKU fresco:
  ```bash
  docker compose up -d --build warehouse-bc
  # ripeti create con ART-GAP-002 → atteso 201
  curl -s "http://localhost:8083/debug/hermes/records?type=warehouse.article.v1"
  ```
  Leggi il record separando envelope (`specversion,id,source,type,subject,time`) da `data` (Data Product).

✅ **Verde quando**: suite verde, create → `201`, record visibile nel mock Hermes con envelope + payload corretti.

---

## Task 2 — Consuma il fatto (`mic-integration/consumer/consumer.php`)

- [ ] Conferma il gap: `http://localhost:8081/` → Ordini → cerca `ART-GAP-002` → nulla.
- [ ] **Completa `mapHermesArticleToMicProjection`** (SOLO quella). Output keys:
  - `code` = `data.sku`
  - `name` = `data.name`, fallback a `data.sku` se vuoto
  - `description` = `data.description`, fallback `''`
  - `amount_1` = `centsToDecimal((int)price_cents)` — stringa decimale, MAI float
  - `amount_2` = `1`, `text_1` = `'WAREHOUSE-BC'`, `text_2` = `'IVA22'`, `status` = `'attivo'`
  - `payload_json` = JSON con `projection_kind='warehouse_article'`, `article_id`,
    `currency` + audit envelope: `source_record_id`, `source_record_type`,
    `source`, `source_subject`, `source_time`
- [ ] **Syntax check** (no stack):
  ```bash
  docker compose --profile tools run --rm --no-deps mic-hermes-consumer-once php -l /consumer/consumer.php
  ```
- [ ] **Una passata**:
  ```bash
  docker compose --profile tools run --rm mic-hermes-consumer-once
  ```
  Verifica: order entry trova l'articolo · `GET http://localhost:8081/api/articles?q=ART-GAP-002`
  mostra `"source": "hermes-projection"` · Adminer: riga in `mic.business_data`
  con `record_type='warehouse_article_projection'`.
- [ ] **Loop continuo**:
  ```bash
  docker compose --profile consumer up -d mic-hermes-consumer
  ```
  Crea un altro articolo nel BC → compare da solo in pochi secondi. Nessuna riga duplicata (upsert idempotente per SKU).

✅ **Verde quando**: riga proiezione esiste, order entry trova l'articolo, un secondo articolo fluisce col consumer attivo.

---

## Flex task — rompi il contratto (salta se in ritardo)

- [ ] Rimuovi `"sku"` da `required` in `schemas/article-entity-record-v1.json` → run suite → quali test rompono, e su quale lato?
- [ ] Ripristina, poi rinomina `"sku"` → `"stock_keeping_unit"` (solo schema) → chi rompe, producer o consumer? Chi romperebbe **silenziosamente** in prod?
- [ ] **Ripristina lo schema prima della restituzione.**

---

## Checklist finale (Done when)

- [ ] `docker compose run --build --rm test` completamente verde; diff Go tocca solo i due branch `ArticleCreated`
- [ ] Articolo fresco → `201` e record in `/debug/hermes/records`
- [ ] Order entry trova l'articolo nato nel BC; riga `record_type='warehouse_article_projection'`
- [ ] Con loop consumer attivo, un nuovo articolo appare in MIC senza step manuali
- [ ] Sai rispondere a Q1-Q5

## Osservazione (3 punti in ordine — il primo punto buio accusa il lato colpevole)

1. `/debug/hermes/records` — il fatto è uscito dal BC?
2. `docker compose --profile consumer logs -f mic-hermes-consumer` — MIC l'ha letto?
3. Adminer su `mic.business_data` — la proiezione è atterrata?

## Domande per la restituzione (Q1-Q5)

- **Q1** Il dual-write teneva MIC consistente: perché ritirarlo? Quali costi nascondeva?
- **Q2** Envelope vs payload: quali campi legge la *piattaforma*, quali la *business logic* del consumer? Perché lo split conta?
- **Q3** Perché `record_type='warehouse_article_projection'` invece di fingere una riga legacy `'articolo'`?
- **Q4** Uccidi il consumer e crea 3 articoli: cosa resta consistente, cosa ritarda, cosa succede al ritorno del consumer?
- **Q5** Il create fallito (Task 1 step 1) ha lasciato una riga in `warehouse_db` (save ok, publish rifiutato): cosa ti dice sul pubblicare eventi dopo il save? (una parola: **outbox**)

---

## Teardown

```bash
docker compose down            # aggiungi --profile consumer se il loop è attivo
```

> Soluzioni di riferimento in `solutions/` — aprile **solo dopo** il tuo verde, come checklist non come sorgente da copiare.
