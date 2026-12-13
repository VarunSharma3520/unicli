.PHONY: build run run-help test vet check validate fmt tidy clean all help

build:
	@go build -o ./bin/unicli ./cmd/unicli/main.go

run-help: build
	@./bin/unicli --help

run: build
	@./bin/unicli 

test:
	@go test ./...

vet:
	@go vet ./...

check: vet test

validate:
	@go run ./cmd/valid_ir registry/*/

fmt:
	@gofmt -w ./cmd ./internal

tidy:
	@go mod tidy

clean:
	@rm -rf ./bin

all: validate check build

