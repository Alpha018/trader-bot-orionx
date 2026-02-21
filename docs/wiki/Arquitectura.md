# Arquitectura de Ingesta

El bot utiliza una arquitectura diseñada para manejar tanto la latencia mínima (trading) como el análisis histórico (velas).

## Diagrama de Flujo

```mermaid
graph TD
    subgraph OrionX_API["OrionX API (External)"]
        GQL["GraphQL API (marketStats)"]
        WS_EXT["WebSocket (Pusher Channels)"]
    end

    subgraph Bot_Core["Orionx Bot (Internal)"]
        subgraph Ingestors["Data Ingestors"]
            CW["CandleWorker (Worker)"]
            WSC["WS Client (Subscriber)"]
        end

        subgraph Storage["Data Layers"]
            PG[(PostgreSQL / Timescale)]
            MEM["In-Memory Repositories"]
        end
        
        API["HTTP Server (Kratos)"]
    end

    %% Flow for Historical/Aggregated Data
    GQL -- "Poll m1 Candles (60s)" --> CW
    CW -- "Persist / Upsert" --> PG

    %% Flow for Real-time Data
    WS_EXT -- "Real-time Events (OrderBook/Trades)" --> WSC
    WSC -- "Update State" --> MEM

    %% User Access
    API -- "Query Candles" --> PG
    API -- "Query OrderBook/Live Data" --> MEM
    User((Usuario / Trader)) -- "GET /orderbook, /candles" --> API

    style CW fill:#f9f,stroke:#333,stroke-width:2px
    style WSC fill:#bbf,stroke:#333,stroke-width:2px
    style PG fill:#dfd,stroke:#333,stroke-width:2px
    style MEM fill:#ffd,stroke:#333,stroke-width:2px
```

## Componentes Principales

### 1. CandleWorker (GraphQL Polling)

* **Protocolo**: GraphQL (`marketStats`).
* **Misión**: Consumir velas de 1 minuto (`m1`) ya cerradas.
* **Persistencia**: PostgreSQL.
* **Estrategia**: Realiza un "catch-up" inicial y luego sincroniza cada minuto.

### 2. WebSocket Client (Native Gorilla)

* **Protocolo**: Pusher WebSocket API.
* **Misión**: Mantener el estado del OrderBook y Trades en tiempo real.
* **Persistencia**: En memoria (RAM).
* **Estrategia**: Conexión permanente con reconexión automática.

## Estructura de Paquetes

Se utiliza una arquitectura limpia (Hexagonal/Domain Driven Design):

* `internal/domain`: Entidades y lógica neutra.
* `internal/infrastructure`: Implementaciones de DB y clientes API.
* `internal/interfaces`: Tráfico de entrada (HTTP handlers y Workers en segundo plano).
