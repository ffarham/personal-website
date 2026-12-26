# Local development runs entirely on mocks: without GEMINI_API_KEY the API uses
# a fake LLM, so no secrets are needed.

.PHONY: setup dev dev-api dev-web test lint build docker scan

setup: ## Install git hooks and frontend dependencies
	git config core.hooksPath .githooks
	cd apps/web && npm ci

dev: ## Run API (fake LLM) and frontend together
	$(MAKE) -j2 dev-api dev-web

dev-api:
	cd apps/api && env -u GEMINI_API_KEY go run ./cmd/server

dev-web:
	cd apps/web && npm run dev

test: ## Run all tests
	cd apps/api && go vet ./... && go test -race ./...
	cd apps/web && npm run lint

lint: test

build: ## Build API binary and frontend bundle
	cd apps/api && go build -o bin/server ./cmd/server
	cd apps/web && npm run build

docker: ## Build the API image for the server's architecture
	docker build --platform linux/arm64 -t personal-website-api apps/api

scan: ## Scan the full git history for secrets
	gitleaks git --redact --no-banner .
