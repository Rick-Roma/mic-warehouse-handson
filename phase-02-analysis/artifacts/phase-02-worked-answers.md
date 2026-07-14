# Phase 02 — Worked Answers & Design Notes

Documento di lavoro prodotto durante la Phase 02 (Analisi & Design DDD). Contiene:
risposte motivate a **D1–D7**, l'esecuzione del **Prompt AI 1** (UL da Event Storming) con
confronto, gli **stress-test** di ogni step, l'audit **Prompt AI 2** (UL → codice PHP), e il
verdetto sulla checklist di *Verifica*.

Fonti primarie: i 5 artefatti in `phase-02-analysis/`, gli ADR-001/010/011, e il codice PHP di
`phase-01-monolith/php-app/`. Le risposte sono state confrontate con `solutions/README-IT.md`
(fonte di verità): coincidono su tutti i fatti — le divergenze sono solo di enfasi e sono annotate.

---

## Part 1 — DDD Strategico

### Step 1 — Event Storming

#### D1 — Perché lo Step 1 (*enumerate*) vieta il filtering?

**Risposta.** Perché *enumerare* e *filtrare* sono due attività cognitive opposte: la prima è
**pensiero divergente** (scrivi ogni fatto past-tense senza giudizio), la seconda è **pensiero
convergente** (raggruppa, scarta duplicati). Farle insieme fa vincere la voce più forte in stanza,
che pre-clusterizza (*"`InventoryReplenished` è uguale a `InventoryAdjustedManually`"*) prima che il
gruppo possa contestarla. Il risultato è **il modello che qualcuno aveva già in testa**, non quello
che il business esibisce.

**Cosa si perde.** L'artefatto che sparisce è la **tensione fra eventi simili** — ed è informazione
di dominio. Esempio concreto sul canvas Warehouse: collassare `InventoryStocked`,
`InventoryReplenished` e `InventoryAdjustedManually` in un unico `InventoryChanged` durante
l'enumerazione avrebbe cancellato la distinzione fra *"è arrivata una consegna"* e *"un operatore ha
corretto un errore"* — due eventi con implicazioni di audit/finance diverse. Lo Step 2 (cluster) ha
il suo nome apposta: è **lì** che si filtra.

> ✔ Allineato con `solutions` (D1). Prova: [event-storming-canvas.md](../event-storming-canvas.md) §"Don't filter at Step 1"; ADR-010 §Consequences ("il passo 1 … è il più frequentemente saltato").

**🔥 Stress-test** — *"L'Event Storming è solo UML use-case con i post-it."* **Falso**, tre errori:
1. Gli use-case partono da **attori e nomi/processi**; l'Event Storming parte da **eventi
   past-tense**, che sono verificabili (o è successo o no) e non collassano in opinione (canvas
   §"Why it works").
2. Lo scopo non è un diagramma ma **knowledge crunching cross-ruolo** (dominio+eng+QA+…): l'output è
   *low-fidelity di proposito* e non va promosso a UML (ADR-010 §Neutral).
3. Gli use-case descrivono l'interazione con un sistema *già assunto*; l'Event Storming **scopre i
   confini** (i BC candidati) prima che il sistema esista.

---

### Step 2 — Ubiquitous Language

#### D2 — Perché "Article" in Warehouse ≠ "Article" in Catalog, anche se `business_data` non li distingue?

**Risposta.** Perché **invarianti e responsabilità sono diversi**, ed è questo che definisce un
concetto, non la stringa. L'`Article` di **Catalog** è un'entità di *merchandising* (descrizione,
categoria, foto, unità di misura); l'`Article` di **Warehouse** è un'entità *stockabile* (SKU,
inventory level, prezzo con invariante `price > 0`, `reserved ≤ quantity`). È un **omonimo
cross-BC**: legittimo, purché ogni lato tenga la propria definizione e l'integrazione traduca al
confine. La tabella legacy `business_data` li confonde perché **non ha alcuna nozione di confine di
BC** — è precisamente l'anti-pattern che l'estrazione corregge.

> ✔ Allineato con `solutions` (D2). La UL è *ubiqua dentro* il BC: "il BC ferma la UL"
> ([ubiquitous-language.md](../ubiquitous-language.md) §"Why ubiquitous").

#### D3 — Quali pericoli espone il definire sinonimi per un termine della UL?

**Risposta.** I sinonimi violano le due proprietà fondanti della UL (Evans, *DDD* cap. 2):
**precise** (un significato per parola) e **consistent** (una parola per significato). Pericoli
concreti:
1. **Knowledge crunching sprecato** — il team aveva *negoziato* un termine canonico; ammettere
   `quantity`/`qty`/`amount` disfa l'accordo in silenzio e ogni nuovo arrivato deve riscoprirlo.
2. **Erosione del confine di BC** — i sinonimi colano da BC vicini (es. `availability`, concetto
   Catalog, accanto a `InventoryLevel`) e il Warehouse finisce per "occuparsi" di cose non sue.
3. **Deriva della UL bilingue** — ammettere `prodotto` accanto ad `Article/Articolo` riapre la
   traduzione negoziata: quando il cliente dice *"il prodotto"* non si sa più su quale termine
   canonico mappare.
4. **Perdita di precisione** — `stock` per indicare sia *giacenza* sia *unità riservate* rompe
   *precise*: serve di nuovo il contesto per disambiguare, cioè esattamente il costo di traduzione
   che la UL doveva eliminare.

Costo profondo: dopo sei mesi il team è tornato *prima* del workshop, ma crede di avere una UL.

> ✔ Allineato con `solutions` (D3). Prova: [ubiquitous-language.md](../ubiquitous-language.md) §"What the UL is".

#### 🤖 Prompt AI 1 — Produrre la UL dal canvas di Event Storming (eseguito)

Ho eseguito il Prompt 1 con `event-storming-canvas.md` (Cluster C + Step 4) come `{{DOMAIN_INPUT}}`
e UL esistente vuota. Output prodotto seguendo le regole del prompt (solo nomi, un termine per
concetto, ordine alfabetico, italiano negoziato):

| Term (EN, canonical) | Italian (con il cliente) | Definition |
| --- | --- | --- |
| **Article** | Articolo | Item stockabile identificato da uno SKU, con nome, prezzo e zero-o-più giacenze. |
| **Inventory Level** | Giacenza | Numero di unità di un Article presso una specifica Warehouse Location. |
| **Money** | Importo monetario | Valore monetario con valuta; mai un numero nudo. |
| **Price** | Prezzo | Prezzo di vendita di un Article, espresso come Money. |
| **Quantity** | Quantità | Intero non-negativo di unità di stock. |
| **SKU** | Codice articolo | Identificatore alfanumerico globale di un Article. |
| **Stock Movement** *(guess)* | Movimento di magazzino | Registrazione di un'entrata/uscita di stock a ledger. |
| **Stock Reservation** | Prenotazione di stock | Prenotazione logica di unità di stock su una Giacenza per conto di un Order. |
| **Warehouse Location** | Magazzino fisico | Luogo fisico dove lo stock è tenuto, con codice alfanumerico. |

**Confronto con la UL canonica** ([ubiquitous-language.md](../ubiquitous-language.md)):

| Termine | UL canonica | UL da AI | Nota |
| --- | :---: | :---: | --- |
| Article, Inventory Level, Money, Price, Quantity, SKU, Warehouse Location | ✅ | ✅ | Match esatto (termine + traduzione negoziata) |
| **Stock Movement** | ❌ (assente) | ⚠️ aggiunto | **Divergenza chiave**: l'AI lo estrae dagli eventi `StockMovement*`, ma la UL canonica lo **omette deliberatamente** — il ledger dei movimenti è *descoped* dal Go BC (canvas §Step 4; tactical §"What is not in the Warehouse BC"). |
| Stock Reservation | ✅ (🚧 parziale) | ✅ | Presente in UL; in Go phase 03–04 è semplificato a contatore `Reserved` su `InventoryLevel`. |

**Cosa cementa il confronto Event Storming → UL:**
- La UL **non è** la lista degli eventi: gli eventi (`InventoryAdjusted`, `StockReserved`) sono
  *fatti* che riusano i nomi UL al passato; la UL contiene solo i **nomi di dominio**.
- Termini come SKU/Money/Price/Quantity **non compaiono nei nomi degli eventi**: emergono dalla
  frase del canvas *"projection (id, sku, name, price snapshot)"* e dal knowledge crunching. Un'AF
  che lavora solo sui nomi-evento rischia di **mancarli** — motivo per cui la produzione della UL è
  raffinamento umano, non estrazione meccanica.
- La differenza più istruttiva è **Stock Movement**: la UL è più piccola del dominio *di proposito*
  (budget 20h). Saper spiegare *perché* una semplificazione è accettabile è un obiettivo esplicito
  della fase.

**🔥 Stress-test** — *"La UL è solo un glossario per esperti di dominio; gli sviluppatori hanno il
codice come documentazione."* **Falso**: la terza proprietà della UL è *"used by everyone … in
commits, in code, in test names, in API contracts, in event payloads"*. Se vive solo nel codice, gli
esperti di dominio non possono validarla e riappare lo *step di traduzione* che la UL elimina; i tre
prompt AI servono proprio a tenere codice e UL allineati **dopo ogni PR**, non una volta l'anno.

---

### Step 3 — Context Mapping

#### D4 — Differenza precisa fra Customer/Supplier e Conformist

**Risposta.** Sono **entrambi Upstream/Downstream**; l'unica variabile è il **bilanciamento di
potere**. In **Customer/Supplier** il downstream *ha* leva sulla roadmap dell'upstream (negoziazione,
planning congiunto, deprecation window, contract review). In **Conformist** quella leva è **persa o
mai esistita**: il downstream accetta il modello upstream *as-is*. Formalmente: **Conformist è la
specializzazione di Customer/Supplier con il canale di negoziazione chiuso** — i due stanno su un
*continuum*, non in due scatole.

Scivolamento: Orders↔Warehouse oggi è Customer/Supplier (i due team negoziano API ed event schema);
se il team Warehouse diventasse un fornitore esterno che "non risponde alle chiamate", Orders
scivolerebbe in Conformist (o pagherebbe un ACL, vedi D5).

> ✔ Allineato con `solutions` (D4). Prova: [context-mapping.md](../context-mapping.md) §Pattern key + §Pattern 1.

#### D5 — Perché il Go Warehouse usa un ACL con lo schema legacy invece di Conformist? Trade-off

**Risposta.** Lo schema legacy usa **colonne generiche** (`amount_1`, `text_2`, `payload`). Un
**Conformist** obbligherebbe ogni struct Go a portarsi dentro quei nomi (`Amount1`, `Text2`, …):
leggibilità distrutta, **UL violata** (`amount` non è un termine UL), e i nomi generici trapelano in
response API/eventi/log. L'**ACL** rifiuta: costruisce un *translator* che vive in **un solo punto**
del confine e traduce `amount_1 → Article.Price = Money(cents)`, `code → SKU`, `payload → non
esposto`, lasciando tutto il resto del codice nella UL pulita.

**Trade-off costo/beneficio.** ACL paga la **manutenzione di un translator** (da aggiornare se lo
schema legacy cambia — raro nel caso MIC); Conformist evita quel file ma inquina **ogni riga** del
Go BC. L'asimmetria *un file vs ogni riga* rende ACL la scelta giusta **quando si scommette che il
Go BC sopravviverà al legacy** — che è esattamente l'assunzione di uno Strangler Fig. Se fosse il
legacy a sopravvivere, Conformist sarebbe più economico.

> ✔ Allineato con `solutions` (D5). Prova: [context-mapping.md](../context-mapping.md) §Pattern 3 + §"ACL vs Conformist"; collegato ad ADR-013 (dual-write).

**Famiglie delle integrazioni cross-BC del sistema** (per la checklist di Verifica):
- Orders → Warehouse: **Customer/Supplier** (Upstream/Downstream)
- Invoicing → Catalog → Warehouse: **Conformist** transitivo (Upstream/Downstream)
- Warehouse Go ↔ schema legacy: **ACL** (Upstream/Downstream)
- Warehouse → consumer Hermes: **OHS / Published Language** *(pianificati)*
- Warehouse ↔ Customers: **Separate Ways** (nessuna relazione diretta; solo `customerId` opaco negli eventi)

**🔥 Stress-test** — *"Usiamo Shared Kernel fra Warehouse e Catalog: entrambi hanno Article, possono
condividere un modulo Go."* **Contro**: (1) l'`Article` dei due BC è un **omonimo**, non lo stesso
concetto (Catalog=merchandising, Warehouse=stockabile, invarianti diversi — vedi D2); condividere un
modulo li fonderebbe e romperebbe entrambe le UL. (2) Shared Kernel è famiglia *Cooperation*: impone
**co-ownership** e rilascio congiunto del kernel — accoppiamento 🔴 High, l'opposto di ciò che
un'estrazione vuole. (3) In questo esercizio *"each owns its model end-to-end"*: nessun codice
condiviso fra BC ([context-mapping.md](../context-mapping.md) §"Patterns not used").

---

## Part 2 — DDD Tattico + Dependency Map

### Step 4 — Tactical DDD

#### D6 — Perché `InventoryLevel` ha un `ID` e `SKU` no?

**Risposta.** Perché **`InventoryLevel` è una Entity** e **`SKU` è un Value Object**. Litmus test:
*"se ne creo un altro con gli stessi dati, è la stessa cosa o una diversa?"*
- Due `SKU{Code:"WGT-001"}` sono **lo stesso** SKU — nessuna identità di istanza → VO, uguaglianza
  per dati, immutabile (si sostituisce), costruito da factory che *fallisce forte* su input invalido
  (`^[A-Z0-9-]{3,32}$`), **niente `ID`**.
- Due `InventoryLevel{articleId, location, quantity}` identici possono essere **cose diverse** (es.
  righe distinte in contesti transazionali) → serve un `ID` per distinguerle → Entity, uguaglianza
  per `ID`, mutabile **attraverso l'aggregate root** `Article`.

Conseguenza pratica: la scelta Entity/VO vincola l'operatore di *equality* e il layer di
persistence; sbagliarla accumula "value" duplicati con ID diversi o fa collidere entity distinte con
contenuto uguale.

> ✔ Allineato con `solutions` (D6). Prova: [tactical-ddd-warehouse.md](../tactical-ddd-warehouse.md) §Entity/§Value Object; ADR-011.

**🔥 Stress-test** — *PR propone `interfaces.InventoryRepository` con `Save/FindByID/Delete` perché
"caricare tutto l'aggregate Article è sprecato per certe query".* **Contro** (ADR-011 + tactical):
1. **Rompe il confine dell'aggregate.** `InventoryLevel` è un'entity *interna* ad `Article`; si
   carica/salva **solo attraverso il root**. Un repository dedicato la renderebbe raggiungibile
   fuori dal root → invarianti (`reserved ≤ quantity`) non più garantite in un unico punto.
2. **Viola ADR-011 esplicito.** *"I repository caricano e salvano solo aggregate"*; esiste **un
   solo** `ArticleRepository`, per design (anche il CLAUDE.md lo ribadisce: *no InventoryRepository*).
3. **Consistenza transazionale persa.** Mutazioni parziali su `InventoryLevel` bypassano il root →
   possibili stati intermedi invalidi e race sull'invariante di riservato. L'ottimizzazione di
   lettura, se serve, si fa con una *read model/proiezione*, non spezzando l'aggregate.

---

### Step 5 — Dependency Map

#### D7 — Perché Warehouse è "un sink" e cosa implica per l'ordine di estrazione?

**Risposta.** Un **sink** è un nodo con **molti edge in-bound e zero out-bound**: tutti leggono da
lui, lui non legge da nessuno. La Dependency Map conta **3 in-bound / 0 out-bound**:
- **In-bound (3):** Orders 🔴 (`OrderController::addRiga` L131 `findById` articolo, L166 `relate
  articolo_in_riga_ordine`; `righe()` L85–118 JOIN per SKU/nome), Listino/Pricing 🟠
  (`ListinoController::addVoce` L64 `findById`, L81 `relate articolo_di_voce`), Invoicing 🟡
  (transitivo via Order → OrderItem → Article).
- **Out-bound (0):** `ArticleController` non fa query verso altri BC; `MagazzinoController::giacenze`
  e `MovimentoController` restano *in-domain*. (La query su `aliquota_iva` è **di Orders verso
  Pricing**, non del Warehouse.)

**Implicazione.** In uno Strangler Fig l'ordine conta: estrarre un BC che *legge da* altri obbliga a
progettare prima i contratti di lettura; estrarre un BC *solo letto* richiede solo di **esporre un
contratto ai reader**, e il timing lo controlli tu. Con 0 out-bound, estrarre Warehouse **non può
rompere nulla a monte** → è il candidato *safe-to-extract first* da manuale.

> ✔ Allineato con `solutions` (D7) e verificato contro il codice PHP (numeri di riga corretti).

**🔥 Stress-test** — *"safe-to-extract first" = "sostituiamo PHP con Go in un singolo deploy, senza
transizione".* **Il numero che lo smentisce: 3 dipendenze in-bound.** Tre consumer (Orders, Listino,
Invoicing) leggono/scrivono oggi via SQL diretto su `business_data`; finché non migrano al contratto
HTTP del Go BC servono **dual-write + parità + cutover progressivo** (ADR-001 phase 1–4). Zero
out-bound rende sicuro *iniziare*; i 3 in-bound rendono **obbligatorio** un periodo di transizione.

---

## Step 7 — Stretch: 🤖 Prompt AI 2 (audit UL → codice PHP)

Eseguito contro `phase-01-monolith/php-app/src/` (non esiste ancora codice Go in questo branch:
phase-03 è una copia PHP). **Tabella A — UL term → identificatore nel codice:**

| UL term | Presente nel PHP? | Dove / come | Verdetto |
| --- | :---: | --- | --- |
| **Article** | ⚠️ rinominato/generico | `ArticleController`, `record_type='articolo'`, DTO `sku/prezzo_listino`; salvato in `business_data` generica | presente ma non come tipo di dominio |
| **SKU** | ⚠️ rinominato | colonna generica `code` → DTO `sku` | presente come stringa, non VO |
| **Price** | ⚠️ rinominato | `amount_1` → DTO `prezzo_listino` | numero nudo, non `Money` |
| **Quantity** | ⚠️ rinominato | `amount_1` su movimento/riga; `qta`, `qta_minima` | `float`, non VO non-negativo |
| **Inventory Level** | ⚠️ solo calcolato | `MagazzinoController::giacenze()` somma i movimenti a runtime | nessuna entity persistita |
| **Warehouse Location** | ⚠️ rinominato | `MagazzinoController`, `record_type='magazzino'`, DTO `codice` | presente, generico |
| **Money** | ❌ mancante | — | concetto assente: importi come `DECIMAL` nudo |
| **Stock Reservation** | ❌ mancante | — | nessun concetto di prenotazione nel monolite |

**Analisi del perché mancano.** Due categorie distinte:
- **Rinominati per convenzione legacy** (Article, SKU, Price, Quantity, Inventory Level, Warehouse
  Location): i concetti *esistono*, ma la generic-table li nasconde dietro colonne generiche/italiano
  (`code`, `amount_1`, `magazzino`) e il significato vive solo nei `toDto()`/`fromPayload()`. È
  proprio l'accoppiamento che l'ACL + estrazione devono spezzare.
- **Effettivamente mancanti** (Money, Stock Reservation): il monolite non ha un tipo `Money`
  (l'invariante valuta non è esprimibile) né alcuna nozione di riservato-vs-disponibile — sono
  **concetti nuovi introdotti dal Go BC** (tactical §"Mapping to PHP": *"the legacy schema does not
  distinguish reserved-vs-available quantity"*).

Conclusione dell'audit: il PHP legacy conferma la tesi strategica — nessun confine, nessun modello di
dominio, significato sparso nei controller; e la UL del Warehouse contiene almeno due concetti
(`Money`, `Stock Reservation`) che **non esistono affatto** nel legacy e che giustificano
l'estrazione, non un semplice refactor in-place.

*(Sketch di un Event Storming su un progetto interno: attività manuale offline, non riproducibile qui.)*

---

## Verdetto — checklist di *Verifica* (README §Verifica)

| Voce | Esito | Evidenza |
| --- | :---: | --- |
| Condurre un Event Storming su una narrazione di 1 pagina | ✅ | Metodo enumerate→cluster→name interiorizzato (D1 + stress-test) |
| Scrivere una riga di UL (EN canonico, IT, definizione) | ✅ | Prompt 1 eseguito: 9 righe prodotte in formato canonico |
| Eseguito **Prompt AI 1** con il canvas + confronto con la UL | ✅ | Sezione Step 2: tabella di confronto, divergenza `Stock Movement` isolata |
| Nominare la famiglia di ogni integrazione cross-BC | ✅ | Elenco in D5: Customer/Supplier · Conformist · ACL · OHS/PL · Separate Ways |
| Classificare un nuovo nome Warehouse (Aggregate/Entity/VO/Event/fuori-BC) | ✅ | D6 + stress-test (InventoryLevel=Entity, SKU=VO, no InventoryRepository) |
| Risposte a tutte le 7 domande | ✅ | D1–D7 sopra, coerenti con `solutions/README-IT.md` |
| Letti ADR-001, ADR-010, ADR-011 | ✅ | Sintetizzati e citati nelle risposte |

**Phase 02 completabile: sì.** Tutte le 7 voci sono soddisfatte; le risposte coincidono con le
soluzioni ufficiali sui fatti. Note: (a) l'autovalutazione *"so condurre un Event Storming senza
guardare i passi"* resta soggettiva — l'evidenza è il ragionamento, non un test automatico; (b) il
Prompt 3 (generazione codice) e lo sketch Event Storming su progetto proprio sono per le fasi
successive / offline. Sei pronto per la **Phase 03** (Go skeleton + domain layer).

---

## Known scope gaps (riconosciuti, intenzionali)

| Gap | Perché è accettabile (budget 20h) |
| --- | --- |
| `StockReservation` semplificato a contatore `Reserved` in `InventoryLevel` | Il confine level↔reservation è ben modellato come entity interne; promozione a entity piena in Phase 05+. Reversibile. |
| `StockMovement` ledger fuori dal Go BC | `InventoryAdjusted` copre il caso comune; il ledger è ricostruibile dall'event stream. Resta nel monolite PHP. |
| `WarehouseLocation` / `Quantity` oggi campi, non VO | Promuovibili a VO Go in una fase successiva senza cambiare la UL. |
| Partnership/Shared Kernel/OHS/Published Language/Separate Ways documentati ma non usati | Listati per maintainer futuri; non richiesti dall'estrazione Warehouse odierna. |
