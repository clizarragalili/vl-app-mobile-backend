.PHONY: up down dev dev-local build logs swagger tidy test

up:
	docker compose up -d --build

dev:
	docker compose up --build api

dev-local:
	docker compose --profile local-db up --build api postgres

down:
	docker compose down

build:
	docker compose build

logs:
	docker compose logs -f api

swagger:
	docker compose run --rm api sh -c "go install github.com/swaggo/swag/cmd/swag@latest && swag init -g cmd/api/main.go -o docs --parseDependency --parseInternal"

tidy:
	docker compose run --rm api go mod tidy

test:
	docker compose run --rm api go test ./...
