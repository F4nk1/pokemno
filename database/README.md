# Modelo relacional y migraciones — `pokemno` (PostgreSQL + Goose)

Diseño normalizado pensado para crecer con cambios mínimos:

- **Multi-run Randomlocke nativo:** un mismo usuario (`users`) puede tener un personaje independiente (`characters`) por cada sala/temporada (`rooms`).
- **Reglas Locke en BD:**
  - `pokemon_instances.location = 'graveyard'` requiere `dead_at IS NOT NULL` (y viceversa) para el cementerio.
  - `character_route_encounters` tiene `PRIMARY KEY (character_id, map_id)` para garantizar el 1er encuentro por ruta.
  - Índices únicos parciales (`uq_pokemon_party_slot`, `uq_pokemon_pc_slot`) impiden slots duplicados en equipo (`0..5`) o PC.
- **Sin blobs JSON para datos relacionales críticos:** los movimientos viven en `pokemon_moves` y los intercambios en `trades` usan FKs reales a `pokemon_instances`.
- **Catálogos estáticos fuera de SQL:** `species`, `moves`, `abilities`, `items` y `type_chart` (Gen 1–9 + Megas) se cargan desde JSON inmutables en memoria en Go (`backend/data/`) para evitar JOINs innecesarios y facilitar traducciones (`es`/`en`).

```mermaid
erDiagram
    users ||--o{ sessions : "authenticates"
    users ||--o{ characters : "plays"
    rooms ||--o{ characters : "hosts"
    characters ||--o{ pokemon_instances : "owns"
    pokemon_instances ||--o{ pokemon_moves : "knows"
    characters ||--o{ character_items : "carries"
    characters ||--o{ character_flags : "tracks"
    characters ||--o{ character_badges : "earns"
    characters ||--o{ character_route_encounters : "locks"
    characters ||--o{ character_pokedex : "registers"
    characters ||--o{ character_starters : "rolls"
    rooms ||--o{ trades : "runs"
    rooms ||--o{ chat_messages : "stores"
    rooms ||--o{ feed_events : "emits"
```

## Migraciones versionadas (`goose`)

El esquema se gestiona únicamente mediante migraciones versionadas en `database/migrations/` con control de estado en la tabla `goose_db_version` de PostgreSQL (`-- +goose Up` / `-- +goose Down`):

- `00001_initial_schema.sql`: extensiones (`pgcrypto`, `citext`), tablas base, restricciones e índices.
- `00002_phase7_friendship_and_indexes.sql`: columna `friendship` en `pokemon_instances` e índice compuesto en `character_flags`.

### Comandos

```bash
# Aplicar todas las migraciones pendientes (seguro en entornos existentes)
make db-migrate

# Consultar estado actual de migraciones en PostgreSQL
make db-status

# Alias de inicialización segura (aplica migraciones pendientes sin borrar datos)
make db-setup

# SOLO DESARROLLO: borra y recrea la base de datos desde cero y aplica migraciones
make db-reset
```

`database/migrate.sh` utiliza el binario `goose` del sistema si está instalado, o automáticamente el runner Go embebido (`backend/cmd/migrate`, basado en `github.com/pressly/goose/v3`). En Docker Compose (`docker-compose.yml`), el servicio one-shot `migrate` ejecuta `/app/pokemno-migrate up` antes de arrancar el backend.
