.PHONY: help init swagger build run docker-up docker-down docker-logs lint test

BINARY   = subscription-service
MODULE   = github.com/effectivemobile/subscription-service
MAIN     = ./cmd/api
DOCS_OUT = docs

help: ## Show this help message
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2}'

init: ## Download modules and generate go.sum (run once after clone)
	go mod tidy
	go mod download

swagger: ## Regenerate Swagger docs
	@which swag > /dev/null 2>&1 || go install github.com/swaggo/swag/cmd/swag@latest
	swag init -g cmd/api/main.go -o $(DOCS_OUT) --parseDependency

build: swagger ## Build the binary
	CGO_ENABLED=0 go build -trimpath -ldflags="-w -s" -o $(BINARY) $(MAIN)

run: swagger ## Run locally (requires a running Postgres)
	go run $(MAIN)

docker-up: ## Build image and start all services via docker compose
	docker compose up --build

docker-down: ## Stop and remove containers
	docker compose down

docker-logs: ## Tail service logs
	docker compose logs -f app

lint: ## Run golangci-lint
	@which golangci-lint > /dev/null 2>&1 || \
		curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $(go env GOPATH)/bin
	golangci-lint run ./...

test: ## Run unit tests
	go test -race -count=1 ./...
