.PHONY: db down demo vet

db:
	docker compose up -d --wait postgres

down:
	docker compose down

demo:
	set -a && . ./.env && set +a && go run ./cmd/demo

vet:
	go vet ./...
