BACKEND_DIR=backend
CLIENT_DIR=client
DB_SCRIPT=./database/PokeData.sh
COMPOSE=docker compose
PYTHON=python3
PIPELINE=PYTHONPATH=tools $(PYTHON) -m pokemno_pipeline
JAVA21_HOME?=/usr/lib/jvm/java-21-openjdk

.DEFAULT_GOAL := help
.PHONY: help sync-vendor db-sql db-setup run test build test-client test-all \
        extract assets proto verify-data verify-backend-data \
        docker-up docker-down docker-reset docker-logs

help:
	@echo "Targets:"
	@echo "  sync-vendor         - Clone/checkout pinned vendor/Pokeemerald-Base-Hispana commit"
	@echo "  extract             - Compile all JSON game data from vendor/Pokeemerald-Base-Hispana"
	@echo "  assets              - Export sprites, maps, manifests, and OGG/WAV audio from vendor/"
	@echo "  proto               - Regenerate Go bindings and run Gradle :core:generateProto for Java"
	@echo "  verify-data         - Run full data & client asset integrity checks"
	@echo "  verify-backend-data - Validate only backend/data/*.json (works on clean clones)"
	@echo "  db-sql              - Generate database/PokeData.sql from tables/*.sql + functions/*.sql"
	@echo "  db-setup            - Generate PokeData.sql and recreate PostgreSQL DB from zero"
	@echo "  run                 - Run Go backend locally"
	@echo "  test                - Run Go backend unit & E2E tests"
	@echo "  test-client         - Run LibGDX Kotlin client tests & compile lwjgl3"
	@echo "  test-all            - Run verify-data, Go tests/build, and Kotlin client tests/compile"
	@echo "  build               - Build Go API binary"
	@echo "  docker-up           - Generate PokeData.sql and start PostgreSQL + Go API"
	@echo "  docker-down         - Stop Docker Compose stack"
	@echo "  docker-reset        - [DEV ONLY] Wipe DB volume, regenerate PokeData.sql, and start fresh"
	@echo "  docker-logs         - Follow Docker Compose logs"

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

db-sql:
	@chmod +x $(DB_SCRIPT)
	@$(DB_SCRIPT)

db-setup:
	@chmod +x $(DB_SCRIPT)
	@$(DB_SCRIPT) --apply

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
