# Build stage
FROM golang:1.24-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app/bot-go-realtime

# Nota: El contexto de construcción es la raíz del proyecto (.)
COPY bot-go-realtime/go.mod bot-go-realtime/go.sum ./
RUN go mod download

# Copiamos todo el contenido de bot-go-realtime (incluyendo api/)
COPY bot-go-realtime/ .

RUN go build -o orion-bot ./cmd/orionx-marketdata/main.go

# Final stage
FROM alpine:latest

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

COPY --from=builder /app/bot-go-realtime/orion-bot .
COPY bot-go-realtime/configs/ ./configs/

# Expose Kratos ports
EXPOSE 8001
EXPOSE 9000

ENTRYPOINT ["./orion-bot", "-conf", "configs"]
