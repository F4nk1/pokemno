BACKEND_DIR=backend
CLIENT_DIR=client
MIGRATE_SCRIPT=./database/migrate.sh
COMPOSE=docker compose
PYTHON=python3
PIPELINE=PYTHONPATH=tools $(PYTHON) -m pokemno_pipeline
JAVA21_HOME?=/usr/lib/jvm/java-21-openjdk

.DEFAULT_GOAL := help
.PHONY: help sync-vendor db-setup db-migrate db-status db-reset run test build test-client test-all \
        extract assets proto verify-data verify-backend-data \
        docker-up docker-down docker-reset docker-logs

help:
	@echo "Targets:"
	@echo "  sync-vendor  - Clone/checkout pinned vendor/Pokeemerald-Base-Hispana commit"
	@echo "  extract      - Compile all JSON game data from vendor/Pokeemerald-Base-Hispana"
	@echo "  assets       - Export sprites, maps, manifests, and OGG/WAV audio from vendor/"
	@echo "  proto        - Regenerate Go bindings and run Gradle :core:generateProto for Java"
	@echo "  verify-data         - Run full data & client asset integrity checks"
	@echo "  verify-backend-data - Validate only backend/data/*.json (works on clean clones)"
	@echo "  db-setup     - Apply all versioned goose migrations safely (alias of db-migrate)"
	@echo "  db-migrate   - Apply pending PostgreSQL migrations via goose (goose_db_version)"
	@echo "  db-status    - Show PostgreSQL migration status via goose"
	@echo "  db-reset     - [DEV ONLY] Drop & recreate PostgreSQL DB from zero and run migrations"
	@echo "  run          - Run Go backend locally"
	@echo "  test         - Run Go backend unit & E2E tests"
	@echo "  test-client  - Run LibGDX Kotlin client tests & compile lwjgl3"
	@echo "  test-all     - Run verify-data, Go tests/build, and Kotlin client tests/compile"
	@echo "  build        - Build Go API & migrate binaries"
	@echo "  docker-up    - Start PostgreSQL, run goose migrations, and start Go API"
	@echo "  docker-down  - Stop Docker Compose stack"
	@echo "  docker-reset - [DEV ONLY] Wipe DB volume, run migrations, and start fresh"
	@echo "  docker-logs  - Follow Docker Compose logs"

sync-vendor:
	@chmod +x tools/sync_vendor.sh
	@./tools/sync_vendor.sh

extract:
	@$(PIPELINE) extract

assets:
	@$(PIPELINE) assets

proto:
	@PATH="$$HOME/go/bin:$$PATH" protoc \
		-I proto \
		--go_out=backend/internal/proto --go_opt=paths=source_relative \
		proto/pokemno.proto
	@JAVA_HOME=$(JAVA21_HOME) ./$(CLIENT_DIR)/gradlew -p $(CLIENT_DIR) :core:generateProto --no-daemon

verify-data:
	@$(PIPELINE) verify

verify-backend-data:
	@$(PYTHON) tools/verify_gamedata.py --backend-only

db-setup: db-migrate

db-migrate:
	@chmod +x $(MIGRATE_SCRIPT)
	@$(MIGRATE_SCRIPT) up

db-status:
	@chmod +x $(MIGRATE_SCRIPT)
	@$(MIGRATE_SCRIPT) status

db-reset:
	@chmod +x $(MIGRATE_SCRIPT)
	@$(MIGRATE_SCRIPT) --recreate-db

run:
	@cd $(BACKEND_DIR) && go run ./cmd/server

test:
	@cd $(BACKEND_DIR) && go test -v -count=1 ./...

build:
	@cd $(BACKEND_DIR) && CGO_ENABLED=0 go build -o bin/pokemno-api ./cmd/server
	@cd $(BACKEND_DIR) && CGO_ENABLED=0 go build -o bin/pokemno-migrate ./cmd/migrate

test-client:
	@JAVA_HOME=$(JAVA21_HOME) ./$(CLIENT_DIR)/gradlew -p $(CLIENT_DIR) :core:test :lwjgl3:compileKotlin --no-daemon

test-all: verify-data test build test-client

docker-up:
	@$(COMPOSE) up -d --build

docker-down:
	@$(COMPOSE) down

docker-reset:
	@$(COMPOSE) down -v
	@$(COMPOSE) up -d --build

docker-logs:
	@$(COMPOSE) logs -f
