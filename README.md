# PokeMNO

Juego multijugador de Pokémon ambientado en la región de **Hoenn** (con soporte de mecánicas y catálogo Gen 1–9 + Megaevoluciones), modo **Randomlocke** cooperativo/competitivo por salas, combates salvajes/entrenadores/PvP, intercambios en tiempo real y chat/feed social.

## Arquitectura general

```mermaid
flowchart LR
    PBH["vendor/Pokeemerald-Base-Hispana"] -->|Python tools| Data["backend/data/*.json\nclient/assets/pack/*"]
    Proto["proto/pokemno.proto"] -->|protoc-gen-go| GoPB["backend/internal/proto/pokemno.pb.go"]
    Proto -->|Gradle protobuf plugin| JavaPB["client/core/build/generated/source/proto"]
    Client["Cliente Kotlin / LibGDX\n(Desktop LWJGL3 + Android)"] <-->|REST + WebSocket Protobuf| Backend["Backend Go\n(HTTP + WS Hub + Battle Engine)"]
    Backend <--> DB[("PostgreSQL 17")]
    Data --> Backend
    Data --> Client
```

- **Backend (`backend/`)**: Servidor en **Go** con layout idiomático (`cmd/server` + `internal/*`), API REST (`gorilla/mux`), autenticación JWT, WebSocket en tiempo real (`coder/websocket` + Protobuf binario), motor de combate (`internal/battle`), servicios de casos de uso (`internal/service`), aleatorizador determinista por semilla (`internal/randomizer`) y persistencia en **PostgreSQL** (`pgx/v5`).
- **Cliente (`client/`)**: Aplicación multiplataforma en **Kotlin + LibGDX** con módulo compartido (`:core`), lanzador Desktop (`:lwjgl3`) y lanzador móvil (`:android`). Genera los bindings Java de Protobuf en tiempo de compilación mediante el plugin `com.google.protobuf` de Gradle.
- **Contrato (`proto/pokemno.proto`)**: Esquema Protobuf v3 único para toda la mensajería WebSocket en tiempo real.
- **Base de datos (`database/`)**: Esquema SQL modular (`database/tables/*.sql`), script consolidador (`PokeData.sh`) y migraciones idempotentes (`database/migrations/`).
- **Pipeline de datos y assets (`tools/`)**: Scripts en Python que extraen especies, movimientos, objetos, entrenadores, mapas, sprites y audio desde `vendor/Pokeemerald-Base-Hispana` (PBH).

## Prerrequisitos

- **Go** `1.27+` (y `protoc-gen-go` en `$HOME/go/bin` si regeneras bindings Go)
- **JDK 21** (`/usr/lib/jvm/java-21-openjdk`, requerido por el toolchain de Gradle)
- **Python 3.10+** (con `Pillow` / librerías estándar para extracción de assets)
- **Protobuf (`protoc`)** (solo para regenerar bindings Go; Gradle descarga `protoc` automáticamente para `:core`)
- **Docker + Docker Compose** o **PostgreSQL 17** local

## Setup paso a paso desde cero

### 1. Clonar el repositorio y configurar variables de entorno
```bash
git clone https://github.com/F4nk1/pokemno.git
cd pokemno
cp .env.example backend/.env
```

### 2. Sincronizar `vendor/Pokeemerald-Base-Hispana`
El pipeline de extracción depende de un commit fijo de [Pokeemerald-Base-Hispana](https://github.com/ivaantxo/Pokeemerald-Base-Hispana) (`74c8121ffd01a27b349975693e18537dade38b34`):
```bash
make sync-vendor
# Verificar commit activo:
./tools/sync_vendor.sh --check
```

### 3. Extraer datos, exportar assets y verificar integridad
```bash
make extract
make assets
make verify-data
```
*(Los JSON del backend en `backend/data/` ya vienen incluidos; `client/assets/pack/` se genera localmente con `make assets` y está ignorado en Git.)*

### 4. Levantar PostgreSQL y el Backend Go
Con **Docker Compose** (recomendado):
```bash
make docker-up
```
O localmente contra un PostgreSQL existente:
```bash
make db-setup
make run
```

### 5. Compilar y ejecutar el cliente Desktop (LWJGL3)
```bash
# Ejecutar tests y compilar el cliente
make test-client

# Lanzar cliente Desktop
JAVA_HOME=/usr/lib/jvm/java-21-openjdk ./client/gradlew -p client :lwjgl3:run --no-daemon

# O lanzar dos instancias para probar multijugador local
./client/run_two_desktop.sh
```

### 6. Comandos útiles del `Makefile`
- `make proto`: regenera `backend/internal/proto/pokemno.pb.go` y ejecuta `:core:generateProto` en Gradle.
- `make test`: ejecuta los tests unitarios y E2E del backend Go.
- `make test-client`: ejecuta `:core:test` y `:lwjgl3:compileKotlin`.
- `make test-all`: ejecuta `verify-data`, tests/build de Go y tests/compilación del cliente.

## Mapa de directorios

```text
pokemno/
├── Makefile                    # Automatización de extracción, proto, DB, build y tests
├── docker-compose.yml          # Stack local PostgreSQL 17 + Backend Go
├── proto/
│   └── pokemno.proto           # Contrato Protobuf v3 cliente <-> servidor
├── backend/
│   ├── cmd/server/main.go      # Entrypoint del servidor Go
│   ├── data/                   # Catálogos JSON inmutables (especies, moves, mapas, etc.)
│   └── internal/
│       ├── auth/               # JWT y hashing de contraseñas
│       ├── battle/             # Motor de combate (engine, damage, status, effects, ai, combatant, capture, field, factory, stats)
│       ├── common/             # Constantes y códigos de error
│       ├── config/             # Carga de configuración desde entorno
│       ├── database/           # Pool PostgreSQL (pgx/v5)
│       ├── gamedata/           # Carga e indexación en memoria de backend/data/ y consultas de mundo
│       ├── middleware/         # Auth, CORS, rate limiting, logging y correlation ID
│       ├── model/              # Modelos de dominio y persistencia
│       ├── proto/              # Bindings Go generados desde proto/pokemno.proto
│       ├── randomizer/         # Generador determinista para modo Randomlocke
│       ├── realtime/           # Hub WebSocket por sala y resolución de turnos PvP
│       ├── server/             # Capa pura de transporte HTTP/WS y mapeo Protobuf (ws_conn, ws_world_handlers, ws_battle_handlers, ws_views)
│       ├── service/            # Casos de uso y persistencia (world, battle, pvp, trade, social, item_use, pokemon, inventory, room, user)
│       ├── tracer/             # Logging estructurado (zap)
│       └── world/              # Lógica pura de dominio de movimiento, fases del día, PC y línea de visión de entrenadores
├── client/
│   ├── gradle/libs.versions.toml  # Catálogo único de versiones y dependencias Gradle
│   ├── assets/                 # Fuentes y pack de recursos exportado localmente
│   ├── core/                   # Arquitectura por dominio y feature (app, domain, ui, net, audio, avatar, state, feature/{auth,world,battle,party,social})
│   ├── lwjgl3/                 # Lanzador Desktop (Linux/Windows/macOS)
│   └── android/                # Lanzador Android (nativos extraídos en build-time)
├── database/
│   ├── tables/                 # DDL modular por tabla (00..15)
│   ├── migrations/             # Migraciones SQL idempotentes
│   └── PokeData.sh             # Generador/aplicador de PokeData.sql
├── tools/
│   ├── sync_vendor.sh          # Sincronización reproducible de Pokeemerald-Base-Hispana
│   ├── extract_hispana_data.py # CLI extractor de especies, moves, items y encuentros
│   ├── hispana_extract/        # Paquete modular del extractor C-preprocessor (cpp_parser, catalog, species, world)
│   ├── extract_trainers.py     # Extractor de entrenadores
│   ├── export_resource_pack.py # Exportador de sprites y UI del cliente
│   ├── export_world_assets.py  # CLI compilador de mapas, tilesets, sprites y UI
│   ├── world_export/           # Paquete modular del compilador de Hoenn (constants, tilesets, scripts, maps_compiler, sprites_ui)
│   ├── generate_audio.py       # Generador/exportador de audio OGG/WAV
│   └── verify_gamedata.py      # Validador integral de datos y assets
└── vendor/                     # Dependencias externas locales (ignorado en Git)
```
