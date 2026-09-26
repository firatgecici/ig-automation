-include .env
export

.PHONY: run build sqlc-gen migrate-up migrate-down docker-up docker-down docker-logs

run:
	go run ./cmd/server

build:
	go build -o bin/server ./cmd/server

sqlc-gen:
	cd internal/db && sqlc generate

migrate-up:
	migrate -path internal/db/migrations -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path internal/db/migrations -database "$(DATABASE_URL)" down 1

docker-up:
	docker compose up --build

docker-down:
	docker compose down

docker-logs:
	docker compose logs -f app
