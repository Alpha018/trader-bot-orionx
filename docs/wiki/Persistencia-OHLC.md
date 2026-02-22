# Persistencia de Velas OHLC

El sistema de persistencia garantiza que el bot tenga acceso a datos históricos sin depender constantemente de la red o de los límites de tasa (Rate Limits) de la API externa.

## Modelo de Datos (GORM)

La tabla `candles` en PostgreSQL almacena las velas de 1 minuto con la siguiente estructura:

* **Market**: Código del mercado (ej. `BTCCLP`).
* **Timestamp**: Inicio del minuto (Primary Key / Index).
* **Open, High, Low, Close**: Precios del periodo.
* **Volume**: Volumen transaccionado.

## Almacenamiento

Se utiliza **GORM** con el driver de Postgres. El microservicio **`bot-go-historical`** es el encargado de realizar estas escrituras, mientras que el **`analyzer-python`** consume estos datos para su toma de decisiones.

### Optimizaciones

* **Upsert automático**: El componente detecta si una vela ya existe por su timestamp y mercado, actualizándola en lugar de duplicarla.
* **Timescale Ready**: Aunque usamos Postgres estándar (`16-alpine`), el esquema es compatible con hyper-tables de TimescaleDB para análisis de series temporales avanzado.

---

> [!NOTE]
> Para visualizar las velas guardadas, puedes acceder al contenedor de Postgres y ejecutar:
> `SELECT market, count(*), max(timestamp) FROM candles GROUP BY market;`
