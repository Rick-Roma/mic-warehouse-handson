# Artefatto 1 — Mappa delle pagine (`page-map.md`)

MIC è una **SPA** con una shell statica ([public/index.html](../php-app/public/index.html)) e un
router hash lato client (`#/rotta`). Ogni voce della sidebar carica un modulo JS che chiama la
JSON API (`/api/*`). Le pagine sono raggruppate qui per **dominio funzionale**, non per ordine di
menu.

Legenda: `GUI` = voce nella sidebar · `API` = endpoint principale · `record_type` = tipo salvato in
`business_data`.

---

## 🏠 Cruscotto

| Pagina (GUI) | A cosa serve | API | Note |
|---|---|---|---|
| **Dashboard** (`#/dashboard`) | KPI di sintesi: fatturato del mese, ordini in corso, articoli sotto scorta, pagamenti scaduti, grafico fatturato 6 mesi, top 5 clienti, ordini per stato, ultime attività audit. | `GET /api/dashboard/kpi` | Sola lettura, aggrega su più `record_type`. `articoli_sotto_scorta` è un **proxy finto** (`count × 0,18`), non un calcolo reale di giacenza. |
| **Ricerca globale** (topbar) | Barra "Cerca clienti, articoli, ordini, fatture…". | dipende dalla vista attiva (`?q=`) | Non è una ricerca cross-dominio: filtra la lista corrente via `LIKE`. |

## 👥 Anagrafiche

| Pagina (GUI) | A cosa serve | API | record_type |
|---|---|---|---|
| **Clienti** (`#/customers`) | Anagrafica clienti (P.IVA/CF, ragione sociale, email, PEC, SDI, indirizzo). CRUD + drill-down su ordini e fatture del cliente. | `CRUD /api/customers`, `GET /api/customers/:id/orders`, `GET /api/customers/:id/invoices` | `cliente` (contatti = `contatto`, legati via `parent_id`) |
| **Fornitori** (`#/suppliers`) | Anagrafica fornitori. CRUD. | `CRUD /api/suppliers` | `fornitore` |
| **Agenti** (`#/agenti`) | Rete vendita / agenti associabili agli ordini. CRUD. | `CRUD /api/agenti` | `agente` |

## 📦 Catalogo & prezzi

| Pagina (GUI) | A cosa serve | API | record_type |
|---|---|---|---|
| **Articoli** (`#/articles`) ⭐ | Catalogo prodotti: SKU, nome, prezzo di listino base, qtà minima, categoria, IVA di default, unità, peso. CRUD. **Target di estrazione Warehouse.** | `CRUD /api/articles` | `articolo` |
| **Listini** (`#/listini`) | Listini prezzi con validità temporale + voci di listino (prezzo per articolo). | `CRUD /api/listini`, `GET/POST /api/listini/:id/voci` | `listino`, `voce_listino` |
| **Categorie** (`#/categories`, sotto *Impostazioni*) | Categorie merceologiche degli articoli. CRUD. | `CRUD /api/categories` | `categoria` |
| **Aliquote IVA** (`#/iva`, sotto *Impostazioni*) | Tabella aliquote IVA (IVA22, IVA10, …). CRUD. | `CRUD /api/iva-rates` | `aliquota_iva` |
| **Sconti** (`#/sconti`) | Sconti applicabili agli ordini. CRUD. | `CRUD /api/sconti` | `sconto` |

## 🛒 Vendite

| Pagina (GUI) | A cosa serve | API | record_type |
|---|---|---|---|
| **Ordini** (`#/orders`) | Ordini di vendita con cliente/listino/agente, righe d'ordine, ricalcolo automatico di imponibile/IVA/totale. CRUD + gestione righe. | `CRUD /api/orders`, `GET/POST /api/orders/:id/righe` | `ordine`, `riga_ordine` |

## 🧾 Fatturazione & incassi

| Pagina (GUI) | A cosa serve | API | record_type |
|---|---|---|---|
| **Fatture** (`#/invoices`) | Fatture di vendita legate a cliente/ordine, sezionale, scadenza, invio (mock) allo SDI. CRUD + azione SDI. | `CRUD /api/invoices`, `POST /api/invoices/:id/invia-sdi` | `fattura` |
| **Note di credito** (nessuna voce dedicata; API only) | Note di credito. CRUD. | `CRUD /api/note-credito` | `nota_credito` |
| **Pagamenti** (nessuna voce dedicata; API only) | Incassi/pagamenti collegati alle fatture. CRUD. | `CRUD /api/pagamenti` | `pagamento` |

## 🏬 Magazzino & logistica

| Pagina (GUI) | A cosa serve | API | record_type |
|---|---|---|---|
| **Magazzino** (`#/magazzino`) ⭐ | Sedi/depositi + calcolo giacenze per articolo (somma dei movimenti). **Target di estrazione Warehouse.** | `CRUD /api/magazzini`, `GET /api/magazzini/:id/giacenze` | `magazzino` |
| **Movimenti** (parte della vista Magazzino; API only) | Movimenti di carico/scarico che legano articolo ↔ magazzino con quantità. CRUD. | `CRUD /api/movimenti` | `movimento` |

## ⚙️ Sistema

| Pagina (GUI) | A cosa serve | API | record_type |
|---|---|---|---|
| **Utenti** (`#/users`, sotto *Impostazioni*) | Utenti dell'applicazione. CRUD. | `CRUD /api/users` | `utente` |
| **Audit log** (mostrato in Dashboard; API only) | Registro attività (chi ha fatto cosa). CRUD/lettura. | `CRUD /api/audit-log` | `audit_log` |

---

### Note trasversali

- **Un unico set CRUD generico**: quasi ogni entità espone `GET /base`, `GET /base/:id`,
  `POST /base`, `PUT /base/:id`, `DELETE /base/:id` (registrato dall'helper `$crud` in
  [index.php](../php-app/index.php)). Le eccezioni sono le rotte "relazionali" (`/orders/:id/righe`,
  `/listini/:id/voci`, `/magazzini/:id/giacenze`, `/customers/:id/orders|invoices`,
  `/invoices/:id/invia-sdi`) e la dashboard.
- **Envelope di risposta**: liste → `{ data, meta }` (con `total/limit/offset`); singoli →
  `{ data }`.
- **Alcuni `record_type` non hanno una pagina di sidebar dedicata** (`contatto`, `movimento`,
  `nota_credito`, `pagamento`, `audit_log`): esistono nell'API/DB ma sono accessibili solo come
  sotto-risorse o riquadri della dashboard. La superficie dati è più ampia della superficie GUI.
