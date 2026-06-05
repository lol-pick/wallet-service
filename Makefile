.PHONY: help build run test test-unit lint lint-fix fmt up down logs tidy

help:
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-12s\033[0m %s\n", $$1, $$2}'

build: 
	go build -o bin/wallet ./cmd/wallet

run: 
	go run ./cmd/wallet

test: 
	go test ./... -race -count=1

test-unit: 
	go test ./internal/domain/... ./internal/usecase/... ./internal/adapter/httpapi/... ./internal/infra/... -race -count=1

lint: 
	golangci-lint run ./...

lint-fix: 
	golangci-lint run --fix ./...
	golangci-lint fmt ./...

fmt: 
	golangci-lint fmt ./...

tidy: 
	go mod tidy

up: 
	docker compose up --build -d
	@echo "App: http://localhost:8080  Postgres: localhost:5433"

down: 
	docker compose down

logs: 
	docker compose logs -f app