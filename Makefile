-include .env
export

.PHONY: up test phonebook-run postgres-up phonebook-up migrate-up

up:
	@docker compose up --build -d

down:
	@docker compose down

postgres-up:
	@docker compose up -d phonebook-postgres

phonebook-up:
	@docker compose up --build -d phonebook-app

phonebook-down:
	@docker compose stop phonebook-app

postgres-down:
	@docker compose stop phonebook-postgres

phonebook-run:
	@go run ./phonebook-app/cmd/phonebook

migrate-up:
	@docker compose run --rm phonebook-postgres-migrate

migrate-down:
	@docker compose run --rm phonebook-postgres-migrate -path /migrations -database 'postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@phonebook-postgres:5432/${POSTGRES_DB}?sslmode=disable' down 1

migrate-create:
	@docker compose run --rm phonebook-postgres-migrate create -ext sql -dir /migrations -seq '$(seq)'

test:
	go test ./...
