# Modelo relacional y flujo declarativo — `pokemno` (PostgreSQL)

Esquema SQL declarativo modular (estilo `educca`) compuesto por tablas (`database/tables/`) y funciones PL/pgSQL atómicas (`database/functions/`), consolidadas en `database/PokeData.sql` mediante `database/PokeData.sh`.

## Principios de diseño y paridad con `Pokeemerald-Base-Hispana` (PBH)

- **Multi-run Randomlocke nativo:** un mismo usuario (`users`) puede tener un personaje independiente (`characters`) por cada sala/temporada (`rooms`).
- **Paridad de estado PBH:**
  - `characters` persiste `surfing`, `biking`, `repel_steps`, `repel_item_id`, `escape_map_id/x/y`, `registered_item_id` y `play_time_seconds` (sin `avatar_id` redundante).
  - `pokemon_instances` incluye `friendship`, `ot_character_id`, `ot_name`, `ability_slot`, `ball_item_id`, `met_level`, `death_map_id` y `death_cause`.
  - `pokemon_moves` incluye `pp_ups` (`0..3`) y unicidad `UNIQUE (pokemon_id, move_id)`.
- **Reglas Locke e integridad en PostgreSQL:**
  - `pokemon_instances.location = 'graveyard'` requiere `dead_at IS NOT NULL` (y viceversa).
  - `character_route_encounters` usa `PRIMARY KEY (character_id, encounter_zone)` agrupando pisos de una misma cueva; los encuentros bajo *Shiny Clause* nunca queman la zona.
  - Índices únicos parciales en equipo (`uq_pokemon_party_slot`), PC (`uq_pokemon_pc_slot`), inicial elegido (`uq_char_starters_chosen`) y Pokémon ofrecidos en intercambios activos (`uq_trades_active_initiator_mon`, `uq_trades_active_partner_mon`).
  - `character_flags` usa `idx_character_flags_key_prefix` con `text_pattern_ops` para prefijos (`LIKE 'visited:%'`) sin duplicar la PK.
  - Registros históricos en `hall_of_fame` y `pvp_matches`.
- **Operaciones críticas en PL/pgSQL (`database/functions/`):**
  - `01_pokemon_capture.sql`: `fn_pokemon_capturar`, `fn_starter_elegir`
  - `02_party_pc.sql`: `fn_pokemon_swap_party`, `fn_pokemon_mover_pc`, `fn_pokemon_enviar_cementerio`
  - `03_items_shop.sql`: `fn_item_consumir`, `fn_item_otorgar`, `fn_shop_comprar`
  - `04_trades.sql`: `fn_trade_abrir`, `fn_trade_ofrecer`, `fn_trade_completar`
  - `05_locke_progress.sql`: `fn_ruta_bloquear`, `fn_medalla_otorgar`, `fn_personaje_guardar_estado`, `fn_pokemon_actualizar_amistad`, `fn_personaje_guardar_repelente`
  - `06_social_hof.sql`: `fn_pvp_registrar_resultado`, `fn_hall_of_fame_registrar`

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
    rooms ||--o{ hall_of_fame : "inducts"
    rooms ||--o{ pvp_matches : "logs"
```

## Uso

```bash
# Consolidar tables/*.sql + functions/*.sql en database/PokeData.sql
make db-sql

# Generar PokeData.sql y recrear la BD PostgreSQL desde cero usando backend/.env
make db-setup

# En Docker Compose, ./database/PokeData.sql se monta en /docker-entrypoint-initdb.d/01_pokedata.sql
make docker-up
```
