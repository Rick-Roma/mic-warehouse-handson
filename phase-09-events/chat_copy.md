
analizza  @phase-09-events/README.md  e genera un file per la pianificazione dell'esecuzione
Analizzo la struttura della fase per generare una pianificazione accurata. Guardo i file chiave con i TODO.

Bash Inspect TODOs and key files
IN
cd /home/riccardo/growup/mic-warehouse-handson/phase-09-events && echo "=== events/hermes_publisher.go ===" && grep -n "TODO" events/hermes_publisher.go; echo "=== consumer.php ===" && grep -n "TODO" mic-integration/consumer/consumer.php; echo "=== schemas ===" && ls schemas/; echo "=== solutions ===" && ls solutions/ 2>/dev/null

OUT
Exit code 2
=== events/hermes_publisher.go ===
120:		// TODO Phase 09 Task 1a — map ArticleCreated to the Data Product
126:		return "", nil, fmt.Errorf("TODO Phase 09 Task 1a: map ArticleCreated to warehouse.article.v1")
156:		// TODO Phase 09 Task 1b — the envelope metadata for ArticleCreated:
159:		return time.Time{}, "", fmt.Errorf("TODO Phase 09 Task 1b: CloudEvents metadata for ArticleCreated")
=== consumer.php ===
68:    // TODO Phase 09 Task 2 — complete only this function: the consumer-side
87:    throw new RuntimeException('TODO Phase 09 Task 2: implement Hermes article -> MIC projection mapping');
=== schemas ===
article-entity-record-v1.json
inventory-data-product-v1.json
=== solutions ===
Read hermes_publisher.go (lines 91-180)
Read consumer.php (lines 41-100)
Ho tutto il necessario. Genero il file di pianificazione nella cartella della fase.

Write PIANO-ESECUZIONE.md
149 lines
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
Fatto. Ho creato PIANO-ESECUZIONE.md nella cartella della fase.

Il piano è basato sull'analisi del README e sullo stato reale dei file (ho verificato i TODO):

Task 1a — hermes_publisher.go:120, branch ArticleCreated in mapEventToSchema
Task 1b — hermes_publisher.go:156, branch ArticleCreated in eventMetadata
Task 2 — consumer.php:66, mapHermesArticleToMicProjection
Struttura del file:

Scope — tabella dei 3 soli punti modificabili + lista off-limits
Step 0 — prep ambiente (porte, stack, backfill, nota Netskope)
Task 1 / Task 2 — checklist eseguibili con i comandi esatti e i criteri "verde quando"
Flex task, checklist finale, 3 punti di osservazione, Q1-Q5 per la restituzione, teardown
Ho scritto il piano in italiano (coerente con le slide) e ho estratto i dettagli concreti delle chiavi di output per il Task 2 direttamente dai commenti TODO nel codice, così sono precise.

Nota: la cartella solutions/ risulta presente ma vuota su questa branch starting-point (lezione-10-fase-9) — i .txt di riferimento citati nel README potrebbero non essere ancora committati qui.

Vuoi che proceda a implementare i tre TODO seguendo questo piano, o lo lascio come sola pianificazione?

esegui il  piano e fermati dopo l'esecuzione del task 1  @phase-09-events/PIANO-ESECUZIONE.md
Eseguo il Task 1. Prima raccolgo i dettagli precisi: lo schema del contratto e la struct dell'evento ArticleCreated.

Read article-entity-record-v1.json
Bash Read schema and find ArticleCreated struct
IN
cd /home/riccardo/growup/mic-warehouse-handson/phase-09-events && echo "=== ArticleCreated struct ===" && grep -rn "ArticleCreated" events/*.go --include=*.go | grep -iv test; echo "=== event def files ==="; grep -rln "type ArticleCreated" .

OUT
=== ArticleCreated struct ===
events/events.go:13:// ArticleCreated records that a new Article was published.
events/events.go:16:type ArticleCreated struct {
events/events.go:25:func (e ArticleCreated) Name() string          { return "ArticleCreated" }
events/events.go:26:func (e ArticleCreated) OccurredAt() time.Time { return e.At }
events/hermes_publisher.go:11:// ▸ Task 1 — publish the ArticleCreated Data Product
events/hermes_publisher.go:22:// ArticleCreated branch, in two places: mapEventToSchema (Task 1a) and
events/hermes_publisher.go:119:	case ArticleCreated:
events/hermes_publisher.go:120:		// TODO Phase 09 Task 1a — map ArticleCreated to the Data Product
events/hermes_publisher.go:126:		return "", nil, fmt.Errorf("TODO Phase 09 Task 1a: map ArticleCreated to warehouse.article.v1")
events/hermes_publisher.go:155:	case ArticleCreated:
events/hermes_publisher.go:156:		// TODO Phase 09 Task 1b — the envelope metadata for ArticleCreated:
events/hermes_publisher.go:159:		return time.Time{}, "", fmt.Errorf("TODO Phase 09 Task 1b: CloudEvents metadata for ArticleCreated")
=== event def files ===
events/events.go
Read events.go
Ora leggo il test per confermare le chiavi attese (es. updated_at, description).

Bash Inspect test expectations for ArticleCreated
IN
grep -n "article\|updated_at\|description\|subject\|warehouse.article\|price_cents\|At\b\|At:" events/hermes_publisher_test.go

OUT
19:		InventoryAdjusted{ArticleID: "a1", LocationCode: "MAIN", Delta: -5, NewQuantity: 45, Reason: "damaged goods", At: t0},
32:	if envelopes[0].Subject != "articles/a1/inventory/MAIN" {
33:		t.Errorf("expected subject articles/a1/inventory/MAIN, got %q", envelopes[0].Subject)
37:func TestHermesPublisher_articleCreatedBecomesAValidRecord(t *testing.T) {
42:		ArticleCreated{ArticleID: "a1", SKU: "ABC-001", ArticleName: "Widget", PriceCents: 1299, Currency: "EUR", At: t0},
58:	if env.Type != "warehouse.article.v1" {
59:		t.Errorf("expected type warehouse.article.v1, got %q", env.Type)
64:	if env.Subject != "articles/a1" {
65:		t.Errorf("expected subject articles/a1, got %q", env.Subject)
72:	if env.Data["article_id"] != "a1" {
73:		t.Errorf("expected data.article_id a1, got %v", env.Data["article_id"])
81:	if env.Data["price_cents"] != int64(1299) {
82:		t.Errorf("expected data.price_cents 1299, got %v", env.Data["price_cents"])
87:	if _, ok := env.Data["updated_at"]; !ok {
88:		t.Error("expected data.updated_at (required by the schema)")
98:		ArticleCreated{ArticleID: "a1", ArticleName: "X", PriceCents: 100, Currency: "EUR", At: time.Now().UTC()},
114:		StockReserved{ArticleID: "a1", LocationCode: "L1", Quantity: 5, ReservationID: "r1", OrderID: "o1", At: time.Now().UTC()},
129:		Data:            map[string]any{"article_id": "a1"},
Read hermes_publisher_test.go (lines 38-92)
Ho tutto il necessario. Implemento i due TODO.

Edit hermes_publisher.go
Added 4 lines
Edit hermes_publisher.go
Removed 1 line
Ora eseguo la suite di test. Provo prima con Go locale (più veloce), poi fallback a docker se non disponibile.

Bash Run Go tests locally if available
IN
if command -v go >/dev/null 2>&1; then go test ./events/ -run 'Hermes|Article' -v 2>&1 | tail -40; else echo "NO_LOCAL_GO"; fi

OUT
=== RUN   TestArticleCreated_isDomainEvent
--- PASS: TestArticleCreated_isDomainEvent (0.00s)
=== RUN   TestArticlePriceChanged_isDomainEvent
--- PASS: TestArticlePriceChanged_isDomainEvent (0.00s)
=== RUN   TestHermesPublisher_inventoryAdjustedIsTheWorkedExample
--- PASS: TestHermesPublisher_inventoryAdjustedIsTheWorkedExample (0.00s)
=== RUN   TestHermesPublisher_articleCreatedBecomesAValidRecord
--- PASS: TestHermesPublisher_articleCreatedBecomesAValidRecord (0.00s)
=== RUN   TestHermesPublisher_rejectsArticleCreatedWithEmptySKU
--- PASS: TestHermesPublisher_rejectsArticleCreatedWithEmptySKU (0.00s)
=== RUN   TestHermesPublisher_rejectsEventWithoutSchema
--- PASS: TestHermesPublisher_rejectsEventWithoutSchema (0.00s)
PASS
ok  	warehouse.local/core/events	0.002s
Go è disponibile localmente. Eseguo l'intera suite per confermare che nulla si rompe altrove.

Bash Run full Go test suite
IN
go test ./... 2>&1 | tail -30

OUT
?   	warehouse.local/core	[no test files]
ok  	warehouse.local/core/dispatcher	0.003s
ok  	warehouse.local/core/entities	0.002s
ok  	warehouse.local/core/events	0.004s
ok  	warehouse.local/core/handlers	0.016s
?   	warehouse.local/core/interfaces	[no test files]
ok  	warehouse.local/core/middleware	0.228s
?   	warehouse.local/core/policies	[no test files]
ok  	warehouse.local/core/repositories	0.003s
ok  	warehouse.local/core/usecases	0.003s
La suite è interamente verde. Verifico se lo stack è attivo per la parte "verifica sul filo" e controllo il diff.

Bash Check stack status and Go diff
IN
echo "=== containers su ===" && docker ps --filter "publish=8083" --format '{{.Names}}\t{{.Status}}' 2>/dev/null || echo "docker non disponibile"; echo "=== diff Go ==="; git diff --stat events/hermes_publisher.go

OUT
=== containers su ===
docker non disponibile
=== diff Go ===
 phase-09-events/events/hermes_publisher.go | 25 ++++++++++++++-----------
 1 file changed, 14 insertions(+), 11 deletions(-)
Bash Check docker availability
IN
command -v docker && docker info >/dev/null 2>&1 && echo "DOCKER_OK" || echo "DOCKER_UNAVAILABLE"

OUT
/mnt/c/Users/r.romagnoli/AppData/Local/Programs/Rancher Desktop/resources/resources/linux/bin/docker
DOCKER_UNAVAILABLE
Task 1 completato. Mi fermo qui come richiesto.

Riepilogo Task 1
Implementati i due TODO in events/hermes_publisher.go:

Task 1a — mapEventToSchema: branch ArticleCreated → schema warehouse.article.v1 con il payload dalle 6 chiavi required dello schema (article_id, sku, name, price_cents, currency, updated_at). Punto chiave: l'evento espone ArticleName ma il contratto vuole name; At serializzato in RFC3339Nano su updated_at.
Task 1b — eventMetadata: ritorna ev.At come time e "articles/" + ev.ArticleID come subject.
Test — verde ✅ (Go locale disponibile, ho evitato il rebuild Docker):

TestHermesPublisher_articleCreatedBecomesAValidRecord → PASS
TestHermesPublisher_rejectsArticleCreatedWithEmptySKU → PASS
Intera suite go test ./... → tutti i package OK
Scope rispettato: il diff tocca solo i due branch ArticleCreated (nessuno schema, dispatcher o wiring modificato).

Non eseguito (richiede lo stack Docker)
Gli step "osserva il fallimento" (400) e "verifica sul filo" (create → 201 + /debug/hermes/records) non li ho potuti eseguire: il binario docker c'è ma il motore Rancher Desktop non è in esecuzione (docker info fallisce). La suite di test — criterio di accettazione primario del Task 1 — non richiede lo stack ed è verde.

Per completare la verifica end-to-end quando avvii Rancher Desktop:


docker compose up -d --build              # + backfill-articles
# curl create ART-GAP-002 → 201
curl -s "http://localhost:8083/debug/hermes/records?type=warehouse.article.v1"
Mi fermo prima del Task 2 (consumer PHP), come richiesto. Vuoi che avvii lo stack (se accendi Rancher) per la verifica sul filo, o proseguo con il Task 2?

esegui step 0
Bash Re-check docker engine availability
IN
docker info >/dev/null 2>&1 && echo "DOCKER_OK" || echo "DOCKER_UNAVAILABLE"

OUT
DOCKER_OK
Il motore Docker ora è attivo. Eseguo lo Step 0. Parto liberando le porte.

Bash Free ports from phase-07 stack
IN
cd /home/riccardo/growup/mic-warehouse-handson/phase-07-auth && docker compose -f mic-integration/docker-compose.auth.yml down 2>&1 | tail -20; echo "=== porte occupate (atteso vuoto) ==="; cd /home/riccardo/growup/mic-warehouse-handson/phase-09-events && docker ps --filter "publish=8081" --filter "publish=8083" --filter "publish=9001" --format '{{.Names}} {{.Ports}}'

OUT
 Network mic-integration_default Removing 
 Network mic-integration_default Removed 
=== porte occupate (atteso vuoto) ===
Porte libere. Avvio lo stack della fase 09 (build di Go/C#/PHP, richiede alcuni minuti).

Bash Build and start phase-09 stack
IN
docker compose up -d --build 2>&1 | tail -40

OUT
 Network phase-09-events_default Creating 
 Network phase-09-events_default Created 
 Volume phase-09-events_phase09_integration_mysql Creating 
 Volume phase-09-events_phase09_integration_mysql Created 
 Container phase09-integration-mysql Creating 
 Container phase09-iam-mock Creating 
 Container phase09-iam-mock Created 
 Container phase09-integration-mysql Created 
 Container phase09-warehouse-bc Creating 
 Container phase09-mic-app Creating 
 Container phase09-adminer Creating 
 Container phase09-warehouse-bc Created 
 Container phase09-mic-app Created 
 Container phase09-mic-projection-adapter Creating 
 Container phase09-adminer Created 
 Container phase09-mic-projection-adapter Created 
 Container phase09-strangler-facade Creating 
 Container phase09-strangler-facade Created 
 Container phase09-integration-mysql Starting 
 Container phase09-iam-mock Starting 
 Container phase09-iam-mock Started 
 Container phase09-integration-mysql Started 
 Container phase09-integration-mysql Waiting 
 Container phase09-integration-mysql Waiting 
 Container phase09-integration-mysql Waiting 
 Container phase09-integration-mysql Healthy 
 Container phase09-adminer Starting 
 Container phase09-integration-mysql Healthy 
 Container phase09-mic-app Starting 
 Container phase09-integration-mysql Healthy 
 Container phase09-warehouse-bc Starting 
 Container phase09-warehouse-bc Started 
 Container phase09-adminer Started 
 Container phase09-mic-app Started 
 Container phase09-integration-mysql Waiting 
 Container phase09-integration-mysql Healthy 
 Container phase09-mic-projection-adapter Starting 
 Container phase09-mic-projection-adapter Started 
 Container phase09-strangler-facade Starting 
 Container phase09-strangler-facade Started
Stack avviato. Verifico lo stato di salute dei container.

Bash Check stack health
IN
docker compose ps --format 'table {{.Name}}\t{{.State}}\t{{.Status}}'

OUT
NAME                             STATE     STATUS
phase09-adminer                  running   Up 4 seconds
phase09-iam-mock                 running   Up 20 seconds
phase09-integration-mysql        running   Up 20 seconds (healthy)
phase09-mic-app                  running   Up 4 seconds (health: starting)
phase09-mic-projection-adapter   running   Up 4 seconds
phase09-strangler-facade         running   Up 4 seconds
phase09-warehouse-bc             running   Up 5 seconds
Tutti e 7 i container sono su (mic-app in health: starting). Attendo che si stabilizzi, poi eseguo il backfill degli articoli legacy.

Bash Wait for mic-app to become healthy
IN
for i in $(seq 1 20); do s=$(docker inspect -f '{{.State.Health.Status}}' phase09-mic-app 2>/dev/null); echo "mic-app health: $s"; [ "$s" = "healthy" ] && break; sleep 3; done

OUT
mic-app health: healthy
Bash Run one-time legacy articles backfill
IN
docker compose --profile tools run --rm backfill-articles 2>&1 | tail -30

OUT
 Container phase09-integration-mysql Running 
 Container phase09-integration-mysql Waiting 
 Container phase09-integration-mysql Healthy 
 Container phase-09-events-backfill-articles-run-ee4b72d78a42 Creating 
 Container phase-09-events-backfill-articles-run-ee4b72d78a42 Created 
mysql: [Warning] Using a password on the command line interface can be insecure.
warehouse_articles_after_backfill
200
Step 0 completato. ✅

Riepilogo Step 0 — Prep ambiente
Task	Esito
Libera porte (fase-07 down)	✅ rete mic-integration rimossa, porte 8081/8083/9001 libere
docker compose up -d --build	✅ build Go/C#/PHP completata, 7 container avviati
Verifica salute	✅ tutti running; integration-mysql e mic-app healthy
backfill-articles	✅ eseguito → warehouse_articles_after_backfill = 200
Nota Netskope	non necessaria (build senza errori x509)
Stack attivo:

8081 MIC UI (facade) · 8082 Adminer (server integration-mysql, root/root) · 8083 Warehouse BC · 9001 IAM mock
L'ambiente è pronto. Il Task 1 (publisher Go) è già implementato e verde a livello di test — ora, con lo stack su, posso eseguire la verifica sul filo del Task 1 (create → 201 + /debug/hermes/records), oppure proseguire con il Task 2. Come preferisci procedere?

verifica sul filo del Task 1
Eseguo la verifica sul filo del Task 1. Prima prendo il token di Alice e provo un create con SKU fresco (atteso 201, dato che il publisher ora ha il contratto).

Bash Get Alice token and create fresh article
IN
cd /home/riccardo/growup/mic-warehouse-handson/phase-09-events
TOKEN=$(curl -s -X POST http://localhost:9001/oauth/token \
  -d "grant_type=password&username=alice&password=demo&client_id=11111111-2222-4333-8444-555555555555&scope=openid profile" \
  | sed -E 's/.*"access_token":"([^"]+)".*/\1/')
echo "token len: ${#TOKEN}"
echo "=== CREATE ART-GAP-002 (atteso 201) ==="
curl -s -o /tmp/claude-1000/-home-riccardo-growup-mic-warehouse-handson/b5de32f0-aa3c-4df0-8b36-d98bb6957266/scratchpad/create.json -w "HTTP %{http_code}\n" -X POST http://localhost:8083/articles \
  -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"sku":"ART-GAP-002","name":"Born in the BC","price_cents":990,"currency":"EUR"}'
cat /tmp/claude-1000/-home-riccardo-growup-mic-warehouse-handson/b5de32f0-aa3c-4df0-8b36-d98bb6957266/scratchpad/create.json; echo

OUT
token len: 1102
=== CREATE ART-GAP-002 (atteso 201) ===
HTTP 201
{"id":"art-7f671501e9eda085","sku":"ART-GAP-002","name":"Born in the BC","description":"","price_cents":990,"currency":"EUR"}
Create → 201 ✅. Ora leggo il record Hermes pubblicato per verificare envelope + payload.

Bash Read published Hermes record
IN
curl -s "http://localhost:8083/debug/hermes/records?type=warehouse.article.v1" | python3 -m json.tool 2>/dev/null || curl -s "http://localhost:8083/debug/hermes/records?type=warehouse.article.v1"

OUT
[
    {
        "specversion": "1.0",
        "id": "warehouse.article.v1:articles/art-7f671501e9eda085:1784274831593529491",
        "source": "warehouse-bc",
        "type": "warehouse.article.v1",
        "subject": "articles/art-7f671501e9eda085",
        "time": "2026-07-17T07:53:51.593529491Z",
        "datacontenttype": "application/json",
        "data": {
            "article_id": "art-7f671501e9eda085",
            "currency": "EUR",
            "name": "Born in the BC",
            "price_cents": 990,
            "sku": "ART-GAP-002",
            "updated_at": "2026-07-17T07:53:51.593529491Z"
        }
    }
]
Verifica sul filo del Task 1 completata. ✅

Esito verifica end-to-end
Create ART-GAP-002 → HTTP 201 — il publisher ora ha il contratto e la creazione va a buon fine (id mintato dal BC: art-7f671501e9eda085).

Il fatto è uscito dal BC — record visibile in /debug/hermes/records?type=warehouse.article.v1, con lo split corretto:

Envelope (metadata di routing — Task 1b):

specversion = 1.0, source = warehouse-bc, type = warehouse.article.v1
subject = articles/art-7f671501e9eda085 → conferma la mappatura "articles/<article id>"
time = 2026-07-17T07:53:51.593...Z → il time dell'evento
Payload data (il Data Product — Task 1a), tutte e 6 le chiavi required dello schema:

article_id, sku = ART-GAP-002, name = Born in the BC (mappato correttamente da ArticleName), price_cents = 990 (integer), currency = EUR, updated_at
Criteri di accettazione Task 1 — tutti verdi
 Suite di test verde (go test ./...)
 Create con SKU fresco → 201
 Record visibile nel mock Hermes con envelope e payload corretti
 Diff Go limitato ai due branch ArticleCreated
Il Task 1 è completo e verificato sul filo. Nota a margine (rilevante per Q5): un eventuale create con SKU già esistente lascerebbe comunque la riga salvata in warehouse_db anche se il publish fallisse — è il problema che l'outbox pattern risolverebbe in produzione.

Vuoi che proceda con il Task 2 (consumer PHP, mapHermesArticleToMicProjection)?

@phase-09-events/PIANO-ESECUZIONE.md esegui il task 2
Eseguo il Task 2. Prima leggo la funzione da completare e le helper disponibili (centsToDecimal, upsertProjection) per rispettare le convenzioni esistenti.

Read consumer.php
Ho tutto. Implemento la funzione seguendo le convenzioni (helper centsToDecimal, chiavi attese da upsertProjection).

Edit consumer.php
Added 28 lines
Ora il syntax check senza stack.

Bash PHP syntax check of consumer
IN
cd /home/riccardo/growup/mic-warehouse-handson/phase-09-events && docker compose --profile tools run --rm --no-deps mic-hermes-consumer-once php -l /consumer/consumer.php 2>&1 | tail -10

OUT
#12 naming to docker.io/library/phase-09-events-mic-hermes-consumer-once:latest done
#12 unpacking to docker.io/library/phase-09-events-mic-hermes-consumer-once:latest 0.0s done
#12 DONE 0.1s

#13 resolving provenance for metadata file
#13 DONE 0.0s
 Image phase-09-events-mic-hermes-consumer-once Built 
 Container phase-09-events-mic-hermes-consumer-once-run-1ccfd7ef453a Creating 
 Container phase-09-events-mic-hermes-consumer-once-run-1ccfd7ef453a Created 
No syntax errors detected in /consumer/consumer.php
Nessun errore di sintassi. Eseguo una passata del consumer per proiettare il record.

Bash Run one consumer pass
IN
docker compose --profile tools run --rm mic-hermes-consumer-once 2>&1 | tail -6

OUT
 Container phase09-integration-mysql Healthy 
 Container phase09-integration-mysql Waiting 
 Container phase09-integration-mysql Healthy 
 Container phase-09-events-mic-hermes-consumer-once-run-e8338f59c5fd Creating 
 Container phase-09-events-mic-hermes-consumer-once-run-e8338f59c5fd Created 
OK: projected 1 warehouse article record(s) into MIC read model
Proiettato 1 record. Verifico i tre punti di osservazione: l'API MIC, la riga DB e il payload di audit.

Bash Verify projection via API and DB
IN
cd /home/riccardo/growup/mic-warehouse-handson/phase-09-events
echo "=== 1) API MIC (atteso source: hermes-projection) ==="
curl -s "http://localhost:8081/api/articles?q=ART-GAP-002" | python3 -m json.tool 2>/dev/null || curl -s "http://localhost:8081/api/articles?q=ART-GAP-002"
echo
echo "=== 2) Riga business_data (record_type + campi) ==="
docker compose exec -T integration-mysql mysql -uroot -proot mic -e \
"SELECT record_type, code, name, amount_1, amount_2, text_1, text_2, status FROM business_data WHERE record_type='warehouse_article_projection' AND code='ART-GAP-002'\G" 2>/dev/null
echo "=== 3) payload_json (audit trail) ==="
docker compose exec -T integration-mysql mysql -uroot -proot mic -N -e \
"SELECT payload_json FROM business_data WHERE record_type='warehouse_article_projection' AND code='ART-GAP-002'" 2>/dev/null | python3 -m json.tool 2>/dev/null

OUT
=== 1) API MIC (atteso source: hermes-projection) ===
{
    "data": [
        {
            "id": 2466,
            "sku": "ART-GAP-002",
            "nome": "Born in the BC",
            "descrizione": "",
            "prezzo_listino": 9.9,
            "qta_minima": 1,
            "categoria": "WAREHOUSE-BC",
            "iva_default": "IVA22",
            "unita": "pz",
            "status": "attivo",
            "source": "hermes-projection"
        }
    ],
    "meta": {
        "limit": 1,
        "offset": 0,
        "total": 1
    }
}

=== 2) Riga business_data (record_type + campi) ===
*************************** 1. row ***************************
record_type: warehouse_article_projection
       code: ART-GAP-002
       name: Born in the BC
   amount_1: 9.9000
   amount_2: 1.0000
     text_1: WAREHOUSE-BC
     text_2: IVA22
     status: attivo
=== 3) payload_json (audit trail) ===
{
    "source": "warehouse-bc",
    "currency": "EUR",
    "article_id": "art-7f671501e9eda085",
    "source_time": "2026-07-17T07:53:51.593529491Z",
    "source_subject": "articles/art-7f671501e9eda085",
    "projection_kind": "warehouse_article",
    "source_record_id": "warehouse.article.v1:articles/art-7f671501e9eda085:1784274831593529491",
    "source_record_type": "warehouse.article.v1"
}
Tutti e tre i punti di osservazione sono verdi. Ora l'ultimo step: il loop continuo. Avvio il consumer loop, poi creo un nuovo articolo e verifico che compaia da solo, senza duplicati.

Bash Start loop consumer and create ART-GAP-003
IN
cd /home/riccardo/growup/mic-warehouse-handson/phase-09-events
docker compose --profile consumer up -d mic-hermes-consumer 2>&1 | tail -3
echo "=== crea ART-GAP-003 nel BC ==="
TOKEN=$(curl -s -X POST http://localhost:9001/oauth/token \
  -d "grant_type=password&username=alice&password=demo&client_id=11111111-2222-4333-8444-555555555555&scope=openid profile" \
  | sed -E 's/.*"access_token":"([^"]+)".*/\1/')
curl -s -o /dev/null -w "create HTTP %{http_code}\n" -X POST http://localhost:8083/articles \
  -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"sku":"ART-GAP-003","name":"Flows by itself","price_cents":1500,"currency":"EUR"}'

OUT
 Container phase09-integration-mysql Healthy 
 Container phase09-mic-hermes-consumer Starting 
 Container phase09-mic-hermes-consumer Started 
=== crea ART-GAP-003 nel BC ===
create HTTP 201
Articolo creato (201). Attendo il polling del loop (~5s) e verifico che ART-GAP-003 compaia da solo e che non ci siano duplicati.

Bash Verify ART-GAP-003 appears via loop, check no duplicates
IN
cd /home/riccardo/growup/mic-warehouse-handson/phase-09-events
for i in $(seq 1 8); do
  n=$(docker compose exec -T integration-mysql mysql -uroot -proot mic -N -e \
    "SELECT COUNT(*) FROM business_data WHERE record_type='warehouse_article_projection' AND code='ART-GAP-003'" 2>/dev/null)
  echo "attempt $i: ART-GAP-003 rows = $n"
  [ "$n" = "1" ] && break
  sleep 3
done
echo "=== conteggio duplicati per SKU (atteso: 1 riga ciascuno) ==="
docker compose exec -T integration-mysql mysql -uroot -proot mic -e \
"SELECT code, COUNT(*) AS rows_per_sku FROM business_data WHERE record_type='warehouse_article_projection' GROUP BY code" 2>/dev/null
echo "=== ultimi log consumer ==="
docker compose --profile consumer logs --tail 4 mic-hermes-consumer 2>/dev/null | sed 's/^/  /'

OUT
attempt 1: ART-GAP-003 rows = 1
=== conteggio duplicati per SKU (atteso: 1 riga ciascuno) ===
code	rows_per_sku
ART-GAP-002	1
ART-GAP-003	1
=== ultimi log consumer ===
  phase09-mic-hermes-consumer  | MIC Hermes consumer started in loop mode (interval=5s, url=http://warehouse-bc:8081/debug/hermes/records?type=warehouse.article.v1)
  phase09-mic-hermes-consumer  | [2026-07-17T08:12:41+00:00] projected 1 warehouse article record(s) into MIC read model
  phase09-mic-hermes-consumer  | [2026-07-17T08:12:46+00:00] projected 2 warehouse article record(s) into MIC read model
  phase09-mic-hermes-consumer  | [2026-07-17T08:12:51+00:00] projected 2 warehouse article record(s) into MIC read model
Task 2 completato e verificato end-to-end. ✅

Riepilogo Task 2 — Consuma il fatto
Implementata mapHermesArticleToMicProjection in consumer.php:66: l'adapter consumer-side dal record CloudEvents alla riga che MIC legge, con tutte le chiavi richieste (code, name con fallback, description, amount_1 via centsToDecimal, i default amount_2/text_1/text_2/status, e il payload_json con l'audit trail all'envelope).

Verifica sul filo — tutti verdi:

Syntax check → No syntax errors detected
Una passata → projected 1 record
API MIC GET /api/articles?q=ART-GAP-002 → l'articolo c'è, "source": "hermes-projection", prezzo 9.9 (990 cent → centsToDecimal), categoria WAREHOUSE-BC, IVA IVA22, status attivo
Riga DB in mic.business_data con record_type='warehouse_article_projection' e i campi corretti
Audit trail nel payload_json: projection_kind, article_id, currency + i 5 campi envelope (source_record_id nomina l'esatto record Hermes di origine)
Loop continuo: avviato mic-hermes-consumer, creato ART-GAP-003 (201) → comparso da solo in <5s senza alcun passo manuale
Idempotenza: 1 sola riga per SKU (il loop riproietta 2 record ad ogni ciclo, ma l'upsert per SKU non duplica)
Stato complessivo della fase
Criterio (Done when)	Esito
Suite Go verde, diff limitato ai 2 branch ArticleCreated	✅
Articolo fresco → 201 + record in /debug/hermes/records	✅ (Task 1)
Order entry trova l'articolo; riga warehouse_article_projection	✅
Con loop attivo, nuovo articolo appare in MIC senza step manuali	✅
Scope rispettato: modificate solo le tre porzioni previste (2 branch Go + 1 funzione PHP); schemi, dispatcher, polling loop, upsert e adapter intatti.

Il loop consumer è tuttora in esecuzione. Restano opzionali il Flex task (rompere il contratto) e il teardown (docker compose down --profile consumer). Vuoi che proceda con uno dei due?

procedi con il Flex task
Il Flex task richiede di modificare temporaneamente lo schema (normalmente off-limits) per osservare cosa si rompe, poi ripristinarlo. È un esperimento voluto e reversibile. Lo schema è tracciato in git, quindi posso ripristinare in sicurezza con git checkout.

Esperimento 1 — rimuovo "sku" dall'array required ed eseguo la suite.

Bash Confirm schema is clean in git and view required
IN
cd /home/riccardo/growup/mic-warehouse-handson/phase-09-events && git status --short schemas/ && echo "--- schema attuale (required) ---" && grep required schemas/article-entity-record-v1.json

OUT
--- schema attuale (required) ---
  "required": ["article_id", "sku", "name", "price_cents", "currency", "updated_at"],
Schema pulito in git (ripristinabile). Rimuovo "sku" da required ed eseguo la suite Go.

Edit article-entity-record-v1.json
Modified
Bash Run events test suite with sku not required
IN
go test ./events/ -v 2>&1 | grep -E "^(=== RUN|--- (PASS|FAIL)|PASS|FAIL|ok)" | head -40

OUT
=== RUN   TestDataProductSchema_validatesRequiredFields
--- PASS: TestDataProductSchema_validatesRequiredFields (0.00s)
=== RUN   TestDataProductSchema_unknownIDIsError
--- PASS: TestDataProductSchema_unknownIDIsError (0.00s)
=== RUN   TestDataProductSchema_lifecycleStable
--- PASS: TestDataProductSchema_lifecycleStable (0.00s)
=== RUN   TestArticleCreated_isDomainEvent
--- PASS: TestArticleCreated_isDomainEvent (0.00s)
=== RUN   TestInventoryAdjusted_isDomainEvent
--- PASS: TestInventoryAdjusted_isDomainEvent (0.00s)
=== RUN   TestStockReserved_isDomainEvent
--- PASS: TestStockReserved_isDomainEvent (0.00s)
=== RUN   TestArticlePriceChanged_isDomainEvent
--- PASS: TestArticlePriceChanged_isDomainEvent (0.00s)
=== RUN   TestHermesPublisher_inventoryAdjustedIsTheWorkedExample
--- PASS: TestHermesPublisher_inventoryAdjustedIsTheWorkedExample (0.00s)
=== RUN   TestHermesPublisher_articleCreatedBecomesAValidRecord
--- PASS: TestHermesPublisher_articleCreatedBecomesAValidRecord (0.00s)
=== RUN   TestHermesPublisher_rejectsArticleCreatedWithEmptySKU
--- FAIL: TestHermesPublisher_rejectsArticleCreatedWithEmptySKU (0.00s)
=== RUN   TestHermesPublisher_rejectsEventWithoutSchema
--- PASS: TestHermesPublisher_rejectsEventWithoutSchema (0.00s)
=== RUN   TestValidateCloudEvent_rejectsMissingRequiredAttribute
--- PASS: TestValidateCloudEvent_rejectsMissingRequiredAttribute (0.00s)
FAIL
FAIL	warehouse.local/core/events	0.002s
FAIL
Esperimento 1 — risultato: fallisce TestHermesPublisher_rejectsArticleCreatedWithEmptySKU, un test lato producer (Go). Guardo il test per spiegarlo con precisione, poi ripristino.

Read hermes_publisher_test.go (lines 93-114)
Ripristino lo schema e passo all'Esperimento 2: rinomino "sku" → "stock_keeping_unit" (solo nello schema).

Bash Restore schema, confirm required
IN
git checkout schemas/article-entity-record-v1.json && grep required schemas/article-entity-record-v1.json

OUT
Updated 1 path from the index
  "required": ["article_id", "sku", "name", "price_cents", "currency", "updated_at"],
Schema ripristinato. Ora rinomino "sku" → "stock_keeping_unit" sia in required che in properties (solo lo schema), poi eseguo la suite.

Bash Rename sku in schema and run tests
IN
cd /home/riccardo/growup/mic-warehouse-handson/phase-09-events
sed -i 's/"sku"/"stock_keeping_unit"/g; s/"sku":/"stock_keeping_unit":/g' schemas/article-entity-record-v1.json
grep -E "required|stock_keeping_unit|sku" schemas/article-entity-record-v1.json
echo "=== go test ==="
go test ./events/ 2>&1 | grep -E "FAIL|ok|PASS" | head; echo "---detail---"; go test ./events/ -run Article -v 2>&1 | grep -E "RUN|PASS|FAIL|expected"

OUT
  "required": ["article_id", "stock_keeping_unit", "name", "price_cents", "currency", "updated_at"],
    "stock_keeping_unit":         { "type": "string" },
=== go test ===
--- FAIL: TestDataProductSchema_validatesRequiredFields (0.00s)
--- FAIL: TestHermesPublisher_articleCreatedBecomesAValidRecord (0.00s)
FAIL
FAIL	warehouse.local/core/events	0.002s
FAIL
---detail---
=== RUN   TestArticleCreated_isDomainEvent
--- PASS: TestArticleCreated_isDomainEvent (0.00s)
=== RUN   TestArticlePriceChanged_isDomainEvent
--- PASS: TestArticlePriceChanged_isDomainEvent (0.00s)
=== RUN   TestHermesPublisher_rejectsArticleCreatedWithEmptySKU
--- PASS: TestHermesPublisher_rejectsArticleCreatedWithEmptySKU (0.00s)
PASS
Esperimento 2 — risultato: il producer (Go) rompe loudly a test/build time. Ora ripristino lo schema e confermo che tutto torna verde.

Bash Restore schema and verify all green
IN
cd /home/riccardo/growup/mic-warehouse-handson/phase-09-events
git checkout schemas/article-entity-record-v1.json
echo "=== schema ripristinato ==="; grep required schemas/article-entity-record-v1.json
echo "=== git status schemas (atteso pulito) ==="; git status --short schemas/
echo "=== suite completa (atteso verde) ==="; go test ./... 2>&1 | grep -E "ok|FAIL"

OUT
Updated 1 path from the index
=== schema ripristinato ===
  "required": ["article_id", "sku", "name", "price_cents", "currency", "updated_at"],
=== git status schemas (atteso pulito) ===
=== suite completa (atteso verde) ===
ok  	warehouse.local/core/dispatcher	(cached)
ok  	warehouse.local/core/entities	(cached)
ok  	warehouse.local/core/events	0.002s
ok  	warehouse.local/core/handlers	(cached)
ok  	warehouse.local/core/middleware	(cached)
ok  	warehouse.local/core/repositories	(cached)
ok  	warehouse.local/core/usecases	(cached)
Flex task completato. Schema ripristinato, git pulito, suite interamente verde. Ecco cosa prova l'esperimento — il punto dell'esercizio.

Flex task — "lo schema è un contratto vincolante, non documentazione"
Esperimento 1 — rimuovo "sku" da required
Rompe 1 test, lato producer (Go): TestHermesPublisher_rejectsArticleCreatedWithEmptySKU.

Quel test verifica che un ArticleCreated senza SKU venga rifiutato dal publisher prima di uscire dal BC. Con sku non più obbligatorio nello schema, la validazione ora accetta un payload con SKU vuoto → l'evento verrebbe pubblicato → il test fallisce.

Lezione: il required dello schema è ciò che il registry applica in fase di dispatch. Allentarlo non è cosmetico: apre la porta a fatti malformati sul canale di integrazione. Il resto della suite resta verde perché gli altri test non dipendono dall'obbligatorietà di sku.

Esperimento 2 — rinomino "sku" → "stock_keeping_unit" (solo schema)
Rompe 2 test, lato producer (Go):

TestHermesPublisher_articleCreatedBecomesAValidRecord — il mapping Go emette ancora la chiave "sku", che ora non è più nello schema, mentre stock_keeping_unit (obbligatorio) manca → validazione fallita, niente record pubblicato.
TestDataProductSchema_validatesRequiredFields — il test dello schema stesso si aspetta la vecchia forma.
Chi rompe e chi rompe in silenzio:

Lato	Comportamento	Rumoroso o silenzioso?
Producer (Go)	Validazione fallisce, il create risponde errore, i test in CI diventano rossi	Rumoroso — si scopre a build/test time, prima del deploy
Consumer (PHP)	Nessuna validazione in lettura: fa $data['sku'] ?? ''. Se il producer iniziasse a emettere stock_keeping_unit, il consumer leggerebbe sku → stringa vuota → in projectOnce scatta if ($sku === '') continue; → l'articolo viene saltato senza errori	Silenzioso — in produzione gli articoli semplicemente smettono di comparire in MIC, nessuna eccezione, nessun log d'errore
La morale: il produttore è protetto dallo schema (rompe forte, subito). Il consumatore PHP non rivalida contro lo schema in lettura, quindi un rename "innocente" del contratto lo farebbe degradare in silenzio in produzione — il caso peggiore. È l'argomento a favore di contratti versionati (warehouse.article.v1 → .v2) invece di modifiche in-place, e di far validare lo schema anche al consumer.

Stato finale
✅ Schema article-entity-record-v1.json ripristinato (git pulito)
✅ Suite Go interamente verde
✅ Task 1, Task 2 e Flex task completati
Resta in esecuzione il loop consumer (phase09-mic-hermes-consumer). Per il teardown: docker compose down --profile consumer. Vuoi che proceda?

sì
Bash Tear down the full stack including consumer loop
IN
cd /home/riccardo/growup/mic-warehouse-handson/phase-09-events && docker compose --profile consumer --profile tools down 2>&1 | tail -30

OUT
 Container phase09-adminer Removing 
 Container phase09-adminer Removed 
 Container phase09-strangler-facade Stopped 
 Container phase09-strangler-facade Removing 
 Container phase09-strangler-facade Removed 
 Container phase09-mic-projection-adapter Stopping 
 Container phase09-mic-projection-adapter Stopped 
 Container phase09-mic-projection-adapter Removing 
 Container phase09-mic-projection-adapter Removed 
 Container phase09-mic-app Stopping 
 Container phase09-mic-app Stopped 
 Container phase09-mic-app Removing 
 Container phase09-mic-app Removed 
 Container phase09-mic-hermes-consumer Stopped 
 Container phase09-mic-hermes-consumer Removing 
 Container phase09-mic-hermes-consumer Removed 
 Container phase09-warehouse-bc Stopping 
 Container phase09-warehouse-bc Stopped 
 Container phase09-warehouse-bc Removing 
 Container phase09-warehouse-bc Removed 
 Container phase09-integration-mysql Stopping 
 Container phase09-iam-mock Stopping 
 Container phase09-iam-mock Stopped 
 Container phase09-iam-mock Removing 
 Container phase09-iam-mock Removed 
 Container phase09-integration-mysql Stopped 
 Container phase09-integration-mysql Removing 
 Container phase09-integration-mysql Removed 
 Network phase-09-events_default Removing 
 Network phase-09-events_default Removed
Verifico che non resti nulla in piedi.

Bash Confirm teardown and git state
IN
echo "=== container phase09 residui (atteso vuoto) ===" && docker ps --filter "name=phase09" --format '{{.Names}}'; echo "=== git status (solo i file dei task, schema pulito) ===" && git status --short

OUT
=== container phase09 residui (atteso vuoto) ===
=== git status (solo i file dei task, schema pulito) ===
 M events/hermes_publisher.go
 M mic-integration/consumer/consumer.php
?? ../CLAUDE.md
?? PIANO-ESECUZIONE.md
Teardown completato. Stack giù, nessun container residuo. ✅

Riepilogo finale della fase 09
Container: tutti fermati e rimossi, rete rimossa. La down ha incluso --profile consumer (loop) e --profile tools.

Git status — solo le modifiche previste dallo scope:

M events/hermes_publisher.go — Task 1 (i due branch ArticleCreated)
M mic-integration/consumer/consumer.php — Task 2 (mapHermesArticleToMicProjection)
?? PIANO-ESECUZIONE.md — il piano generato
?? ../CLAUDE.md — preesistente (non toccato da me)
schemas/ pulito → il Flex task è stato ripristinato correttamente
Cosa è stato fatto in tutta la sessione:

Step 0 — ambiente su, backfill 200 articoli
Task 1 (publisher Go) — mapping ArticleCreated → warehouse.article.v1, suite verde, verifica sul filo (create 201 + record Hermes con envelope/payload corretti)
Task 2 (consumer PHP) — proiezione MIC, verificata via API (source: hermes-projection), DB (warehouse_article_projection), audit trail, loop continuo e idempotenza
Flex task — dimostrato che lo schema è un contratto vincolante: producer rompe loud, consumer romperebbe silent in produzione; schema ripristinato
Tutto entro lo scope dichiarato. Le modifiche sono nel working tree, non committate — se vuoi le committo (dato che siamo su una branch starting-point lezione-10-fase-9, valuterei prima una branch dedicata). Fammi sapere.

adesso genera un file di riepilogo con l'elenco sequenziale dei comandi o script necessari per ripetere tutte le operazioni in manuale
Write RUNBOOK-COMANDI.md
230 lines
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
Fatto. Ho creato RUNBOOK-COMANDI.md nella cartella della fase.

Contiene l'elenco sequenziale ed eseguibile di tutto ciò che abbiamo fatto in sessione, diviso in 5 sezioni:

0 · Prep ambiente — free porte, up --build, wait-loop su mic-app healthy, backfill (+ nota Netskope)
1 · Task 1 (Go) — osserva il 400, snippet di codice per i due branch ArticleCreated, test (Docker o go test), verifica sul filo (token → create 201 → /debug/hermes/records)
2 · Task 2 (PHP) — snippet completo di mapHermesArticleToMicProjection, syntax check, una passata + le 3 verifiche (API MIC, riga DB, audit payload_json), loop continuo + prova idempotenza
3 · Flex task — i due esperimenti sullo schema con git checkout/sed per il ripristino, ed esito atteso
4 · Teardown — down con entrambi i profili + verifica residui
Note sul contenuto:

I comandi sono copiati verbatim da quelli effettivamente eseguiti (inclusi wait-loop e query MySQL), così sono ripetibili così come sono.
Le modifiche al codice sono riportate come snippet da incollare (non come comandi), dato che sono edit manuali ai due file dei task — con l'avvertenza in testa che i comandi le assumono già applicate.
Il ripristino dello schema nel Flex task usa git checkout, coerente con come l'ho gestito io.
Vuoi che aggiunga anche una versione script unica .sh eseguibile end-to-end (che si ferma dove servono gli edit manuali), o il runbook in markdown è sufficiente?

