.PHONY: dev down logs migrate-up migrate-down generate test lint build seed

dev:
	cd ops && docker compose up -d

down:
	cd ops && docker compose down

logs:
	cd ops && docker compose logs -f

migrate-up:
	docker compose -f ops/docker-compose.yml exec backend-api goose -dir /app/migrations postgres "postgres://${DB_USER}:${DB_PASSWORD}@postgres:5432/${DB_NAME}?sslmode=disable" up

migrate-down:
	docker compose -f ops/docker-compose.yml exec backend-api goose -dir /app/migrations postgres "postgres://${DB_USER}:${DB_PASSWORD}@postgres:5432/${DB_NAME}?sslmode=disable" down

generate:
	cd backend && sqlc generate

test:
	cd backend && go test ./...
	cd mobile && flutter test

lint:
	cd backend && golangci-lint run
	cd mobile && flutter analyze

build:
	cd ops && docker compose build

seed:
	@echo "Seed not implemented yet"
