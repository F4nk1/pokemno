BACKEND_DIR=backend
CLIENT_DIR=client
DB_SCRIPT=./database/PokeData.sh
COMPOSE=docker compose
PYTHON=python3
JAVA21_HOME?=/usr/lib/jvm/java-21-openjdk

.DEFAULT_GOAL := help
.PHONY: help sync-vendor db-sql db-setup db-migrate run test build test-client test-all \
        extract assets proto verify-data \
        docker-up docker-down docker-reset docker-logs

help:
	@echo "Targets:"
	@echo "  sync-vendor  - Clone/checkout pinned vendor/Pokeemerald-Base-Hispana commit"
	@echo "  extract      - Compile all JSON game data from vendor/Pokeemerald-Base-Hispana"
	@echo "  assets       - Export sprites, maps, manifests, and OGG/WAV audio from vendor/"
	@echo "  proto        - Regenerate Go bindings and run Gradle :core:generateProto for Java"
	@echo "  verify-data  - Run data & asset integrity checks (tools/verify_gamedata.py)"
	@echo "  db-sql       - Generate database/PokeData.sql from database/tables/*.sql"
	@echo "  db-setup     - Generate PokeData.sql and recreate PostgreSQL DB from zero"
	@echo "  db-migrate   - Apply idempotent SQL migrations without wiping live data"
	@echo "  run          - Run Go backend locally"
	@echo "  test         - Run Go backend unit tests"
	@echo "  test-client  - Run LibGDX Kotlin client tests & compile lwjgl3"
	@echo "  test-all     - Run verify-data, Go tests/build, and Kotlin client tests/compile"
	@echo "  build        - Build Go binary"
	@echo "  docker-up    - Generate PokeData.sql and start PostgreSQL + Go API"
	@echo "  docker-down  - Stop Docker Compose stack"
	@echo "  docker-reset - Wipe DB volume, regenerate SQL, and start fresh"
	@echo "  docker-logs  - Follow Docker Compose logs"

sync-vendor:
	@chmod +x tools/sync_vendor.sh
	@./tools/sync_vendor.sh

extract:
	@$(PYTHON) tools/extract_hispana_data.py
	@$(PYTHON) tools/extract_trainers.py

assets:
	@$(PYTHON) tools/export_resource_pack.py
	@$(PYTHON) tools/export_world_assets.py
	@$(PYTHON) tools/generate_audio.py

proto:
	@PATH="$$HOME/go/bin:$$PATH" protoc \
		-I proto \
		--go_out=backend/internal/proto --go_opt=paths=source_relative \
		proto/pokemno.proto
	@JAVA_HOME=$(JAVA21_HOME) ./$(CLIENT_DIR)/gradlew -p $(CLIENT_DIR) :core:generateProto --no-daemon

verify-data:
	@$(PYTHON) tools/verify_gamedata.py

db-sql:
	@chmod +x $(DB_SCRIPT)
	@$(DB_SCRIPT)

db-setup:
	@chmod +x $(DB_SCRIPT)
	@$(DB_SCRIPT) --apply

db-migrate:
	@chmod +x ./database/migrate.sh
	@./database/migrate.sh

run:
	@cd $(BACKEND_DIR) && go run ./cmd/server

test:
	@cd $(BACKEND_DIR) && go test -v -count=1 ./...

build:
	@cd $(BACKEND_DIR) && CGO_ENABLED=0 go build -o bin/pokemno-api ./cmd/server

test-client:
	@JAVA_HOME=$(JAVA21_HOME) ./$(CLIENT_DIR)/gradlew -p $(CLIENT_DIR) :core:test :lwjgl3:compileKotlin --no-daemon

test-all: verify-data test build test-client

docker-up: db-sql
	@$(COMPOSE) up -d --build

docker-down:
	@$(COMPOSE) down

docker-reset: db-sql
	@$(COMPOSE) down -v
	@$(COMPOSE) up -d --build

docker-logs:
	@$(COMPOSE) logs -f
