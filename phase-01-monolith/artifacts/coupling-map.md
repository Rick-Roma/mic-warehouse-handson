# Artefatto 4 — Mappa degli accoppiamenti (`coupling-map.md`)

## Come sono salvati DAVVERO i dati di business

Non c'è una tabella per entità. **Tutto** vive in due tabelle generiche
([schema.sql](../database/schema.sql)):

### `business_data` — una tabella per ~19 tipi
Una riga = una qualsiasi entità (`cliente`, `articolo`, `ordine`, `fattura`, `magazzino`,
`movimento`, `voce_listino`, `utente`, …), distinta solo da `record_type`. Le colonne sono
**generiche e riusate**: il loro significato dipende dal tipo, e vive **solo nel `toDto()`/
`fromPayload()` del controller corrispondente** — il DB non lo sa.

| Colonna generica | `articolo` | `ordine` | `fattura` | `cliente` | `movimento` |
|---|---|---|---|---|---|
| `code` | SKU | numero ordine | numero fattura | P.IVA/CF | codice mov. |
| `name` | nome | "Ordine …" | "Fattura …" | ragione sociale | tipo |
| `amount_1` | prezzo listino | imponibile | imponibile | — | quantità |
| `amount_2` | qtà minima | IVA | IVA | — | — |
| `amount_3` | — | totale | totale | — | — |
| `amount_4` | — | sconto globale | — | — | — |
| `text_1` | categoria (codice) | — | sezionale | email | tipo mov. |
| `text_2` | IVA di default (codice) | — | anno | PEC | — |
| `date_1` | — | data ordine | data | data creazione | data |
| `status` | attivo | bozza/confermato/… | bozza/inviato/pagato/… | attivo | confermato |
| `payload_json` | `{unita, peso_kg}` | `{note}` | `{sdi_status,…}` | `{tipo,cf,provincia,cap}` | `{causale}` |

Conseguenze di storage (non di GUI):
- **Nessun vincolo di integrità**: FK assenti, tipi non forzati (un prezzo e una quantità sono
  entrambi `DECIMAL(15,4)` in `amount_1`). Un dato "sbagliato per il tipo" è indistinguibile.
- **Campi che traboccano** in `payload_json` (es. `unita`/`peso_kg` dell'articolo): lo schema reale
  è metà colonna, metà JSON.
- **Due meccanismi di collegamento coesistono**: `parent_id`/`parent_type` (polimorfico, per la
  composizione: `riga_ordine`→`ordine`, `voce_listino`→`listino`, `contatto`→`cliente`) **e**
  `business_relations` (vedi sotto). A volte lo **stesso legame è espresso in entrambi i modi**.

### `business_relations` — una tabella per TUTTE le relazioni
`(source_id, target_id, relation_type, amount, metadata)`. Nessuna FK; `source`/`target` puntano a
righe qualsiasi di `business_data`. `relation_type` è una stringa convenzionale. `amount` cambia
significato per tipo (qtà, prezzo unitario, importo).

Relazioni principali osservate nel codice:

| relation_type | source → target | `amount` | Scritta in |
|---|---|---|---|
| `cliente_di_ordine` | ordine → cliente | — | OrderController::create |
| `listino_di_ordine` | ordine → listino | — | OrderController::create |
| `agente_di_ordine` | ordine → agente | — | OrderController::create |
| `articolo_in_riga_ordine` | riga_ordine → **articolo** | qtà | OrderController::addRiga |
| `iva_di_riga` | riga_ordine → aliquota_iva | % IVA | OrderController::addRiga |
| `cliente_di_fattura` | fattura → cliente | — | InvoiceController::create |
| `fattura_di_ordine` | fattura → ordine | — | InvoiceController::create |
| `voce_di_listino` | voce_listino → listino | — | ListinoController::addVoce |
| `articolo_di_voce` | voce_listino → **articolo** | prezzo | ListinoController::addVoce |
| `movimento_di_articolo` | movimento → **articolo** | qtà | MovimentoController::create |
| `movimento_in_magazzino` | movimento → magazzino | — | MovimentoController::create |

## Chi legge/scrive i dati di un altro dominio

I domini funzionali (Anagrafiche, Catalogo/Prezzi, Vendite, Fatturazione, **Magazzino**, Sistema)
**non hanno confini fisici**: condividono le stesse due tabelle e si leggono a vicenda con JOIN SQL
raw sui `relation_type`. Accoppiamenti cross-dominio confermati nel codice:

```
Vendite ─(articolo_in_riga_ordine)──────────────▶ Catalogo (articolo)
Vendite ─(legge articolo.text_2, JOIN aliquota_iva)▶ Catalogo/Fiscale   [addRiga: prezzo & IVA di riga]
Prezzi  ─(articolo_di_voce)──────────────────────▶ Catalogo (articolo)
Magazzino ─(movimento_di_articolo)───────────────▶ Catalogo (articolo)   ← accoppiamento chiave
Magazzino ─(giacenze: JOIN su articolo.code/name)▶ Catalogo (articolo)
Fatturazione ─(fattura_di_ordine)────────────────▶ Vendite (ordine)
Fatturazione/Vendite ─(*_di_cliente/ordine)──────▶ Anagrafiche (cliente)
Reporting (Dashboard) ─ JOIN raw su fattura+cliente, aggrega tutti i tipi
```

### Il "salto di astrazione" più grave (Vendite → Catalogo)
[OrderController::addRiga](../php-app/src/Controllers/OrderController.php) **non** conosce solo l'ID
dell'articolo: legge `articolo->amount1` (prezzo), `articolo->text2` (codice IVA), poi fa un
secondo lookup su `aliquota_iva` per la percentuale e **calcola imponibile/IVA/totale della riga**.
La logica di prezzo/IVA dell'articolo è quindi **duplicata dentro le Vendite**. Idem
[DashboardController](../php-app/src/Controllers/DashboardController.php), che scrive SQL raw su
`fattura` + `cliente_di_fattura`.

## Accoppiamenti che una futura estrazione (Warehouse) deve spezzare

Il target dichiarato nel codice è il **Warehouse** (`ArticleController`, `MagazzinoController`).
Estrarlo significa recidere questi legami:

1. **`movimento_di_articolo` (Magazzino → Articolo).** La giacenza è calcolata da
   [MagazzinoController::giacenze](../php-app/src/Controllers/MagazzinoController.php) con un JOIN a 4
   vie che attraversa `movimento → articolo → magazzino` e legge `articolo.code/name`. È
   **l'accoppiamento centrale** da spezzare: il Warehouse ha bisogno dell'identità dell'articolo
   (SKU) ma oggi ci arriva via SQL raw sulle tabelle condivise, non via contratto.

2. **`articolo_in_riga_ordine` + lettura di `articolo.amount_1`/`text_2` (Vendite → Articolo).**
   Quando il Warehouse possiederà l'articolo, le Vendite non potranno più leggere prezzo/IVA
   dell'articolo con un JOIN diretto: servirà una API/contratto (prezzo e giacenza esposti dal
   servizio Warehouse), non un accesso alla riga `business_data`.

3. **`articolo_di_voce` (Prezzi/Listini → Articolo).** Le voci di listino puntano all'articolo e ne
   fissano il prezzo; stesso problema di ownership del dato prezzo.

4. **Colonne generiche condivise.** Finché `articolo`, `magazzino` e `movimento` vivono in
   `business_data`/`business_relations` insieme a tutto il resto, non esiste un confine
   proprietario: chiunque può fare `SELECT … WHERE record_type='articolo'`. L'estrazione deve dare
   al Warehouse **tabelle/servizio propri** e trasformare gli accessi cross-dominio in chiamate di
   contratto.

> **Risposta alla domanda di uscita** — la prima dipendenza da gestire è
> **Magazzino/Vendite → Articolo (Catalogo)**: l'articolo (SKU, prezzo) è letto direttamente da più
> domini tramite JOIN sulle tabelle generiche. Va trasformato in un confine con contratto esplicito
> prima di poter muovere il Warehouse fuori dal monolite.
