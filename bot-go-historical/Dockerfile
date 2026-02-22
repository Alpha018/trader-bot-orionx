# Build stage
FROM golang:1.24-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app/bot-go-historical

# Copiamos shared-go para resolver el go.mod local con "replace shared-go => ../shared-go"
COPY shared-go/ /app/shared-go/

# Nota: El contexto de construcción es la raíz del proyecto (.)
COPY bot-go-historical/go.mod bot-go-historical/go.sum ./
RUN go mod download

COPY bot-go-historical/ .

# Regenerar wire si es necesario (opcional en Docker si ya se hizo local, pero recomendado)
RUN go install github.com/google/wire/cmd/wire@latest && \
    wire ./internal/bootstrap

RUN go build -o orion-bot ./cmd/orionx-historical/main.go

# Final stage
FROM alpine:latest

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

COPY --from=builder /app/bot-go-historical/orion-bot .
COPY configs/ ./configs/

# Expose Kratos HTTP port
EXPOSE 8000

ENTRYPOINT ["./orion-bot", "-conf", "configs"]
