.PHONY: build lint fmt run deps up down logs image

COMPOSE = docker compose -f deploy/compose.yaml

build:
	go build -trimpath -o bin/market ./cmd/market

lint:
	golangci-lint run ./...

fmt:
	golangci-lint fmt

run:
	set -a && . deploy/.env && set +a && go run ./cmd/market

deps:
	$(COMPOSE) up -d --wait postgres redis mongo

up:
	$(COMPOSE) up -d --wait --build

down:
	$(COMPOSE) down

logs:
	$(COMPOSE) logs -f market

image:
	docker build -t market:local .
