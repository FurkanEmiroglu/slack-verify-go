.PHONY: test lint fmt build clean help

help: ## Display this help screen
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

test: ## Run tests
	go test -v -race -coverprofile=coverage.out ./...

coverage: test ## Run tests with coverage report
	go tool cover -html=coverage.out

lint: ## Run linters
	golangci-lint run

fmt: ## Format code
	gofmt -s -w .
	goimports -w .

build: ## Build the library
	go build -v ./...

clean: ## Clean build artifacts
	rm -f coverage.out

install-tools: ## Install development tools
	go install golang.org/x/tools/cmd/goimports@latest
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

mod-tidy: ## Tidy go modules
	go mod tidy

ci: lint test build ## Run CI checks locally
