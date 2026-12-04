.DEFAULT_GOAL := help

.PHONY: help dev build run frontend-test frontend-lint frontend-typecheck fmt lint test tidy update-deps

GOTESTSUM := go run gotest.tools/gotestsum@v1.13.0 -f testname -- ./... -race -count=1
GOLANGCI_LINT := go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0

help:
	@echo "make dev"
	@echo "	run app with hot reload (wails3 dev)"
	@echo "make build"
	@echo "	build a production app into bin/"
	@echo "make run"
	@echo "	build and run the app"
	@echo "make frontend-test"
	@echo "	run frontend tests"
	@echo "make frontend-lint"
	@echo "	run frontend lint checks (biome)"
	@echo "make frontend-typecheck"
	@echo "	typecheck the frontend"
	@echo "make fmt"
	@echo "	fix Go code format issues"
	@echo "make lint"
	@echo "	run Go lint checks"
	@echo "make test"
	@echo "	run Go tests"
	@echo "make tidy"
	@echo "	clean and tidy Go dependencies"
	@echo "make update-deps"
	@echo "	update Go dependencies"

dev:
	wails3 dev

build:
	wails3 build

run:
	@if [ ! -d frontend/dist ]; then $(MAKE) build; fi
	./bin/cure

frontend-test:
	cd frontend && npm test

frontend-lint:
	cd frontend && npm run lint

frontend-typecheck:
	cd frontend && npm run typecheck

fmt:
	$(GOLANGCI_LINT) fmt

lint:
	$(GOLANGCI_LINT) run

test:
	$(GOTESTSUM) -shuffle=on

tidy:
	go mod tidy -v

update-deps: tidy
	go get -u ./...
	go mod tidy
