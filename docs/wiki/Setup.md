# Guía de Instalación y Setup

## Requisitos Previos

* Go 1.22+
* Docker & Docker Compose
* `protoc` (para regenerar configuraciones)

## Configuración de Entorno (.env)

Crea un archivo `.env` en la raíz con las siguientes variables:

```env
# OrionX Public Credentials (MarketData / Historical)
PUSHER_KEY=tu_pusher_key
CLUSTER=us2

# OrionX Private Credentials (EXECUTOR SOLAMENTE)
API_KEY=tu_api_key
SECRET_KEY=tu_secret_key

# Database Config
DB_USER=orionx
DB_PASSWORD=orionx_pass
DB_NAME=orionx_db
DATABASE_URL=postgres://orionx:orionx_pass@localhost:5432/orionx_db?sslmode=disable

# Analyzer Config
EXECUTOR_TARGET=bot-go-executor:9000
```

## Puertos y Servicios

| Servicio | Puerto Host (Docker) | Propósito |
| :--- | :--- | :--- |
| `bot-go-executor` | `9000` (gRPC) / `8001` (HTTP) | Trading y Balances |
| `bot-go-marketdata` | `8002` (HTTP) | Estado del OrderBook en real-time |
| `bot-go-historical` | `8003` (HTTP) | Ingesta de velas y trades históricos |
| `analyzer-python` | - | Lógica y señales de trading |

## Ejecución Local (Docker)

La forma recomendada es usar Docker Compose para gestionar la red y dependencias:

```bash
docker compose up --build
```

## Generación de Dependencias

Si modificas archivos `.proto` o inyecciones de `wire`, debes regenerar los archivos en cada microservicio localmente (ejemplo para `executor`):

```bash
cd bot-go-executor
wire ./internal/bootstrap
protoc --proto_path=. --go_out=paths=source_relative:. internal/conf/conf.proto
```

### Conectividad Híbrida

El sistema está configurado para "simplemente funcionar" en ambos entornos:

* **Local (`go run`)**: Usa el valor de `.env` (`host=localhost`), permitiendo que el binario local se conecte al puerto expuesto por Docker.
* **Docker (`docker compose up`)**: El archivo `docker-compose.yaml` inyecta un override automático (`host=postgres`) para que el contenedor use la red interna de Docker.

---
*Para problemas de conexión TLS en macOS (Cloudflare), revisar el cliente GraphQL que utiliza uTLS para emular a Chrome.*
