.PHONY: init
# init env
init:
	go install github.com/go-kratos/kratos/cmd/kratos/v2@latest
	go install github.com/google/wire/cmd/wire@latest

.PHONY: test
# run tests
test:
	go test ./...

.PHONY: build
# build executable
build:
	go build -o ./bin/orionx-marketdata ./cmd/orionx-marketdata/...

.PHONY: run
# run app
run:
	go run ./cmd/orionx-marketdata/... -conf ./configs

.PHONY: wire
# generate wire
wire:
	cd internal/bootstrap && wire
