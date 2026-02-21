# Build stage
FROM golang:1.24-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app/bot-go-historical

# Nota: El contexto de construcción es la raíz del proyecto (.)
COPY bot-go-historical/go.mod bot-go-historical/go.sum ./
RUN go mod download

COPY bot-go-historical/ .

# Regenerar wire si es necesario (opcional en Docker si ya se hizo local, pero recomendado)
RUN go install github.com/google/wire/cmd/wire@latest && \
    wire ./internal/bootstrap

RUN go build -o orion-bot ./cmd/orionx-marketdata/main.go

# Final stage
FROM alpine:latest

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

COPY --from=builder /app/bot-go-historical/orion-bot .
COPY bot-go-historical/configs/ ./configs/

# Expose Kratos HTTP port
EXPOSE 8001

ENTRYPOINT ["./orion-bot", "-conf", "configs"]
