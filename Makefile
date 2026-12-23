GOCMD = go
GOLINT = golint

.DEFAULT_GOAL := build

fmt:
	$(GOCMD) fmt ./... 
.PHONY: fmt

lint: fmt
	$(GOCMD) ./... 
.PHONY: lint

vet: fmt
	$(GOCMD) vet ./... 
.PHONY: vet

build: vet
	$(GOCMD) build ./cmd/api/
.PHONY: build

run: vet
	$(GOCMD) run ./cmd/api/main.go
.PHONY: run

