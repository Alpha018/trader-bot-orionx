FROM python:3.11-slim

WORKDIR /app

# Instalar dependencias del sistema requeridas para psycopg2 y Pandas
RUN apt-get update && apt-get install -y \
    build-essential \
    libpq-dev \
    && rm -rf /var/lib/apt/lists/*

# Al usar el contexto en la raíz, referenciamos los archivos desde allí
COPY analyzer-python/requirements.txt .

RUN pip install --no-cache-dir -r requirements.txt

# Copiar los protocolos compartidos (desde el executor o marketdata)
COPY bot-go-executor/api /api

# Copiar el código fuente del analizador
COPY analyzer-python/ .

# Generar los stubs de gRPC en una carpeta FUERA de /app para que no la pise el volumen
RUN mkdir -p /stubs
RUN python -m grpc_tools.protoc -I/api/trading/v1 --python_out=/stubs --grpc_python_out=/stubs /api/trading/v1/trading.proto

# Añadir la carpeta de stubs al PYTHONPATH
ENV PYTHONPATH="${PYTHONPATH}:/stubs:/app"

# Comando por defecto, ejecutará el script central
CMD ["python", "-u", "src/domain/analyzer/controller/cli.py"]
