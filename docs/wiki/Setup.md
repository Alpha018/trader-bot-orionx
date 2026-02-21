# Guía de Instalación y Setup

## Requisitos Previos

* Go 1.22+
* Docker & Docker Compose
* `protoc` (para regenerar configuraciones)

## Configuración de Entorno (.env)

Crea un archivo `.env` en la raíz con las siguientes variables:

```env
# OrionX Credentials
API_KEY=tu_api_key
SECRET_KEY=tu_secret_key

# OrionX WS Config (Pusher)
PUSHER_KEY=tu_pusher_key
CLUSTER=us2

# Database Config
DB_USER=orionx
DB_PASSWORD=orionx_pass
DB_NAME=orionx_db
DATABASE_URL=postgres://orionx:orionx_pass@localhost:5432/orionx_db?sslmode=disable
```

## Ejecución Local

1. **Levantar Base de Datos**:

    ```bash
    docker compose up -d postgres
    ```

2. **Compilar y Correr**:

    ```bash
    go run ./cmd/orionx-marketdata/... -conf configs
    ```

## Generación de Dependencias

Si modificas `internal/bootstrap/wire.go`, debes regenerar el grafo:

```bash
wire ./internal/bootstrap
```

### Conectividad Híbrida

El sistema está configurado para "simplemente funcionar" en ambos entornos:

* **Local (`go run`)**: Usa el valor de `.env` (`host=localhost`), permitiendo que el binario local se conecte al puerto expuesto por Docker.
* **Docker (`docker compose up`)**: El archivo `docker-compose.yaml` inyecta un override automático (`host=postgres`) para que el contenedor use la red interna de Docker.

---
*Para problemas de conexión TLS en macOS (Cloudflare), revisar el cliente GraphQL que utiliza uTLS para emular a Chrome.*
