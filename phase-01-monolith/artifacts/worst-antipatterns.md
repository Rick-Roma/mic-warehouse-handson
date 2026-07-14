# Artefatto 5 — Lista dei peggiori (`worst-antipatterns.md`)

Le 3 peggiori scelte architetturali di MIC, in ordine di gravità. (Ce ne sono altre — DB come root,
niente auth, invio SDI mockato, KPI "sotto scorta" finto — ma queste tre sono quelle che rendono il
sistema difficile da cambiare in sicurezza.)

---

## 1. Tabella generica onnicomprensiva (God Table / EAV mascherato)

**Cos'è.** ~19 tipi di entità di business condividono **una sola tabella** `business_data` con
colonne generiche riusate (`amount_1..4`, `text_1..5`, `date_1..3`, `payload_json`), e **tutte** le
relazioni una sola tabella `business_relations`. Il significato di `amount_1` (prezzo? imponibile?
quantità?) esiste solo nei controller, non nello schema.
Prove: [schema.sql](../database/schema.sql); ogni `toDto()`/`fromPayload()`.

**Perché fa male.**
- **Zero integrità**: niente FK, niente tipi/vincoli per colonna, niente NOT NULL utili. Un prezzo,
  una quantità e una percentuale sono lo stesso `DECIMAL(15,4)`; un dato incoerente per il tipo è
  invisibile al DB.
- **Nessun confine**: qualunque codice può leggere/scrivere qualunque tipo. Impossibile isolare un
  dominio → è la ragione per cui l'estrazione Strangler Fig è difficile (vedi
  [coupling-map.md](coupling-map.md)).
- **Schema illeggibile**: capire un articolo richiede di leggere il controller, non la tabella.
  Query analitiche e indici sono generici e poco selettivi.

**Costo di convivenza.** Ogni nuova feature aumenta la conoscenza implicita sparsa nei controller;
ogni refactor rischia regressioni silenziose per assenza di vincoli; ogni estrazione futura deve
prima "scoprire" lo schema reale e de-genericizzarlo. È un **debito che cresce con ogni tipo
aggiunto**.

---

## 2. Il significato del dominio è sparso nei controller (logica di dominio anemica + duplicata)

**Cos'è.** Non esiste un layer di dominio. Il [Repository](../php-app/src/Repository.php) è generico e
"non sa niente"; i [BusinessData/BusinessRelation](../php-app/src/Models/) sono envelope senza
comportamento. **Tutta** la semantica (quali colonne, quali regole, quali calcoli) vive nei
controller — e quando un dominio ha bisogno del dato di un altro, la logica viene **riscritta lì**.
Prova principale: [OrderController::addRiga](../php-app/src/Controllers/OrderController.php) legge
`articolo->amount1` e `articolo->text2`, rifà il lookup dell'aliquota IVA e ricalcola
imponibile/IVA/totale della riga; la stessa conoscenza di "prezzo e IVA dell'articolo" è quindi
anche nelle Vendite. La Dashboard fa SQL raw cross-dominio.

**Perché fa male.**
- **Single source of truth assente**: la regola "come si calcola il prezzo/IVA di un articolo" non
  ha un unico posto; cambia in un punto e dimentichi l'altro.
- **Accoppiamento nascosto**: modificare il significato di una colonna dell'articolo può rompere
  ordini, listini, magazzino e dashboard senza che nulla lo segnali.
- **Non testabile per dominio**: non c'è un'unità "Articolo"/"Ordine" da testare in isolamento.

**Costo di convivenza.** Ogni modifica di regola di business è una caccia al tesoro in più
controller; l'onboarding è lento (bisogna leggere codice per capire i dati); l'estrazione richiede
prima di **ricostruire il modello di dominio** che qui non è mai stato scritto.

---

## 3. Doppio meccanismo di relazione senza integrità (`parent_id`/`parent_type` **e** `business_relations`)

**Cos'è.** Le entità si collegano in **due modi incoerenti**: riferimenti polimorfici
`parent_id`+`parent_type` (usati per composizione: `riga_ordine→ordine`, `voce_listino→listino`,
`contatto→cliente`) **e** la tabella `business_relations` con `relation_type` stringa (usata per
cliente/agente/listino di un ordine, articolo di una riga, movimento↔articolo↔magazzino, ecc.). A
volte lo stesso legame è raggiungibile in entrambi i modi. Nessuno dei due ha FK.
Prove: `addRiga` (usa `parent_*` **e** `relate('articolo_in_riga_ordine')`);
[schema.sql](../database/schema.sql) commenti.

**Perché fa male.**
- **Nessuna garanzia referenziale**: `DELETE` di una riga business ripulisce `business_relations`
  (in [Repository::delete](../php-app/src/Repository.php)) ma **non** i figli via `parent_id` →
  orfani. `source_id`/`target_id` possono puntare a righe inesistenti o del tipo sbagliato.
- **Query fragili basate su stringhe magiche**: `relation_type`/`parent_type` sono convenzioni non
  validate; un typo compila ed è runtime-silente.
- **Ambiguità**: per "trovare le righe di un ordine" a volte si usa `parent_id`, a volte una
  relazione — chi legge deve conoscere la convenzione caso per caso.

**Costo di convivenza.** Dati orfani e incoerenti si accumulano; ogni query relazionale è codice
raw da mantenere a mano; l'estrazione deve reverse-engineerare *quale* dei due meccanismi vale per
ciascun legame prima di poter definire aggregati puliti.

---

### Sintesi (domanda di uscita: la singola scelta che più ostacola il cambiamento)

La **tabella generica (#1)** è la radice: elimina i confini e costringe tutto il resto (#2 logica
sparsa, #3 relazioni senza integrità) a esistere. Cosa farei: iniziare l'estrazione dal
**Warehouse** dando ad `articolo`/giacenze **tabelle e servizio dedicati con schema tipizzato e
FK**, esponendo un contratto (SKU, prezzo, giacenza) e sostituendo i JOIN cross-dominio con chiamate
a quel contratto — esattamente il primo taglio Strangler Fig previsto dalle fasi successive.
