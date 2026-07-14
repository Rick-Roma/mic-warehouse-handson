# Artefatto 2 — Diagramma architetturale (`architecture.md`)

## Componenti in esecuzione

`docker compose up --build` avvia **tre container** (vedi [docker-compose.yml](../docker-compose.yml)):

| Container | Immagine | Porta host → container | Ruolo |
|---|---|---|---|
| `mic-app` | build da [Dockerfile](../Dockerfile) (PHP 8.2-fpm-alpine) | `8088 → 80` | Il monolite: **nginx + php-fpm** nello stesso container, orchestrati da **supervisord**. Serve API JSON, shell SPA e asset statici. |
| `mic-mysql` | `mysql:8.0` | `3306 → 3306` | Database. Schema + seed caricati **al primo boot** da `./database/*.sql` montati in `/docker-entrypoint-initdb.d/`. Dati persistiti nel volume `mic_db_data`. |
| `mic-adminer` | `adminer:latest` | `8082 → 8080` | Browser web del DB (server `mysql`, db `mic`, `root`/`root`). Strumento di ispezione, non parte dell'app. |

`mic-app` e `adminer` dipendono da `mysql` con `condition: service_healthy` (healthcheck via
`mysqladmin ping`). Credenziali DB passate a `mic-app` via variabili d'ambiente
(`DB_HOST=mysql`, `DB_USER/DB_PASS=root`).

## Dentro il container `mic-app`

```
              :80
   ┌───────────────────────────────────────────────┐
   │ supervisord                                     │
   │   ├── nginx  (worker, :80)                      │
   │   │     /css /js /favicon → file statici        │
   │   │     tutto il resto    → fastcgi :9000       │
   │   └── php-fpm (:9000)  →  /app/index.php         │
   └───────────────────────────────────────────────┘
```

- **nginx** ([nginx.conf](../nginx.conf)): serve direttamente `/css/` e `/js/`; ogni altra richiesta
  passa a `/index.php` via FastCGI (`try_files $uri /index.php?$query_string`).
- **php-fpm**: esegue il front controller unico [index.php](../php-app/index.php), che ha un
  **autoloader PSR fatto a mano** (niente Composer) e registra **tutte le rotte inline**.

## Flusso di una richiesta (dal browser al DB e ritorno)

Esempio: `GET /api/articles?limit=5`

```
Browser (SPA, hash router #/articles, fetch)
   │  HTTP GET /api/articles?limit=5
   ▼
nginx (:80)  ──fastcgi──▶  php-fpm (:9000)
   ▼
index.php  (autoloader + handleApi)
   │  costruisce Router, registra tutte le rotte, dispatch()
   ▼
Router.php  (match regex della rotta :id) 
   ▼
ArticleController::index()   (estende BaseController)
   │  legge $_GET (q/limit/offset/status/order/dir)
   ▼
BaseController::index() → Repository::findByType('articolo', …)
   ▼
Repository.php  ──PDO──▶  MySQL: SELECT * FROM business_data WHERE record_type='articolo' …
   ▼
righe → BusinessData::fromRow()  (envelope generico)
   ▼
ArticleController::toDto()  ← QUI le colonne generiche (code, amount_1, text_1…)
   │                           diventano campi di dominio (sku, prezzo_listino, categoria…)
   ▼
{ data:[…], meta:{ total, limit, offset } }  → json_encode → nginx → Browser
```

Il **percorso di scrittura** è simmetrico: `POST/PUT` → `BaseController::create/update` →
`fromPayload()` (nome amichevole → colonna generica) → `Repository::create/update` → PDO →
`business_data`. I controller "relazionali" (Order, Invoice, Movimento, Listino) fanno in più una o
più `Repository::relate()` su `business_relations`.

```mermaid
flowchart LR
    B[Browser / SPA] -->|HTTP :8088| N[nginx]
    N -->|/css /js| S[File statici public/]
    N -->|FastCGI :9000| P[php-fpm: index.php]
    P --> R[Router]
    R --> C["*Controller (toDto / fromPayload)"]
    C --> RE[Repository]
    RE -->|PDO :3306| M[(MySQL: business_data + business_relations)]
    M --> RE --> C --> P --> N --> B
    ADM[Adminer :8082] -.->|ispezione| M
```

## Punti chiave architetturali

- **Container unico app** (nginx+fpm insieme): semplice per la didattica, ma niente separazione dei
  processi/scalabilità indipendente.
- **Nessun layer applicativo/dominio**: `index.php → Router → Controller → Repository → PDO`. La
  logica di business e il significato dei dati vivono **solo nei controller** (`toDto`/`fromPayload`).
- **Un solo Repository generico** su due tabelle generiche: il collo di bottiglia e la fonte
  dell'accoppiamento — vedi [coupling-map.md](coupling-map.md).
- **Stato**: tutto in MySQL; nessuna cache, coda o servizio esterno reale (l'invio SDI è mockato).
