# Arquitectura de Microservicios

El sistema ha evolucionado de un diseño monolítico a una arquitectura distribuida de microservicios para mejorar la escalabilidad, seguridad (aislamiento de keys) y mantenibilidad.

## Diagrama General de la Red

```mermaid
graph TD
    subgraph OrionX_Cloud["OrionX Exchange"]
        GQL["GraphQL / REST API"]
        WS_EXT["Pusher WebSocket"]
    end

    subgraph Infrastructure["Infrastructure Layer"]
        PG[(PostgreSQL / Timescale)]
    end

    subgraph Microservices["Microservicios (Docker)"]
        MD[bot-go-marketdata]
        HIST[bot-go-historical]
        EXEC[bot-go-executor]
        PY[analyzer-python]
    end

    %% MarketData Flow
    WS_EXT -- "Real-time OrderBook/Trades" --> MD
    MD -- "Public APIs (Port 8002)" --> PY

    %% Historical Flow
    GQL -- "Polling Candles/Trades" --> HIST
    HIST -- "Persist OHLC" --> PG

    %% Analysis & Execution
    PG -- "Read Market History" --> PY
    PY -- "gRPC ExecuteTrade (9000)" --> EXEC
    EXEC -- "Private API (Trade/Balance)" --> GQL

    style MD fill:#bbf,stroke:#333
    style HIST fill:#f9f,stroke:#333
    style EXEC fill:#faa,stroke:#333
    style PY fill:#dfd,stroke:#333
```

## Servicios y Responsabilidades

### 1. MarketData (`bot-go-marketdata`)

* **Misión**: Consumo masivo de datos en tiempo real.
* **Protocolo**: WebSocket (Pusher native).
* **Estado**: Mantiene el OrderBook y Trades recientes en **RAM**.
* **Persistencia**: Guarda **snapshots del OrderBook** (cada 5 seg) y **trades en tiempo real** (en batches) en `orderbook_snapshots` y `trade_events`.
* **Seguridad**: Solo usa información pública.

### 2. Historical (`bot-go-historical`)

* **Misión**: Garantizar la integridad histórica de los datos consolidados.
* **Protocolo**: GraphQL / REST Polling.
* **Persistencia**: **Candles (velas m1)** y trades históricos en la tabla `candles`.
* **Acción**: Realiza Backfill automático al iniciar y sincroniza velas `m1` cada minuto.

### 3. Executor (`bot-go-executor`)

* **Misión**: Ejecución segura de órdenes en el exchange.
* **Protocolo**: gRPC (Servidor puerto 9000).
* **Seguridad**: Es el **único** servicio que posee las API Keys privadas.
* **Acción**: Expone métodos `ExecuteTrade` y `GetBalances` para el analizador.

### 4. Analyzer (`analyzer-python`)

* **Misión**: Cerebro de la estrategia.
* **Lógica**: Lee datos históricos de `PG`, calcula indicadores (SMA, EMA, etc.).
* **Acción**: Envía señales de trading al `Executor` mediante gRPC cuando se cumplen las condiciones.

## Comunicación Inter-Servicios

1. **Base de Datos**: `HIST` escribe, `PY` lee.
2. **gRPC (Protobuf)**: `PY` (Cliente) -> `EXEC` (Servidor). Definiciones compartidas en `api/trading/v1`.
3. **HTTP**: `MD` y `HIST` exponen endpoints de salud y monitoreo.

## Estructura de Paquetes (Go)

En base al crecimiento del sistema, la arquitectura está transicionando desde un modelo Hexagonal clásico hacia **Vertical Slicing (DDD)**.

### Estructura Tradicional (Clean/Hexagonal)

Usado en `bot-go-marketdata` y `bot-go-executor`:

* `internal/domain`: Lógica de negocio y entidades.
* `internal/infrastructure`: Implementaciones (DB, Clients).
* `internal/interfaces`: Tráfico de entrada (gRPC/HTTP/Workers).

### Estructura Vertical Slicing (DDD)

Implementado actualmente en `bot-go-historical`:

* `internal/config`: Servicio centralizado `ConfigService` para validación y tipeo estricto de configuraciones.
* `internal/domain/[nombre-dominio]/`: Módulo aislado del dominio (ej. `historical`).
  * `controller/`: Interfaces de entrada (HTTP, GRPC, Workers).
  * `service/`: Reglas de negocio y orquestación.
  * `provider/`: Adaptadores de infraestructura externa (ej. Clientes API).
  * `repository/`: Adaptadores de acceso a datos (ej. DB, Redis).
  * `model/`: Entidades ligadas directamente a GORM o base de datos.
  * `dto/`: Contratos de datos agnósticos (ej. Modelos JSON, request/response).

Ambas arquitecturas comparten el directorio `internal/bootstrap/` para la inyección de dependencias mediante Google Wire.
