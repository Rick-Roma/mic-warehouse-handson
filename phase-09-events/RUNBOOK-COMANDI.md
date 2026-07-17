# Phase 09 — Runbook comandi (esecuzione manuale)

Elenco sequenziale di tutti i comandi per ripetere l'intera fase a mano.
Eseguire **dalla cartella** `phase-09-events/`. Prerequisito: Rancher Desktop
con motore Docker attivo (`docker info` deve rispondere).

> Le modifiche al codice (Task 1 e Task 2) sono in `events/hermes_publisher.go`
> e `mic-integration/consumer/consumer.php`. Qui sotto i comandi le danno per
> già applicate; le sezioni "Codice" riassumono cosa scrivere.

---

## 0 · Prep ambiente

```bash
# 0.1 libera le porte occupate dalla fase 07
cd ../phase-07-auth && docker compose -f mic-integration/docker-compose.auth.yml down
cd ../phase-09-events

# 0.2 verifica porte libere (atteso: nessuna riga)
docker ps --filter "publish=8081" --filter "publish=8083" --filter "publish=9001"

# 0.3 build + avvio stack (minuti: compila Go/C#/PHP)
docker compose up -d --build

# 0.4 attendi che mic-app sia healthy
for i in $(seq 1 20); do s=$(docker inspect -f '{{.State.Health.Status}}' phase09-mic-app 2>/dev/null); echo "mic-app: $s"; [ "$s" = "healthy" ] && break; sleep 3; done
docker compose ps

# 0.5 backfill articoli legacy (one-time)
docker compose --profile tools run --rm backfill-articles
```

Mappa porte: `8081` MIC UI (facade) · `8082` Adminer (server `integration-mysql`, root/root) · `8083` Warehouse BC · `9001` IAM mock.

> **Netskope**: su errori `x509: certificate signed by unknown authority`,
> esporta `NETSKOPE_CA_BUNDLE=<path>/netskope-cert-bundle.pem` e aggiungi
> `-f docker-compose.netskope.yml` ai comandi `up`/`build`.

---

## 1 · Task 1 — Publisher (Go)

### 1.1 Osserva il fallimento (prima di scrivere il codice)

```bash
# token di Alice
TOKEN=$(curl -s -X POST http://localhost:9001/oauth/token \
  -d "grant_type=password&username=alice&password=demo&client_id=11111111-2222-4333-8444-555555555555&scope=openid profile" \
  | sed -E 's/.*"access_token":"([^"]+)".*/\1/')

# create → atteso 400 (il publisher non ha ancora il contratto)
curl -s -w "\nHTTP %{http_code}\n" -X POST http://localhost:8083/articles \
  -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"sku":"ART-GAP-001","name":"Born in the BC","price_cents":990,"currency":"EUR"}'
```

### 1.2 Codice — `events/hermes_publisher.go` (due branch `ArticleCreated`)

**`mapEventToSchema` (Task 1a):**
```go
case ArticleCreated:
    return "warehouse.article.v1", map[string]any{
        "article_id":  ev.ArticleID,
        "sku":         ev.SKU,
        "name":        ev.ArticleName,   // l'evento dice ArticleName, il contratto "name"
        "price_cents": ev.PriceCents,
        "currency":    ev.Currency,
        "updated_at":  ev.At.Format(time.RFC3339Nano),
    }, nil
```

**`eventMetadata` (Task 1b):**
```go
case ArticleCreated:
    return ev.At, "articles/" + ev.ArticleID, nil
```

### 1.3 Test

```bash
# via Docker (come da README)
docker compose run --build --rm test

# oppure, se hai Go locale (più veloce)
go test ./...
```

### 1.4 Verifica sul filo

```bash
# rebuild del solo BC con il nuovo codice
docker compose up -d --build warehouse-bc

# ri-prendi il token (se scaduto) e crea con SKU fresco → atteso 201
TOKEN=$(curl -s -X POST http://localhost:9001/oauth/token \
  -d "grant_type=password&username=alice&password=demo&client_id=11111111-2222-4333-8444-555555555555&scope=openid profile" \
  | sed -E 's/.*"access_token":"([^"]+)".*/\1/')
curl -s -w "\nHTTP %{http_code}\n" -X POST http://localhost:8083/articles \
  -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"sku":"ART-GAP-002","name":"Born in the BC","price_cents":990,"currency":"EUR"}'

# leggi il fatto pubblicato (envelope + data)
curl -s "http://localhost:8083/debug/hermes/records?type=warehouse.article.v1" | python3 -m json.tool
```

✅ Verde quando: suite verde, create → `201`, record visibile con envelope e payload corretti.

---

## 2 · Task 2 — Consumer (PHP)

### 2.1 Codice — `mic-integration/consumer/consumer.php`

Completare **solo** `mapHermesArticleToMicProjection`:
```php
$data = $record['data'] ?? [];
$sku = trim((string)($data['sku'] ?? ''));
$name = trim((string)($data['name'] ?? ''));
if ($name === '') { $name = $sku; }

return [
    'code'        => $sku,
    'name'        => $name,
    'description' => (string)($data['description'] ?? ''),
    'amount_1'    => centsToDecimal((int)($data['price_cents'] ?? 0)),
    'amount_2'    => 1,
    'text_1'      => 'WAREHOUSE-BC',
    'text_2'      => 'IVA22',
    'status'      => 'attivo',
    'payload_json' => json_encode([
        'projection_kind'    => 'warehouse_article',
        'article_id'         => (string)($data['article_id'] ?? ''),
        'currency'           => (string)($data['currency'] ?? ''),
        'source_record_id'   => (string)($record['id'] ?? ''),
        'source_record_type' => (string)($record['type'] ?? ''),
        'source'             => (string)($record['source'] ?? ''),
        'source_subject'     => (string)($record['subject'] ?? ''),
        'source_time'        => (string)($record['time'] ?? ''),
    ], JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE),
];
```

### 2.2 Syntax check (senza stack)

```bash
docker compose --profile tools run --rm --no-deps mic-hermes-consumer-once php -l /consumer/consumer.php
```

### 2.3 Una passata + verifica

```bash
# proietta i record presenti nel mock Hermes
docker compose --profile tools run --rm mic-hermes-consumer-once

# 1) API MIC → atteso "source": "hermes-projection"
curl -s "http://localhost:8081/api/articles?q=ART-GAP-002" | python3 -m json.tool

# 2) riga proiezione nel DB
docker compose exec -T integration-mysql mysql -uroot -proot mic -e \
"SELECT record_type, code, name, amount_1, text_1, text_2, status FROM business_data WHERE record_type='warehouse_article_projection' AND code='ART-GAP-002'\G"

# 3) audit trail nel payload_json
docker compose exec -T integration-mysql mysql -uroot -proot mic -N -e \
"SELECT payload_json FROM business_data WHERE record_type='warehouse_article_projection' AND code='ART-GAP-002'" | python3 -m json.tool
```

### 2.4 Loop continuo + idempotenza

```bash
# avvia il consumer in loop
docker compose --profile consumer up -d mic-hermes-consumer

# crea un altro articolo nel BC
TOKEN=$(curl -s -X POST http://localhost:9001/oauth/token \
  -d "grant_type=password&username=alice&password=demo&client_id=11111111-2222-4333-8444-555555555555&scope=openid profile" \
  | sed -E 's/.*"access_token":"([^"]+)".*/\1/')
curl -s -w "\nHTTP %{http_code}\n" -X POST http://localhost:8083/articles \
  -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"sku":"ART-GAP-003","name":"Flows by itself","price_cents":1500,"currency":"EUR"}'

# entro ~5s compare da solo; verifica nessun duplicato (1 riga per SKU)
sleep 6
docker compose exec -T integration-mysql mysql -uroot -proot mic -e \
"SELECT code, COUNT(*) AS rows_per_sku FROM business_data WHERE record_type='warehouse_article_projection' GROUP BY code"

# log del loop
docker compose --profile consumer logs --tail 5 mic-hermes-consumer
```

✅ Verde quando: riga proiezione esiste, order entry trova l'articolo, il secondo articolo fluisce col loop attivo, nessun duplicato.

---

## 3 · Flex task — rompi il contratto (schema, reversibile)

> Lo schema è tracciato in git: si ripristina con `git checkout`.

```bash
# --- Esperimento 1: sku non più required ---
# modifica manuale: rimuovi "sku" dall'array "required" in
#   schemas/article-entity-record-v1.json
go test ./events/          # atteso: FAIL TestHermesPublisher_rejectsArticleCreatedWithEmptySKU (lato PRODUCER)
git checkout schemas/article-entity-record-v1.json   # ripristina

# --- Esperimento 2: rename sku -> stock_keeping_unit (solo schema) ---
sed -i 's/"sku"/"stock_keeping_unit"/g' schemas/article-entity-record-v1.json
go test ./events/          # atteso: FAIL su articleCreatedBecomesAValidRecord + validatesRequiredFields (PRODUCER rompe loud)
git checkout schemas/article-entity-record-v1.json   # RIPRISTINA sempre prima della restituzione

# conferma pulizia + suite verde
git status --short schemas/
go test ./...
```

Esito atteso: il **producer** rompe rumorosamente (validazione/test rossi); il
**consumer PHP** romperebbe **in silenzio** in produzione (legge `$data['sku']`,
non rivalida → articoli saltati senza errori). Argomento pro contratti versionati.

---

## 4 · Teardown

```bash
docker compose --profile consumer --profile tools down

# verifica nessun residuo
docker ps --filter "name=phase09" --format '{{.Names}}'
```
