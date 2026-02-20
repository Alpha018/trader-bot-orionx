# Orionx MarketData (Go-Kratos + DDD)

Este proyecto conecta a Orionx vía WebSockets (Pusher) para mantener en tiempo real el OrderBook y Trades de los mercados configurados, y los expone mediante una API HTTP utilizando **Kratos v2** y una arquitectura **DDD estricta**.

## Requisitos

- Go 1.23+
- Kratos CLI (recomendado)

## Instalación y Configuración

1. Descargar dependencias y generar wiring (manual en este caso ya que proveemos `wire_gen.go`, pero puedes regenerarlo):

```bash
go mod tidy
```

## Comandos Principales

Para ejecutar los tests (unitarios de dominio y parser WS):

```bash
go test ./...
```

Para levantar el servidor conectando el WebSocket y exponiendo la API HTTP localmente en el puerto 8000:

```bash
go run ./cmd/orionx-marketdata/... -conf ./configs
```

## Arquitectura (DDD Mapeado)

- **Domain**: `internal/domain/`. Entidades puras y definition de Repositories/Events.
- **Application**: `internal/application/`. Casos de uso y handlers de eventos del WS.
- **Infrastructure**: `internal/infrastructure/`. Cliente Pusher WS adaptado a Kratos lifecycle. Parsers doble-JSON. Implementación de Repositorios en memoria (`memory/`).
- **Interfaces**: `internal/interfaces/`. Handlers HTTP listos para inyección Kratos.

## Ejemplos de cURL (API HTTP)

1. **Health Check**

```bash
curl http://localhost:8000/health
```

1. **Listar Mercados Configurados**

```bash
curl http://localhost:8000/markets
```

1. **Obtener OrderBook (Snapshot en memoria)**

```bash
curl "http://localhost:8000/orderbook/BTCCLP?depth=5"
```

1. **Obtener Últimos Trades**

```bash
curl "http://localhost:8000/trades/BTCCLP?limit=10"
```
