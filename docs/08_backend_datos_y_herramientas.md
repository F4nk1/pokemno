# 08 — Backend Go (P01–P12), Catálogo `data/`, Recursos `assets_raw/` y `tools/`

> **Propósito:** Documentar con precisión forense todo lo construido en el motor de dominio Go, el catálogo JSON `data/`, los originales `assets_raw/`, los generadores de `tools/`, la cobertura actual de pruebas, el alcance FRLG y los puntos de auditoría pendientes.

---

## 1. Backend Go (`backend/internal/`) — Inventario Real (`353` archivos `.go`)

- **Módulo:** `github.com/F4nk1/pokemno/backend` (`go 1.27.5` en `backend/go.mod` y `go.work`).
- **Arquitectura respetada:** **Propuesta A** (`docs/06_fase2_arquitectura_y_mapa_modulos_MODIFICADO_propuesta_A.md`) + DAG estricto de `pbh_src_include_go_package_map(1).txt`, **cero globales mutables exportadas** (`^var [A-Z]`).

### Distribución exacta por subsistema
| Subsistema | Fase(s) | Archivos `.go` | Responsabilidad y notas clave |
|---|---|---:|---|
| `constants/` | P01 | 106 | Única fuente de verdad para enums/IDs tipados de `include/constants/`. Incluye 6 archivos `*_gen.go` de `pbh-world-data` y 2 hallazgos FRLG (`fame_checker.go`, `trainer_tower.go`, ver §6). |
| `config/` | P02 | 17 | Reglas configurables de `include/config/` y toggles generacionales. |
| `core/` | P03 | 6 | Primitivas puras (`rng/`, `mathutil/`) sin dependencias internas. |
| `gamedata/` | P04 + Bloque A | 21 | `model/`, `loader/` (`DisallowUnknownFields`, SHA-256, `MergePatch` RFC 7396), `catalog/` (`CatalogSnapshot.Validate()`), `text/`. Incluye `loader_a1..a5_test.go`. |
| `mon/` | P05 | 20 | `entity/`, `growth/`, `breeding/`, `storage/` (PC), `pokedex/`. |
| `economy/` | P06 | 11 | `bag/`, `shop/` (XOR de memoria GBA descartado), `trade/`. |
| `battle/` | P07 | 46 | `state/`, `engine/` (unifica engine + effects + gimmicks + `scripts_gen.go`), `ai/`, `actor/`, `setup/`. |
| `world/` | P08 | 47 | `clock/`, `encounter/`, `farming/`, `fieldops/`, `mapgrid/`, `movement/`, `secretbase/`, `state/`, `world_port.go`. |
| `scriptvm/` | P08 | 10 | Intérprete suspendible de scripts de eventos y specials de Hoenn. |
| `social/` | P08 | 15 | `events/`, `lobby/`, `tv/` (incluye hooks de TV desde combate). |
| `minigames/` | P08 | 4 | Minijuegos opcionales de Esmeralda. |
| `player/` | P09 | 8 | Identidad, perfil, Hall of Fame, Trainer Card (`gUnionRoomFacilityClasses` ubicada en `player/trainer_card.go`), tiempo de juego. |
| `persistence/` | P09 | 6 | Contratos ACID `PlayerSaveRepository`, snapshots (`save.go`, `load_save.go`, `reload_save.go`, `snapshot.go`) y `MemorySaveStore` (Opción A acordada; sin adaptador SQL aún). |
| `frontier/` | P10 | 16 | Las 7 instalaciones del Frente Batalla + Battle Tents + Apprentice + Trainer Hill. |
| `contest/` | P11 | 10 | Concursos, Pokécubos, Licuabayas, PokéNav Condiciones (Go puro, con `default_winners.json` movido luego en Bloque A Opción B1). |
| `testutil/` | P12 | 10 | Arnés de pruebas, RNG riggeado, debug no visual y suites de integración P01–P11 + catálogo real. |
| **Total** | **P01–P12** | **353** | **Motor de juego Esmeralda 100 % portado; falta capa de servidor MMO (`cmd/server`) y BD (`database/`).** |

### Puertos de desacoplo (`*Port` y repositorios listos para el futuro servidor)
- `backend/internal/battle/state/ports.go`
- `backend/internal/world/state/ports.go` y `backend/internal/world/world_port.go`
- `backend/internal/player/ports.go`
- `backend/internal/frontier/ports.go`
- `backend/internal/contest/ports.go`
- `backend/internal/persistence/repository.go` (hoy respaldado solo por `MemorySaveStore` en `memory_store.go`).

---

## 2. Bloque A — Catálogo Modular de Datos (`data/`, commit `b325b97`)

- **Total verificado:** **85 archivos `.json`** (`84` archivos de datos registrados con hash SHA-256 en `data/manifest.json` + el propio `manifest.json`).
- **Formato:** JSON modular espejo de PBH (sin Protobuf, sin monolitos gigantes).
- **Auditoría forense completada:**
  - `0` bytes inventados o predichos por IA; toda la data y las tildes en español provienen directamente de PBH real.
  - Se detectaron y corrigieron 2 faltantes reales + 1 tabla de hablantes: `gBattleStringsTable` completo en `data/i18n/es/battle.json`, `data/items/item_effects.json` y `speaker_names.h`.
  - Se aplicó la **Opción B1**, moviendo a JSON los 2 archivos con contenido/textos de NPC (`data/social/ingame_trades.json` y `data/contest/default_winners.json`).

### Inventario exacto de `data/`
| Carpeta / Archivo | Archivos `.json` | Contenido |
|---|---:|---|
| `data/species/` | 13 | `gen_1..9_families.json`, `form_changes.json`, `fusions.json`, `pokedex_orders.json`, `special.json` |
| `data/learnsets/` | 13 | `level_up/gen_1..9.json`, `egg_moves.json`, `teachable_learnsets.json`, `tutor_moves.json`, etc. |
| `data/moves/` | 11 | `gen_1..9.json`, `move_effects.json`, `special.json` |
| `data/items/` | 9 | `pocket_{items,pokeballs,berries,tm_hm,key_items}.json`, `berries.json`, `hold_effects.json`, `item_effects.json`, `apricorn_trees.json` |
| `data/frontier/` | 7 | `mons.json`, `trainers.json`, `apprentices.json`, `battle_tents.json`, `exchange_corner.json`, `pyramid_wild_mons.json`, `trainer_hill.json` |
| `data/i18n/es/` | 5 | Textos en español de PBH (`battle.json` con `gBattleStringsTable`, `speaker_names`, etc.) |
| `data/world/` | 5 | `maps.json` (503 mapas Emerald), `layouts.json` (408 layouts), `tilesets.json`, `region_map.json`, `multichoice.json` |
| `data/social/` | 4 | `easy_chat.json`, `ingame_trades.json`, `lilycove_lady.json`, `match_call.json` |
| `data/trainers/` | 4 | `trainers.json`, `trainer_classes.json`, `battle_partners.json`, `pool_rules.json` |
| `data/contest/` | 3 | `effects.json`, `opponents.json`, `default_winners.json` |
| `data/scripts/` | 2 | `overworld_scripts.json`, `strings.json` |
| `data/abilities/`, `natures/`, `types/`, `decorations/`, `battle_environments/`, `follower_messages/`, `wild_encounters/`, `heal_locations.json`, `manifest.json` | 9 | 1 archivo por dominio + manifiesto SHA-256 |
| **Total** | **85** | **Validados por Go (`backend/internal/gamedata/loader`) y Kotlin (`RealCatalogParityTest`)** |

### Los 4 casos técnicos de `src/data/` que permanecen intencionalmente en Go
1. `src/data/gimmicks.h` → `battle/engine/gimmicks.go` (punteros a funciones ejecutables, no datos).
2. `src/data/pokemon/experience_tables.h` → `gamedata/model/species.go` (`DefaultExperienceTables`, 6 fórmulas matemáticas cerradas sobreescribibles en `CatalogSnapshot`).
3. `src/data/pokemon/trainer_class_lookups.h` → `mon/entity/pokemon.go` (mapeo interno fijo `FacilityClass → TrainerClass`).
4. Tablas de Kyurem en `form_change_table_pointers.h` → `gamedata/model/species.go` (4 pares fijos de movimientos).

*(Los demás archivos gráficos/audio de `src/data/` — `egg_data.h`, `item_icon_table.h`, `wallpapers.h`, `bard_music/`, etc. — pertenecen al cliente y se resuelven desde `assets_raw/` en la fase visual.)*

---

## 3. Bloque B — Recursos Originales Congelados (`assets_raw/`)

- **Estado:** copia exacta (`cp -a`) de los recursos originales Emerald de PBH, **ignorada por Git** en `.gitignore` (`assets_raw/`).
- **Integridad verificada:** `22,357 / 22,357` archivos comprobados por SHA-256 contra PBH (`0` diferencias, `0` archivos convertidos).

| Carpeta | Archivos | Tamaño real | Contenido y exclusiones |
|---|---:|---:|---|
| `assets_raw/graphics/` | 18,765 | 9.61 MB | 65 carpetas Emerald intactas (`pokemon/`, `items/`, `trainers/`, `object_events/`, `battle_*`, `types/`, `interface/`, `text_window/`, etc.). Excluidas 6 carpetas FRLG (`credits_frlg`, `intro_frlg`, `oak_speech`, `seagallop`, `ss_anne`, `title_screen_frlg`) y 5 de hardware/debug GBA (`berry_fix`, `crash_screen`, `reset_rtc_screen`, `wireless_status_screen`, `expansion_intro`). |
| `assets_raw/tilesets/` | 1,515 | 0.90 MB | 68 tilesets Emerald (`3 primary`: `general`, `building`, `secret_base` + `65 secondary`, excluidos todos los `*_frlg`) + `graphics.inc`. |
| `assets_raw/sound/` | 2,077 | 20.99 MB | Todo `sound/` de PBH: `1,161` `cries/*.wav`, `420` `.mid`, `110` `.s`, `195` `voicegroups/*.inc`, tablas de canciones y gritos. |
| **Total** | **22,357** | **31.50 MB** | **Fuente congelada para futuras conversiones puntuales en el cliente.** |

### Estrategia acordada para conversiones futuras (`assets_raw/` → `client/assets/`)
- **Sprites (`graphics/`):** convertir puntualmente a PNG RGBA (índice `0` transparente + variantes `shiny` aplicando `.pal`), usar `TexturePacker` oficial solo en packs chicos (UI/ítems/NPCs) y carga bajo demanda + caché LRU para Pokémon.
- **Tilesets (`tilesets/`):** hornear en micro-utilidad dedicada a `bottom.png` + `top.png` + `anim/` + `tileset.json` por cada uno de los 68 tilesets 16×16 (sin `.tmx` innecesario; los mapas/blockdata ya están en `data/world/{maps,layouts}.json`).
- **BGM y SFX (`sound/songs/`):** exportación única a `.ogg` Vorbis vía `agbplay` (motor M4A exacto, cubre tanto los 420 `.mid` como los 110 `.s` y conserva `LOOPSTART`/`LOOPLENGTH`).
- **Gritos (`cries/*.wav` — ambas alternativas acordadas):** usar los `1,161` `.wav` originales directamente durante el desarrollo en LibGDX y evaluar/afinar su conversión a `.ogg` al empaquetar para producción.

---

## 4. Auditoría de `tools/` (en Pausa hasta Decisión Final)

Existen **5 herramientas Go** independientes registradas en `go.work` (`22` archivos `.go`, `15,456` líneas):

| Herramienta | Archivos / Líneas | Rol real |
|---|---:|---|
| `tools/pbh-battle-scripts/` | 1 / 2,170 | Genera `battle/state/script_ids_gen.go` y `battle/engine/scripts_gen.go` desde `battle_scripts_*.s`. |
| `tools/pbh-world-data/` | 1 / 1,650 | Genera 6 `*_gen.go` en `constants/` (`map_groups`, `layouts`, `map_event_ids`, `region_map_sections`, `heal_locations`, `script_commands`) y datos de mundo. |
| `tools/pbh-overworld-scripts/` | 1 / 2,475 | Compila scripts de eventos de los 503 mapas Emerald para `scriptvm`. |
| `tools/pbh-frontier-data/` | 1 / 2,062 | Extrae/verifica los 10 headers del Frente Batalla (`--check`). |
| `tools/pbh-catalog/` | 18 / 7,099 | Extractor modular A1–A5 que genera y valida (`-check`) los 85 JSON de `data/` + `manifest.json`. |

> **Estado acordado:** no se modifica ni elimina `tools/` todavía; el usuario decidirá al cierre si conservarlas, reubicarlas o retirarlas.

---

## 5. Cobertura Actual de Tests Go y Pendiente del Punto 4

- **Tests hoy en `backend/`:** `15` funciones `Test*` en **2 paquetes** (todas pasan con `go test ./...`):
  - `backend/internal/gamedata/loader/`: `loader_a1_test.go`, `loader_a2_test.go`, `loader_a3_test.go`, `loader_a4_test.go`, `loader_a5_test.go`.
  - `backend/internal/testutil/`: `core_mon_economy_test.go`, `battle_integration_test.go`, `world_script_integration_test.go`, `player_persistence_frontier_contest_test.go`, `real_catalog_test.go`.
- **Brecha:** los otros `35` paquetes de `backend/internal/` muestran `[no test files]` (sus pruebas de desarrollo durante P01–P11 fueron efímeras en `/tmp`, por decisión de concentrar pruebas de integración en `testutil/`).
- **Pendiente (Punto 4):** definir la estrategia para portar casos de regresión de `Pokeemerald-Base-Hispana/test/` sobre `backend/internal/testutil/` usando el catálogo real de `data/` (combate, habilidades, movimientos, crianza, capturas, Frente y scripts).

---

## 6. Marcas de Revisión IA y Alcance FRLG (`pbh_src_include_go_package_map(1).txt`)

- **Líneas totales del mapa de control:** `1,055` (`406` entradas `[descartar]`).
- **Marcas de revisión humana pendiente:** **`623` entradas** con `--- cuidado revisar por ser implementacion de IA`.
- **Alcance FRLG (`[frlg-pendiente]` — `20` archivos de PBH excluidos):**
  - Datos: `trainers_frlg.party`, `trainer_tower_sets.c`.
  - Lógica `.c`/`.h`: `battle_controller_oak_old_man.c`, `fame_checker.{c,h}`, `hall_of_fame_frlg.{c,h}`, `seagallop.c`, `ss_anne.c`, `trainer_fan_club.c`, `trainer_tower.{c,h}`, `vs_seeker.{c,h}`.
  - Constantes `include/constants/`: `flags_frlg.h`, `metatile_behaviors_frlg.h`, `seagallop.h`, `vars_frlg.h`, `fame_checker.h`, `trainer_tower.h`.
  - **Micro-hallazgo registrado en auditoría (`MAP_MISMATCH`):** existen dos archivos en `backend/internal/constants/` (`fame_checker.go` con 20 constantes y `trainer_tower.go` con 51 constantes) cuyas cabeceras están marcadas `[frlg-pendiente]`; queda pendiente decidir si se eliminan por consistencia con la exclusión FRLG o se conservan documentados.
