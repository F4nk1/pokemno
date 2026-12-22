# Modelo relacional — `pokemno` (PostgreSQL)

Diseño normalizado pensado para crecer con cambios mínimos:

- **Multi-run Randomlocke nativo:** un mismo usuario (`users`) puede tener un personaje independiente (`characters`) por cada sala/temporada (`rooms`).
- **Reglas Locke en BD:**
  - `pokemon_instances.location = 'graveyard'` requiere `dead_at IS NOT NULL` (y viceversa) para el cementerio.
  - `character_route_encounters` tiene `PRIMARY KEY (character_id, map_id)` para garantizar el 1er encuentro por ruta.
  - Índices únicos parciales (`uq_pokemon_party_slot`, `uq_pokemon_pc_slot`) impiden slots duplicados en equipo (`0..5`) o PC.
- **Sin blobs JSON para datos relacionales críticos:** los movimientos viven en `pokemon_moves` y los intercambios en `trades` usan FKs reales a `pokemon_instances`.
- **Catálogos estáticos fuera de SQL:** `species`, `moves`, `abilities`, `items` y `type_chart` (Gen 1–9 + Megas) se cargarán desde JSON inmutables en memoria en Go para evitar JOINs innecesarios y facilitar traducciones (`es`/`en`).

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
    rooms ||--o{ trades : "runs"
    rooms ||--o{ chat_messages : "stores"
    rooms ||--o{ feed_events : "emits"
```

## Generar esquema consolidado

```bash
chmod +x database/PokeData.sh
./database/PokeData.sh          # Genera database/PokeData.sql
./database/PokeData.sh --apply  # Recrea DB y aplica usando backend/.env
```
