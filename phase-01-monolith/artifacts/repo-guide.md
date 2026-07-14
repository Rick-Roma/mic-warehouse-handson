# Artefatto 3 — Guida alla repo (`repo-guide.md`)

Guida per un nuovo arrivato: cosa contiene ogni file/cartella di primo livello di
`phase-01-monolith/` e dove guardare per capire una cosa.

## Radice `phase-01-monolith/`

| Elemento | Cos'è / cosa fa |
|---|---|
| [Dockerfile](../Dockerfile) | Immagine dell'app: `php:8.2-fpm-alpine` + nginx + supervisor. Installa `pdo_mysql`, scrive la config di supervisord (avvia php-fpm **e** nginx), copia `php-app/` in `/app`. Healthcheck sull'endpoint KPI. |
| [docker-compose.yml](../docker-compose.yml) | Orchestrazione dei 3 servizi: `mic-app` (:8088), `mysql` (:3306, volume `mic_db_data`, init da `database/*.sql`), `adminer` (:8082). |
| [nginx.conf](../nginx.conf) | Reverse proxy interno: asset statici `/css` `/js` diretti, tutto il resto a php-fpm via FastCGI. |
| [openapi.yaml](../openapi.yaml) | Contratto API legacy delle rotte MIC (riferimento del comportamento atteso). |
| [README.md](../README.md) / [README-IT.md](../README-IT.md) | Istruzioni della Phase 01: missione, avvio, i 5 deliverable. EN è canonico, `-IT` è la traduzione. |
| `database/` | Schema e dati di seed (vedi sotto). |
| `php-app/` | Il codice dell'applicazione PHP (vedi sotto). |

## `database/`

| File | Cosa contiene |
|---|---|
| [database/schema.sql](../database/schema.sql) | **La mappa autorevole.** Definisce le sole due tabelle: `business_data` (colonne generiche `amount_1..4`, `text_1..5`, `date_1..3`, `status`, `payload_json`) e `business_relations`. I **commenti** documentano cosa significa ogni colonna per ciascun `record_type` e ogni `relation_type`. Leggilo per primo. |
| [database/seed.sql](../database/seed.sql) | Dati deterministici (~2465 record in `business_data`, ~4185 in `business_relations`). Header in cima. Utile per vedere come è salvato *davvero* un record. Caricato solo al primo boot (o dopo `down -v`). |

## `php-app/` — codice applicativo

| Elemento | Cosa fa |
|---|---|
| [php-app/index.php](../php-app/index.php) | **Front controller.** Autoloader PSR fatto a mano (no Composer), parsing richiesta, serve asset/SPA, e `handleApi()` che **registra inline tutte le rotte** (helper `$crud` per i set CRUD standard). Punto di partenza per capire quali endpoint esistono. |
| [php-app/src/Router.php](../php-app/src/Router.php) | Router minimale a regex. Pattern `/api/foo/:id`; ritorna `[status, body]` o `null` (404). |
| [php-app/src/Database.php](../php-app/src/Database.php) | Wrapper PDO singleton. Legge `DB_*` da env, ritenta la connessione al cold start di MySQL (fino a 30 tentativi). |
| [php-app/src/Repository.php](../php-app/src/Repository.php) | **Unico data-access generico** sulle due tabelle: `findByType`, `findById`, `create`, `update`, `delete` + helper relazioni (`relate`, `targetIdOf`, `relationsFrom/To`) + `rawOne`/`rawAll`. Non conosce alcun significato di dominio. |
| `php-app/src/Models/` | [BusinessData.php](../php-app/src/Models/BusinessData.php) e [BusinessRelation.php](../php-app/src/Models/BusinessRelation.php): envelope tipati ma **generici** (una riga/relazione qualsiasi), con `fromRow()`/`toArray()`. |
| `php-app/src/Controllers/` | **Dove vive il significato di dominio.** Vedi sotto. |
| `php-app/public/` | Frontend: [index.html](../php-app/public/index.html) (shell SPA + sidebar), `css/style.css`, e i moduli `js/` (uno per pagina: `app.js`, `dashboard.js`, `articles.js`, `customers.js`, `orders.js`, `invoices.js`, `magazzino.js`, …). |

### `php-app/src/Controllers/` in dettaglio

[BaseController.php](../php-app/src/Controllers/BaseController.php) fornisce il CRUD JSON generico e
definisce tre punti di override: `type()` (il `record_type`), `toDto()` (riga generica → campi di
dominio) e `fromPayload()` (payload API → colonne generiche). Ogni controller concreto **è** la
definizione dello schema di quel tipo:

| Controller | record_type | Dominio |
|---|---|---|
| [CustomerController](../php-app/src/Controllers/CustomerController.php) | `cliente` | Anagrafiche (+ ordini/fatture del cliente) |
| [SupplierController](../php-app/src/Controllers/SupplierController.php) | `fornitore` | Anagrafiche |
| [AgenteController](../php-app/src/Controllers/AgenteController.php) | `agente` | Anagrafiche/vendite |
| [ArticleController](../php-app/src/Controllers/ArticleController.php) ⭐ | `articolo` | **Catalogo — target Warehouse** |
| [CategoryController](../php-app/src/Controllers/CategoryController.php) | `categoria` | Catalogo |
| [IvaController](../php-app/src/Controllers/IvaController.php) | `aliquota_iva` | Catalogo/fiscale |
| [ListinoController](../php-app/src/Controllers/ListinoController.php) | `listino` / `voce_listino` | Prezzi |
| [ScontoController](../php-app/src/Controllers/ScontoController.php) | `sconto` | Prezzi/vendite |
| [OrderController](../php-app/src/Controllers/OrderController.php) | `ordine` / `riga_ordine` | Vendite (+ ricalcolo totali) |
| [InvoiceController](../php-app/src/Controllers/InvoiceController.php) | `fattura` | Fatturazione (+ invio SDI mock) |
| [NotaCreditoController](../php-app/src/Controllers/NotaCreditoController.php) | `nota_credito` | Fatturazione |
| [PagamentoController](../php-app/src/Controllers/PagamentoController.php) | `pagamento` | Incassi |
| [MagazzinoController](../php-app/src/Controllers/MagazzinoController.php) ⭐ | `magazzino` | **Logistica — target Warehouse (giacenze)** |
| [MovimentoController](../php-app/src/Controllers/MovimentoController.php) | `movimento` | Logistica |
| [UserController](../php-app/src/Controllers/UserController.php) | `utente` | Sistema |
| [AuditController](../php-app/src/Controllers/AuditController.php) | `audit_log` | Sistema |
| [DashboardController](../php-app/src/Controllers/DashboardController.php) | — (aggrega su tutti) | Reporting; **unico controller che non estende `BaseController`** e scrive SQL raw cross-dominio |

> ⭐ = annotato nel codice come **target di estrazione Warehouse** per lo Strangler Fig.

### Dove guardare per…

- **"Quali API esistono?"** → [index.php](../php-app/index.php).
- **"Come sono salvati i dati?"** → [schema.sql](../database/schema.sql) (commenti) + Adminer.
- **"Cosa significa `amount_1` per un articolo?"** → il `toDto()`/`fromPayload()` del controller di quel tipo.
- **"Come si collegano due entità?"** → `business_relations` + le chiamate `relate()`/`rawOne()` nei controller.
