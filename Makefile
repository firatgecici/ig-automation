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
	@echo "→ Syncing files to NAS..."
	tar czf - --exclude='.git' --exclude='bin' --exclude='.claude' --exclude='._*' . \
	  | ssh -i ~/.ssh/id_ed25519_ugreen_nas -o ControlPath=none $(NAS_HOST) \
	    "tar xzf - -C $(NAS_DIR)/" 2>&1 | grep -v "post-quantum\|WARNING\|openssh\|LIBARCHIVE"
	@echo "→ Building and restarting containers..."
	$(NAS_SSH) $(NAS_HOST) "cd $(NAS_DIR) && docker compose up -d --build" 2>&1 | tail -12
	@sleep 2
	@curl -s -o /dev/null -w "healthz: %{http_code}\n" http://192.168.2.131:8080/healthz
