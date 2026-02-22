.PHONY: init
# init env
init:
	go install github.com/go-kratos/kratos/cmd/kratos/v2@latest
	go install github.com/google/wire/cmd/wire@latest

.PHONY: deps
# install all go dependencies for all microservices
deps:
	@echo "Installing dependencies for shared-go..."
	cd shared-go && go mod download && go mod tidy
	@echo "Installing dependencies for bot-go-historical..."
	cd bot-go-historical && go mod download && go mod tidy
	@echo "Installing dependencies for bot-go-marketdata..."
	cd bot-go-marketdata && go mod download && go mod tidy
	@echo "Installing dependencies for bot-go-executor..."
	cd bot-go-executor && go mod download && go mod tidy
	@echo "All dependencies installed!"

.PHONY: build
# build all go executables
build:
	@echo "Building bot-go-historical..."
	cd bot-go-historical && go build -o ../bin/orionx-historical ./cmd/orionx-historical/...
	@echo "Building bot-go-marketdata..."
	cd bot-go-marketdata && go build -o ../bin/orionx-marketdata ./cmd/orionx-marketdata/...
	@echo "Building bot-go-executor..."
	cd bot-go-executor && go build -o ../bin/orionx-executor ./cmd/orionx-executor/...
	@echo "All microservices built at bin/!"

.PHONY: wire
# generate wire files for all go services
wire:
	@echo "Generating wire for bot-go-historical..."
	cd bot-go-historical/internal/bootstrap && wire
	@echo "Generating wire for bot-go-marketdata..."
	cd bot-go-marketdata/internal/bootstrap && wire
	@echo "Generating wire for bot-go-executor..."
	cd bot-go-executor/internal/bootstrap && wire
	@echo "All dependencies wired successfully!"
