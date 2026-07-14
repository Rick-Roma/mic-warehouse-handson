# CLAUDE.md

Questo file fornisce indicazioni a Claude Code (claude.ai/code) quando lavora con il codice di questo repository.

> Versione inglese (canonica): [`CLAUDE.md`](./CLAUDE.md)

## Cos'è questo repository

Un laboratorio didattico (**Lezione 7**) per estrarre il Bounded Context **Warehouse** da **MIC** — un
monolite PHP di fatturazione legacy volutamente mal progettato — verso un microservizio Go pulito,
usando il pattern **Strangler Fig**. Non è software di produzione: gran parte del "cattivo design" è
intenzionale, e i deliverable principali sono artefatti di analisi e un domain layer Go costruito a
mano, non funzionalità.

Il repo è organizzato in tre checkpoint sequenziali, ognuno una cartella autoconsistente:

- **`phase-01-monolith/`** — il monolite MIC girante (PHP + MySQL + Adminer via Docker). Lo esplori e produci cinque mappe markdown (page map, architettura, guida al repo, coupling map, worst-of list).
- **`phase-02-analysis/`** — analisi DDD solo-documenti (Event Storming, Ubiquitous Language, context mapping, DDD tattico, dependency map). Niente codice, niente Docker.
- **`phase-03-skeleton/`** — attualmente una **copia del monolite di phase-01** (`php-app/` identico byte per byte). Il compito è estrarre il dominio Warehouse in un *nuovo modulo Go da zero*; la soluzione Go di riferimento vive solo sul branch `lezione-7-soluzione`.

`docs/adr/` contiene gli ADR che giustificano i pattern (Strangler Fig, baseline PHP, clean
architecture Go, Event Storming, building block DDD). Ogni documento in prosa ha un gemello
`-IT.md`; il `.md` semplice è la versione inglese canonica — tienili allineati quando modifichi.

## Convenzioni di lavoro specifiche di questo lab

- **Parti dalla cartella della fase.** Apri il lavoro in `phase-01-monolith/` (o `.../php-app/`) o
  `phase-03-skeleton/`, non nella root del repo — le fasi condividono i numeri di porta e codice
  quasi identico, quindi il contesto dell'intero repo è per lo più rumore.
- **Il branch `lezione-7` (attualmente attivo) è il punto di partenza senza soluzioni.** Le soluzioni
  vivono su `lezione-7-soluzione`. Non inventare né copiare contenuti della soluzione nel branch di
  lavoro se non richiesto.
- **Gli "antipattern" sono portanti.** Quando tocchi il codice del monolite, preserva il design a
  tabella generica invece di "sistemarlo" — l'accoppiamento *è* la lezione. Le correzioni avvengono
  per estrazione nelle fasi successive, non sul posto.

## Architettura del monolite (phase-01 / phase-03)

Una singola immagine PHP 8.2 (nginx + php-fpm via supervisord, vedi [Dockerfile](phase-01-monolith/Dockerfile)) che serve:
`/api/*` → API JSON, `/` → shell SPA statica, `/css` `/js` → asset. L'entry point
[index.php](phase-01-monolith/php-app/index.php) contiene un autoloader PSR fatto a mano e registra
tutte le route inline.

Flusso di richiesta: `index.php` → [Router](phase-01-monolith/php-app/src/Router.php) (piccolo router
a regex, parametri `:id`) → un `*Controller` → [Repository](phase-01-monolith/php-app/src/Repository.php) → PDO → MySQL.

**Il design centrale (l'antipattern da capire prima di cambiare qualsiasi cosa):**

- **Ogni entità di business** — clienti, articoli, ordini, fatture, magazzini, ~19 `record_type` —
  vive in **un'unica tabella, `business_data`**, con colonne generiche `amount_1..4`, `text_1..5`,
  `date_1..3`, `status`, `payload_json`. Tutte le relazioni vivono in **un'unica tabella,
  `business_relations`** (`source_id`, `target_id`, `relation_type`). Vedi
  [schema.sql](phase-01-monolith/database/schema.sql) — i suoi commenti sono la mappa autorevole di
  cosa significa ogni colonna generica per ciascun tipo.
- **`Repository`** è un'unica classe generica di accesso ai dati su quelle due tabelle (`findByType`,
  `create`, `update`, helper per le relazioni). Non sa nulla del significato di dominio.
- **Il significato vive solo nei controller.** [BaseController](phase-01-monolith/php-app/src/Controllers/BaseController.php)
  fornisce il CRUD generico; ogni controller concreto dichiara il proprio `record_type` via `type()` e
  traduce i nomi di campo leggibili ↔ colonne generiche via `toDto()` / `fromPayload()`. Es.
  [ArticleController](phase-01-monolith/php-app/src/Controllers/ArticleController.php): `record_type='articolo'`,
  `code`=SKU, `amount_1`=prezzo di listino. **Questa dispersione della semantica delle colonne tra i
  controller è l'accoppiamento che un'estrazione Strangler Fig deve rompere** — per questo
  `ArticleController` è annotato come target di estrazione Warehouse.
- Le risposte API usano un envelope: le liste ritornano `{ data, meta }`, i singoli elementi `{ data }`.
- Il vocabolario di dominio e i valori di `status` memorizzati sono in **italiano** (`cliente`,
  `ordine`, `fattura`, `bozza`, `confermato`). Mantieni questa lingua quando aggiungi al monolite.

## Il target Go (phase-03, da costruire)

In questo branch **non c'è codice Go né una test suite** — la forma è a tua scelta. La spec è
l'insieme di invarianti in [phase-03-skeleton/README.md](phase-03-skeleton/README.md), non una
struttura fissa. Modulo suggerito `warehouse.local/core`, Go 1.22, Echo solo per un endpoint
`GET /health`. Costruisci **solo il domain layer**: `Article` (aggregate root, prezzo > 0, factory che
fallisce forte), `SKU` e `Money` (value object, senza identità, `^[A-Z0-9-]{3,32}$` / cent ≥ 0 +
ISO-4217), `InventoryLevel` (entity dentro Article, `reserved ≤ quantity`), eventi di dominio al
passato che vengono **registrati, non pubblicati**, ed esattamente una porta `ArticleRepository`
(niente `InventoryRepository` — spezzerebbe il confine dell'aggregato). I package di dominio non
devono importare alcun driver DB né alcun framework web. Persistenza, handler HTTP e use case
appartengono alle lezioni successive — non costruirli.

## Comandi

Tutti i comandi si eseguono dall'interno di una cartella di fase. Tutto è containerizzato (Rancher
Desktop / motore Docker); a livello applicativo non si installa nulla sull'host.

```bash
# --- Monolite (phase-01-monolith/) ---
docker compose up --build            # avvia mic-app + mysql + adminer
docker compose down                  # ferma
docker compose down -v && docker compose up --build   # cancella il volume DB e riseeda da zero

# URL: GUI http://localhost:8088 · Adminer http://localhost:8082 (server=mysql, db=mic, root/root) · MySQL localhost:3306
# Smoke check (richiede curl + jq):
curl -s http://localhost:8088/api/dashboard/kpi | jq '.data | keys'
curl -s "http://localhost:8088/api/articles?limit=5" | jq '{first: .data[0], total: .meta.total}'

# --- Warehouse Go (phase-03-skeleton/, una volta costruito) ---
docker compose up --build            # avvia il servizio su :8081 (+ un MySQL inutilizzato, voluto per phase-04)
curl http://localhost:8081/health    # → {"status":"ok"}
docker compose run --rm test         # esegue i tuoi test Go nel container
go test ./... -v                     # ...oppure direttamente se hai Go 1.22+ in locale
go test ./entities -run TestName     # un singolo package / test
```

Le fasi riutilizzano le porte host (8088/8082/3306 per phase-01; 8081/3306 per phase-03). **Libera le
porte prima di avviare un'altra fase**: esegui `docker compose down` nella cartella dell'altra fase.
Verifica con `docker ps --filter "publish=3306"` (attesa: nessuna riga).

Lo schema e il seed MySQL vengono caricati automaticamente al primo avvio del container dai file
`database/*.sql` montati in `/docker-entrypoint-initdb.d/`; modificare quei file ha effetto solo dopo
`docker compose down -v`.
