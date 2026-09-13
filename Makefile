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

