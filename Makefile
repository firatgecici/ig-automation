-include .env
export

NAS_SSH := ssh -i ~/.ssh/id_ed25519_ugreen_nas -o BatchMode=yes -o ControlPath=none
NAS_HOST := firatserengecici@192.168.2.131
NAS_DIR  := /volume1/docker/ig-automation

.PHONY: run build sqlc-gen migrate-up migrate-down docker-up docker-down docker-logs deploy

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

deploy:
	@echo "→ Packaging files..."
	@tar czf /tmp/ig-automation-deploy.tar.gz --exclude='.git' --exclude='bin' --exclude='.claude' --exclude='._*' .
	@echo "→ Uploading to NAS..."
	@cat /tmp/ig-automation-deploy.tar.gz | $(NAS_SSH) $(NAS_HOST) "cat > $(NAS_DIR)/deploy.tar.gz"
	@$(NAS_SSH) $(NAS_HOST) "cd $(NAS_DIR) && tar xzf deploy.tar.gz && rm deploy.tar.gz"
	@echo "→ Building and restarting containers..."
	$(NAS_SSH) $(NAS_HOST) "cd $(NAS_DIR) && docker compose up -d --build --force-recreate" 2>&1 | tail -12
	@sleep 3
	@curl -s -o /dev/null -w "healthz: %{http_code}\n" http://192.168.2.131:8080/healthz
