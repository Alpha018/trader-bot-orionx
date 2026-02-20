# Build stage
FROM golang:1.22-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o orion-bot ./cmd/orionx-marketdata/main.go

# Final stage
FROM alpine:latest

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

COPY --from=builder /app/orion-bot .
COPY configs/ ./configs/

# Expose Kratos HTTP port
EXPOSE 8001

ENTRYPOINT ["./orion-bot", "-conf", "configs"]
