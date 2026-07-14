# Design decisions — Warehouse domain layer (CP3)

Le scelte non ovvie dietro questo skeleton Go. Per ognuna: **decisione**, **regola/confine che
protegge**, **alternativa scartata**, **allineamento alla clean architecture** decisa in CP2.

Modulo: `warehouse.local/core` (Go 1.22). Layout: `entities/` (dominio), `events/` (fatti),
`interfaces/` (porte), `main.go` (solo `GET /health` su :8081).

---

### 1. `Article` è l'unico aggregate root

- **Decisione.** Un solo aggregato, `Article`, è l'unico punto di ingresso; `InventoryLevel` vive
  dentro di esso e non è mai caricato/mutato dall'esterno.
- **Protegge.** L'invariante trasversale `reserved ≤ quantity` (e `quantity/reserved ≥ 0`): con un
  solo confine transazionale non esistono percorsi che aggirino il controllo.
- **Scartata.** Tre aggregati separati (Article, StockReservation, StockMovement) emersi
  dall'Event Storming (canvas §Step 4). Per il budget CP3 le prenotazioni sono un contatore
  `Reserved`, e il ledger dei movimenti resta nel monolite PHP (fuori BC).
- **Clean arch.** Il dominio è il cuore stabile; nessun caller parla con entità interne.

### 2. `SKU` e `Money` sono value object senza identità

- **Decisione.** Struct comparabili con campi non esportati, uguaglianza per valore, costruite da
  factory `NewSKU`/`NewMoney` che **falliscono forte**; immutabili (si sostituiscono).
- **Protegge.** Validità *by construction* (SKU `^[A-Z0-9-]{3,32}$`; Money cents ≥ 0 + valuta 3
  lettere): un'istanza che esiste è già valida, niente controlli sparsi ai call-site.
- **Scartata.** `SKU`/`Money` come `string`/`int` nudi (permetterebbero valori invalidi) o con un
  `ID` (li trasformerebbe in entity — segnale di code review secondo ADR-011).
- **Clean arch.** Tipi di dominio puri, zero dipendenze.

### 3. La regola "prezzo > 0" vive sull'aggregato, non su `Money`

- **Decisione.** `Money(0,"EUR")` è valido; è `Article` (factory e `ChangePrice`) a rifiutare
  prezzo ≤ 0.
- **Protegge.** La separazione *esprimibile* (Money: zero è un importo legittimo) vs *accettabile in
  questo contesto* (un articolo a prezzo zero non è valido nel nostro dominio).
- **Scartata.** Mettere `> 0` dentro `Money`: romperebbe il VO per ogni altro uso (sconti, saldi).
- **Clean arch.** L'invariante di business sta dove è vera, cioè sull'aggregato.

### 4. `ChangePrice` mantiene la valuta e *registra* un fatto

- **Decisione.** `ChangePrice` rifiuta il cambio di valuta e registra `ArticlePriceChanged`; non
  pubblica nulla.
- **Protegge.** L'invariante "la valuta non cambia dopo la costruzione" (il cambio valuta è un
  flusso di migrazione separato) e il pattern *record-not-publish*.
- **Scartata.** Un `ChangePrice` che accetta qualsiasi `Money` (perderebbe l'invariante) o che
  pubblica/serializza l'evento subito (accoppierebbe il dominio al trasporto).
- **Clean arch.** Il dominio resta privo di side effect oltre il mutare sé stesso.

### 5. Nessun `InventoryRepository`: una sola porta `ArticleRepository`

- **Decisione.** Un'unica porta con sole operazioni a livello aggregato (`Save` idempotente +
  `FindByID/List/Delete`). `InventoryLevel` non ha porta.
- **Protegge.** Il confine dell'aggregato: un `InventoryRepository` permetterebbe di persistere/
  caricare un livello fuori dal root e bypassare `reserved ≤ quantity` (ADR-011: *"i repository
  caricano e salvano solo aggregati"*).
- **Scartata.** `InventoryRepository.Save/FindByID` "per query più economiche": le letture
  ottimizzate si fanno con read-model/proiezioni, non spezzando l'aggregato.
- **Clean arch.** La porta è un'interfaccia nel layer interno; l'implementazione (MySQL +
  decorator dual-write) arriva in CP4 e dipende *verso* il dominio, mai il contrario.

### 6. Gli eventi sono *registrati*, non pubblicati

- **Decisione.** L'aggregato accumula i fatti in `pending`; `PullPendingEvents()` li drena.
  `events/` porta payload primitivi e **non importa** `entities/`.
- **Protegge.** Consistenza dell'aggregato (nessun effetto esterno durante la mutazione) e assenza
  di cicli di import (direzione `entities → events`). La pubblicazione è responsabilità di CP5.
- **Scartata.** Aggregato che pubblica su un bus / serializza JSON qui: accoppierebbe il dominio
  all'infrastruttura di messaging.
- **Clean arch.** Il dominio dichiara *cosa* è successo; un layer esterno decide *come* propagarlo.

### 7. `main.go` è l'unico punto che conosce il web framework

- **Decisione.** Echo è usato **solo** in `main.go` per `GET /health` → `{"status":"ok"}` su :8081
  (come suggerito dal README). I package `entities/`/`events/`/`interfaces/` non importano né Echo
  né alcun driver DB (verificato: nessun `labstack`/`database/sql` nel dominio).
- **Protegge.** La regola di clean architecture "il dominio non dipende da framework/infrastruttura".
- **Scartata.** stdlib `net/http` (zero dipendenze, valida): scelto Echo per aderenza al README e
  perché CP6 aggiungerà comunque handler HTTP reali su Echo.
- **Clean arch.** La dipendenza da framework è confinata al bordo esterno (main).

### 8. Semplificazione ISO-4217

- **Decisione.** `Money` valida la valuta come *3 lettere maiuscole*, non contro la lista completa
  ISO-4217.
- **Protegge.** L'invariante di forma senza introdurre una tabella di codici nel dominio a CP3.
- **Scartata.** Validazione contro la code-list completa: rimandabile a quando servirà (facilmente
  aggiungibile nella factory senza cambiare i call-site).
- **Clean arch.** Nessuna dipendenza esterna aggiunta al dominio.

---

## Come è verificato (gli invarianti = la specifica)

Test table-driven per ogni invariante (`go test ./... -v`, tutti verdi):

| Invariante | Dove | Test |
| --- | --- | --- |
| SKU `^[A-Z0-9-]{3,32}$` + uguaglianza per valore | `entities/sku.go` | `TestNewSKU`, `TestSKUEqualityByValue` |
| Money cents ≥ 0, valuta 3 maiuscole, zero valido | `entities/money.go` | `TestNewMoney`, `TestMoneyEqualityByValue` |
| Article: id/name non vuoti, prezzo > 0 | `entities/article.go` | `TestNewArticleFactory` |
| ArticleCreated registrato alla creazione | ″ | `TestNewArticleRecordsArticleCreated` |
| ChangePrice mantiene valuta + registra fatto | ″ | `TestChangePrice*` |
| InventoryLevel: qty ≥ 0, reserved ≥ 0, reserved ≤ qty | `entities/inventory.go` | `TestNewInventoryLevelInvariants`, `TestInventoryLevel*` |
| Reserve rispetta la disponibilità | `entities/article.go` | `TestReserveStockRespectsAvailability` |
| Eventi registrati e drenati (non pubblicati) | ″ | `TestPullPendingEventsDrains` |

Avvio: `docker compose up --build` → `curl :8081/health` = `{"status":"ok"}`; test:
`docker compose run --rm test` (oppure `go test ./... -v` con Go locale).
