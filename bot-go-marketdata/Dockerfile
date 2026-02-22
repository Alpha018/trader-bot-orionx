# Build stage
FROM golang:1.24-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app/bot-go-marketdata

# Copiamos shared-go para resolver el go.mod local con "replace shared-go => ../shared-go"
COPY shared-go/ /app/shared-go/

# Nota: El contexto de construcción es la raíz del proyecto (.)
COPY bot-go-marketdata/go.mod bot-go-marketdata/go.sum ./
RUN go mod download

COPY bot-go-marketdata/ .

RUN go build -o orion-bot ./cmd/orionx-marketdata/main.go

# Final stage
FROM alpine:latest

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

COPY --from=builder /app/bot-go-marketdata/orion-bot .
COPY configs/ ./configs/

# Expose Kratos ports
EXPOSE 8000

ENTRYPOINT ["./orion-bot", "-conf", "configs"]
