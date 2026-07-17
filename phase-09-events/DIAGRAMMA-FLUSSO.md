# Phase 09 — Diagramma di flusso: il fatto lascia il BC

Percorso end-to-end di un articolo nato nel Warehouse BC fino a diventare
leggibile in MIC. Lo schema `warehouse.article.v1` è il contratto al centro.

## Flusso completo (publisher → contratto → consumer → read model)

```mermaid
flowchart TD
    subgraph client["Client"]
        U["POST /articles<br/>Bearer token (Alice)"]
    end

    subgraph bc["Warehouse BC (Go, :8083)"]
        H["Handler<br/>POST /articles"]
        UC["Use case CreateArticle<br/>minta id · salva · registra eventi"]
        REPO[("warehouse_db<br/>(store proprio del BC)")]
        DISP["Dispatcher"]
        subgraph pub["HermesPublisher — TASK 1"]
            M1["mapEventToSchema<br/>ArticleCreated → payload<br/>(Task 1a)"]
            M2["eventMetadata<br/>time + subject<br/>(Task 1b)"]
            VAL{"validate vs<br/>schemas/*.json"}
            ENV["CloudEvent<br/>envelope + data"]
        end
        DBG["GET /debug/hermes/records<br/>?type=warehouse.article.v1"]
    end

    SCHEMA[/"schemas/article-entity-record-v1.json<br/>IL CONTRATTO"/]

    subgraph mic["MIC side"]
        subgraph cons["Consumer PHP — TASK 2"]
            POLL["projectOnce()<br/>polling loop (given)"]
            MAP["mapHermesArticleToMicProjection<br/>record → riga MIC (Task 2)"]
            UPS["upsertProjection()<br/>idempotente per SKU (given)"]
        end
        BD[("mic.business_data<br/>record_type=<br/>'warehouse_article_projection'")]
        ADAPT["projection adapter<br/>(merge legacy + projection)"]
        API["GET /api/articles?q=...<br/>source: hermes-projection"]
        UI["MIC UI :8081<br/>Ordini → selettore articoli"]
    end

    U --> H --> UC
    UC -->|save| REPO
    UC -->|pending events| DISP --> M1 --> M2 --> VAL
    SCHEMA -.->|valida| VAL
    VAL -->|ok| ENV
    VAL -->|no contratto| FAIL["errore 400<br/>niente pubblicazione"]
    ENV --> DBG

    DBG -->|HTTP poll| POLL
    POLL --> MAP
    SCHEMA -.->|chiavi payload| MAP
    MAP --> UPS -->|INSERT/UPDATE| BD
    BD --> ADAPT --> API --> UI

    style pub fill:#e8f0fe,stroke:#4285f4
    style cons fill:#fef7e0,stroke:#f9ab00
    style SCHEMA fill:#e6f4ea,stroke:#34a853,stroke-width:2px
    style FAIL fill:#fce8e6,stroke:#ea4335
    style REPO fill:#f1f3f4
    style BD fill:#f1f3f4
```

## Sequenza temporale (chi parla con chi)

```mermaid
sequenceDiagram
    actor Alice
    participant BC as Warehouse BC (:8083)
    participant DB as warehouse_db
    participant Pub as HermesPublisher
    participant Hermes as /debug/hermes/records
    participant Cons as Consumer PHP
    participant MIC as mic.business_data
    participant UI as MIC UI (:8081)

    Alice->>BC: POST /articles (Bearer token)
    BC->>DB: save Article (id mintato dal BC)
    BC->>Pub: dispatch ArticleCreated
    Note over Pub: Task 1a — mapEventToSchema<br/>Task 1b — eventMetadata
    Pub->>Pub: validate vs warehouse.article.v1
    alt payload valido
        Pub-->>BC: CloudEvent tenuto
        BC-->>Alice: 201 Created
    else nessun contratto / payload invalido
        Pub-->>BC: errore
        BC-->>Alice: 400 (il create fallisce loud)
    end

    loop polling ~5s
        Cons->>Hermes: GET ?type=warehouse.article.v1
        Hermes-->>Cons: [ CloudEvents ]
        Note over Cons: Task 2 — mapHermesArticleToMicProjection
        Cons->>MIC: upsert (idempotente per SKU)
    end

    Alice->>UI: cerca articolo in Ordini
    UI->>MIC: read (via projection adapter)
    MIC-->>UI: riga proiezione (source: hermes-projection)
```

## Legenda

- **Verde** = il contratto (`schemas/article-entity-record-v1.json`): sta in
  mezzo, letto da entrambi i lati.
- **Blu** = lato producer (Task 1, Go): mappa l'evento di dominio nel Data
  Product e lo valida prima di farlo uscire.
- **Giallo** = lato consumer (Task 2, PHP): traduce il record CloudEvents nella
  riga che MIC sa leggere; upsert idempotente per SKU.
- **Envelope vs payload**: l'`envelope` (`specversion, id, source, type,
  subject, time`) è routing per la piattaforma; `data` è il Data Product che la
  business logic del consumer legge.
- **Eventual consistency**: se il consumer è fermo, il fatto resta in Hermes e
  MIC ritarda; al ritorno del consumer la proiezione si allinea (nessun
  duplicato grazie all'upsert per SKU).
```
