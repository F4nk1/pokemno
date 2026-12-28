# Fase 2 (MODIFICADO — Propuesta A) — Mapa de Módulos y Adaptaciones Arquitectónicas (PBH → MMO Clean-Room)

> **AVISO — VERSIÓN MODIFICADA:** Este archivo es una copia modificada de `docs/06_fase2_arquitectura_y_mapa_modulos.md` (el original permanece intacto sin cambios). Actualiza las rutas de paquetes de `backend/internal/` a la **Propuesta A (Espejo Semántico de Subsistemas PBH)** para sincronizarlas al 100% con `pbh_src_include_go_package_map(1).txt`.

**Fuente canónica:** `https://github.com/ivaantxo/Pokeemerald-Base-Hispana` (commit `74c8121f`, inventario Fase 1 cerrado al 100%: **33,553 / 33,553** entradas).
**Regla de aislamiento:** Diseño 100% *clean-room* desde PBH hacia el stack objetivo (**Go 1.27** · **Kotlin/LibGDX** · **WebSocket + JSON** · **PostgreSQL 17**), sin heredar ni contaminarse con implementaciones previas.
**Cobertura verificada de runtime:** **120 archivos `.c` `[core]`** + **94 archivos `.c` `[extendido]`** = **214 archivos `.c`** mapeados 1-a-1 en 12 módulos (0 omisiones, 0 duplicados).

## 1. Decisiones de Stack, Fronteras de Autoridad y Estructura del Repositorio

### Decisión de Transporte y Modelos (ADR-01)
- **WebSocket + JSON con modelos nativos:** se descarta Protobuf de forma definitiva. Tanto el servidor (**Go `struct`**) como el cliente (**Kotlin `data class` + `enum` con `kotlinx.serialization`**) mantienen modelos nativos, legibles e independientes del protocolo de red.
- **Escala y foco de optimización:** para la escala prevista (~50 usuarios simultáneos), el foco técnico está en la gestión limpia de conexiones WebSocket, *interest management* por mapa/zona y sincronización incremental de deltas (no en compresión binaria prematura). La serialización se aísla detrás de una interfaz `Codec` en transporte por si métricas futuras justifican evaluar MessagePack u otro formato binario.
- **Prevención de deriva Go ↔ Kotlin sin generación de código:** los payloads WebSocket y los archivos de `data/` se documentan en `contracts/schemas/` (JSON Schema) y se validan en CI mediante *Golden Contract Tests* en `contracts/fixtures/` con decodificación estricta (`DisallowUnknownFields` en Go y `ignoreUnknownKeys = false` en Kotlin).

```text
pbh-mmo-cleanroom/
├── contracts/              # Contratos JSON Schema + Golden Fixtures (validados en CI por Go y Kotlin)
│   ├── schemas/ws/         # Envoltorio WebSocket { type, seq, payload } y payloads por dominio
│   ├── schemas/gamedata/   # Esquemas de validación para data/
│   └── fixtures/           # JSON reales usados por go test y ./gradlew test
├── data/                   # Árbol modular espejo de PBH (JSON particionado + assets PNG/Atlas + OGG)
├── tools/pbh-extractor/    # Pipeline determinista que lee pbh_full/ y genera data/ respetando su partición
├── database/               # Esquema modular PostgreSQL 17 (tables/, functions/fn_*.sql, seeds/)
├── backend/                # Servidor autoritativo en Go 1.27 (Propuesta A: Espejo Semántico de Subsistemas PBH)
│   └── internal/
│       ├── core/           #   rng/, mathutil/ (primitivas puras sin dependencias de juego)
│       ├── constants/      #   Enums e IDs tipados (espejo de include/constants/)
│       ├── config/         #   Reglas y toggles configurables (espejo de include/config/)
│       ├── gamedata/       #   model/, loader/, catalog/, text/ (snapshot inmutable + overrides)
│       ├── mon/            #   entity/, growth/, breeding/, storage/, pokedex/
│       ├── economy/        #   bag/, shop/, trade/
│       ├── battle/         #   state/, engine/, effects/, gimmicks/, ai/, actor/, setup/
│       ├── world/          #   mapgrid/, movement/, encounter/, fieldops/, farming/, secretbase/, clock/, state/
│       ├── scriptvm/       #   Intérprete suspendible de scripts de eventos y specials
│       ├── social/         #   lobby/, tv/, events/
│       ├── minigames/      #   Minijuegos opcionales (roulette, slot_machine, mining, berry_crush, jump, dodrio)
│       ├── frontier/       #   Frente de Batalla e instalaciones competitivas
│       ├── contest/        #   Concursos Pokémon y Pokéblocks
│       ├── player/         #   Identidad, progreso, Hall of Fame, Trainer Card, Play Time
│       └── persistence/    #   Repositorios ACID y transacciones PostgreSQL 17
└── client/                 # Cliente Kotlin + LibGDX (data classes nativas, predicción, render, UI Scene2D, audio OpenAL)
```

**Regla de separación de responsabilidades:**
- **Backend (`backend/`, Go):** única autoridad sobre RNG, fórmulas de combate, IA, colisiones/warps finales, encuentros salvajes, capturas, economía, inventario, PC, flags de historia, reloj del mundo, catálogo activo y reglas Randomlocke.
- **Cliente (`client/`, Kotlin/LibGDX):** predice locomoción en grilla (reconciliable), renderiza mapas/clima/combates/UI, reproduce audio y envía intenciones de usuario en JSON sobre WebSocket.
- **Base de datos (`database/`, PostgreSQL 17):** almacena estado mutable de jugadores/mundo y parches dinámicos en vivo (`catalog_overrides`, `live_config`). El catálogo base inmutable vive en `data/`.
- **Lógica compartida intencional (`backend/` + `client/`):** únicamente predicados de `metatile_behavior`, consulta de colisión/elevación en `fieldmap`, máquina de estados de locomoción (`field_player_avatar`, `bike`) y expansión de textos (`battle_message`, `data/i18n/es/`). Ambos sincronizan su `catalog_version` en el handshake WebSocket.

## 2. Matriz de Adaptaciones Arquitectónicas (GBA → Go / Kotlin / PostgreSQL)

Las siguientes 10 adaptaciones resuelven las incompatibilidades estructurales entre un juego C single-player sobre hardware GBA (60 Hz cooperativo, RAM global) y un MMO concurrente:

| # | Patrón en PBH (GBA / C) | Problema en MMO | Arquitectura Objetivo (Clean-Room · Propuesta A) |
|---|---|---|---|
| 1 | **Estado global único** (`gSaveBlock1Ptr`, `gSaveBlock2Ptr`, `gPlayerParty`, `gBattleMons`) | Race conditions e imposibilidad de múltiples jugadores simultáneos | Estado particionado en Go: `world/state` por mapa/zona, sesión por conexión y `battle/state` (`BattleInstance`) aislada; nada mutable en variables globales de paquete. |
| 2 | **Bucle cooperativo por frame** (`gTasks[]`, `CB2_*`, `VBlank`) | Acopla reglas de negocio a 60 FPS y bloquea ejecución | Backend dirigido por tick fijo (20 Hz en overworld) + máquinas de estado por eventos en combate; cliente LibGDX corre render/animaciones a 60 FPS desacoplado de la lógica. |
| 3 | **Bytecode de combate** (`battle_script_commands.c` + `battle_scripts_1/2.s`) | Mezcla lógica de daño/efectos con pausas de animación y buffers VRAM | Motor determinista en Go (`battle/engine` + `battle/effects`) con handlers tipados por efecto que emiten un lote ordenado de `BattleEvent` (JSON sobre WebSocket); el cliente solo reproduce eventos. |
| 4 | **Controladores de combate Link GBA** (`battle_controllers.c`, `battle_controller_*`) | Usa protocolo síncrono de buffer Link Cable de 4 jugadores | Interfaz Go `BattleActor` en `battle/actor` con implementaciones `HumanActor` (WebSocket JSON), `WildAIActor`, `TrainerAIActor`, `PartnerAIActor`, `SafariActor` y `ReplayActor` (semilla + `catalog_version` + log de acciones). |
| 5 | **Scripts de overworld bloqueantes** (`scrcmd.c`, `script.c`, `scripts.inc`) | En GBA un diálogo congela todo el mundo hasta pulsar A | Intérprete declarativo en `scriptvm` por `PlayerSession` que suspende solo el estado de ese jugador en `msgbox`/`yesno`/`multichoice`/`trainerbattle` mientras el resto del mapa sigue vivo. |
| 6 | **PRNG global** (`gRngValue` en `random.c`) | Un solo RNG compartido rompe reproducibilidad y auditoría | Instancias independientes `*rng.RNG` (`backend/internal/core/rng`): una por `BattleInstance` (permite `recorded_battle` determinista), una por zona de encuentros y una semilla maestra por run Randomlocke. |
| 7 | **Reloj RTC de cartucho** (`clock.c`, `rtc.c`, `wallclock.c`) | El reloj local del cliente es manipulable | Reloj autoritativo UTC del servidor (`world/clock`: `datetime`, `fake_rtc`, `clock`, `time_events`) que gobierna ciclo día/noche (DNS), crecimiento de bayas, Bonguris diarios, Isla Espejismo y eventos globales. |
| 8 | **Flags y variables planas** (`event_data.c`) | Mezcla estado efímero de mapa con progreso permanente en un array de bits | 4 ámbitos explícitos en `world/state` + `persistence`: `temp` (memoria de sesión, reset al cambiar mapa), `daily` (PostgreSQL con fecha de reset), `trainer` (`player_defeated_trainers`) y `persistent` (`player_flags`/`player_vars`). |
| 9 | **Guardado binario en Flash 128 KB** (`save.c`) | Riesgo de duplicación de ítems/Pokémon y pérdida de integridad | Persistencia ACID en PostgreSQL 17 (`persistence`) con funciones atómicas `fn_*`, `SELECT ... FOR UPDATE` y `ERRCODE` explícitos en compras, intercambios, capturas, movimientos de PC y fin de combate. |
| 10 | **Link Cable / RFU físico** (`cable_club`, `union_room`, `berry_crush`, `pokemon_jump`, `dodrio_berry_picking`, `record_mixing`, `mystery_gift`) | Dependía de hardware inalámbrico local de GBA | `social/lobby` (`LobbyManager` y `RoomInstance`) sobre WebSocket en Go para PvP, intercambios y `minigames` cooperativos; `social/tv` y `social/events` operan como servicios globales respaldados en PostgreSQL. |

## 3. Mapa Completo de Módulos (1-a-1 con Bloque 1 · Rutas Propuesta A)

Todos los **120 archivos `.c` `[core]`** y **94 archivos `.c` `[extendido]`** del inventario aprobado quedan asignados exactamente a uno de los 12 módulos siguientes:

### M01 — Núcleo de Dominio Pokémon, PRNG, Matemática y Reglas Generacionales (Ola 1)
- **Backend (Go):** `backend/internal/core/rng, backend/internal/core/mathutil, backend/internal/constants, backend/internal/config, backend/internal/mon/entity, backend/internal/mon/growth, backend/internal/mon/breeding`
- **Cliente (Kotlin/LibGDX):** `client/core/model/pokemon`
- **Base de datos (PostgreSQL):** pokemon_instances, character_party_slots
- **Contrato WebSocket / JSON:** `contracts/schemas/ws/pokemon.schema.json`
- **Frontera cliente/servidor:** Modelos nativos (`struct` Go / `data class` Kotlin) para lectura de stats y tipos; toda generación, cálculo de stats, IV/EV, EXP, captura y evolución se ejecuta en backend.
- **Nota técnica:** SFC32 aislado por instancia (`core/rng`) y matemática fija/entera (`core/mathutil`: `UQ4_12`, `ISqrt`, `Factorial`, `trig`, `CRC16`). `caps.c` (`mon/growth`) y `random.c` (`core/rng`) son la base directa del modo Randomlocke.
- **PBH `[core]` (5):** `pokemon.c`, `random.c`, `caps.c`, `generational_changes.c`, `datetime.c`
- **PBH `[extendido]` (4):** `pokerus.c`, `difficulty.c` (`world/state`), `daycare.c`, `egg_hatch.c`

### M02 — Identidad, Progreso, Economía, Mochila y Almacenamiento PC (Ola 1 / Ola 4)
- **Backend (Go):** `backend/internal/player, backend/internal/persistence, backend/internal/economy/bag, backend/internal/economy/shop, backend/internal/economy/trade, backend/internal/mon/storage, backend/internal/mon/pokedex`
- **Cliente (Kotlin/LibGDX):** `client/ui/bag, client/ui/storage, client/ui/pokedex, client/ui/shop, client/ui/hof`
- **Base de datos (PostgreSQL):** characters, inventory_items, pc_boxes, pokedex_entries, hall_of_fame_runs, player_flags, player_vars, player_defeated_trainers
- **Contrato WebSocket / JSON:** `contracts/schemas/ws/player.schema.json, inventory.schema.json, storage.schema.json, pokedex.schema.json`
- **Frontera cliente/servidor:** Validación de stock/dinero/slots siempre en backend con funciones PL/pgSQL `fn_*` y `FOR UPDATE`; el cliente solo renderiza el estado confirmado por JSON.
- **Nota técnica:** `event_data.c` (`world/state`) se descompone en 4 ámbitos: temp (memoria sesión), daily (PG con fecha), trainer (PG) y persistent (PG).
- **PBH `[core]` (14):** `new_game.c`, `clock.c`, `event_data.c`, `item.c`, `money.c`, `shop.c`, `pokedex.c`, `pokemon_storage_system.c`, `hall_of_fame.c`, `save_location.c`, `starter_choose.c`, `move_relearner.c`, `evolution_scene.c`, `trade.c`
- **PBH `[extendido]` (6):** `player_pc.c`, `play_time.c`, `birch_pc.c`, `pokedex_area_screen.c`, `berry_powder.c`, `gym_leader_rematch.c`

### M03 — Motor de Combate Autoritativo y Resolución de Efectos (Ola 2)
- **Backend (Go):** `backend/internal/battle/state, backend/internal/battle/engine, backend/internal/battle/effects, backend/internal/battle/gimmicks, backend/internal/battle/actor, backend/internal/battle/setup`
- **Cliente (Kotlin/LibGDX):** `client/battle/state, client/battle/messages`
- **Base de datos (PostgreSQL):** battle_replays (extendido), persistencia de HP/PP/estado al cierre
- **Contrato WebSocket / JSON:** `contracts/schemas/ws/battle.schema.json (`battle_action`, `battle_event_batch`)`
- **Frontera cliente/servidor:** 0% lógica de cálculo en cliente. El backend emite un lote ordenado de `BattleEvent` en JSON sobre WebSocket y el cliente expande `battle_message` en español usando `data/i18n/es/battle.json`.
- **Nota técnica:** Verificado directamente contra los **940 casos de prueba** de `test/battle/` portados a `*_test.go`.
- **PBH `[core]` (13):** `battle_main.c`, `battle_util.c`, `battle_util2.c`, `battle_move_resolution.c`, `battle_script_commands.c`, `battle_end_turn.c`, `battle_hold_effects.c`, `battle_switch_in.c`, `battle_setup.c`, `battle_gimmick.c`, `battle_message.c`, `battle_controllers.c`, `post_battle_event_funcs.c`
- **PBH `[extendido]` (3):** `battle_controller_safari.c`, `battle_controller_wally.c`, `recorded_battle.c`

### M04 — Inteligencia Artificial de Combate y Actores NPC/Compañero (Ola 2)
- **Backend (Go):** `backend/internal/battle/ai, backend/internal/battle/actor`
- **Cliente (Kotlin/LibGDX):** `(solo backend)`
- **Base de datos (PostgreSQL):** (solo lectura de `CatalogSnapshot`)
- **Contrato WebSocket / JSON:** `(interno backend; implementa la misma interfaz `BattleActor`)`
- **Frontera cliente/servidor:** 100% backend. Implementa la interfaz `BattleActor` para rivales salvajes, entrenadores y compañeros en combates dobles.
- **Nota técnica:** `trainer_pools.c` se aprovecha para pools aleatorizados en el modo Randomlocke.
- **PBH `[core]` (6):** `battle_ai_main.c`, `battle_ai_util.c`, `battle_ai_switch.c`, `battle_ai_items.c`, `battle_ai_field_statuses.c`, `battle_controller_opponent.c`
- **PBH `[extendido]` (3):** `battle_controller_player_partner.c`, `battle_partner.c`, `trainer_pools.c`

### M05 — Overworld, Mapas, Colisiones, Física de Grilla y Locomoción (Ola 3)
- **Backend (Go):** `backend/internal/world/mapgrid, backend/internal/world/movement, backend/internal/world/state`
- **Cliente (Kotlin/LibGDX):** `client/world/mapgrid, client/world/prediction, client/world/avatar`
- **Base de datos (PostgreSQL):** characters (map_id, x, y, facing, elevation, heal_map_id)
- **Contrato WebSocket / JSON:** `contracts/schemas/ws/world.schema.json (`move_intent`, `entity_delta`, `map_snapshot`)`
- **Frontera cliente/servidor:** **Duplicación controlada**: `metatile_behavior` y consultas de colisión/elevación de `fieldmap` existen como código nativo en Go (autoritativo) y Kotlin (predicción local sin lag) leyendo los mismos archivos modulares en `data/maps/<id>/` y `data/tilesets/<id>/`.
- **Nota técnica:** Distribución de mensajes acotada por mapa/zona (*interest management*) enviando solo deltas incrementales; si la predicción del cliente diverge, el servidor reconcilia la posición.
- **PBH `[core]` (12):** `fieldmap.c`, `metatile_behavior.c`, `event_object_movement.c`, `field_player_avatar.c`, `field_control_avatar.c`, `bike.c`, `overworld.c`, `coord_event_weather.c`, `region_map.c`, `rotating_gate.c`, `rotating_tile_puzzle.c`, `script_movement.c`
- **PBH `[extendido]` (3):** `follower_npc.c`, `mirage_tower.c`, `oras_dowse.c`

### M06 — Mecánicas de Campo, Encuentros Salvajes, MOs y Objetos de Overworld (Ola 3)
- **Backend (Go):** `backend/internal/world/encounter, backend/internal/world/fieldops`
- **Cliente (Kotlin/LibGDX):** `client/world/effects`
- **Base de datos (PostgreSQL):** player_repel_state, world_roamers (extendido)
- **Contrato WebSocket / JSON:** `contracts/schemas/ws/field_actions.schema.json`
- **Frontera cliente/servidor:** Backend resuelve tiradas de encuentro, daño de veneno, pasos de repelente, línea de visión de entrenadores y permisos de MO; cliente dispara animaciones (`fldeff_*`) al recibir confirmación.
- **Nota técnica:** `field_tasks.c` incluye el hielo fino de Arrecípolis, ceniza de Ruta 113 y puentes de Arboleda/Oromar como handlers por paso.
- **PBH `[core]` (16):** `wild_encounter.c`, `fishing.c`, `sprays.c`, `trainer_see.c`, `field_move.c`, `field_poison.c`, `field_tasks.c`, `heal_location.c`, `item_ball.c`, `item_use.c`, `ow_abilities.c`, `fldeff_cut.c`, `fldeff_dig.c`, `fldeff_flash.c`, `fldeff_rocksmash.c`, `fldeff_strength.c`
- **PBH `[extendido]` (9):** `dexnav.c`, `safari_zone.c`, `roamer.c`, `vs_seeker.c`, `fldeff_defog.c`, `fldeff_teleport.c`, `fldeff_softboiled.c`, `fldeff_sweetscent.c`, `braille_puzzles.c`

### M07 — Motor de Scripts de Eventos e Historia de Hoenn (Ola 4)
- **Backend (Go):** `backend/internal/scriptvm`
- **Cliente (Kotlin/LibGDX):** `client/world/dialogue`
- **Base de datos (PostgreSQL):** player_flags, player_vars
- **Contrato WebSocket / JSON:** `contracts/schemas/ws/script_ui.schema.json (`dialogue_open`, `choice_prompt`, `choice_reply`)`
- **Frontera cliente/servidor:** 100% backend. El intérprete ejecuta scripts por sesión de jugador en una máquina de estados suspendible (nunca bloquea el mapa global) y envía prompts (`msgbox`, `yesno`, `multichoice`) al cliente vía WebSocket JSON.
- **Nota técnica:** Consume los scripts compilados a IR JSON en `data/maps/<id>/scripts_ir.json` y `data/scripts/`.
- **PBH `[core]` (3):** `scrcmd.c`, `field_specials.c`, `script_pokemon_util.c`
- **PBH `[extendido]` (1):** `script.c`

### M08 — Mundo Persistente, Ciclos Temporales, Bayas, Minijuegos y Capa Social MMO (Ola 6)
- **Backend (Go):** `backend/internal/social/lobby, backend/internal/social/tv, backend/internal/social/events, backend/internal/world/farming, backend/internal/world/clock, backend/internal/world/secretbase, backend/internal/minigames, backend/internal/frontier, backend/internal/contest`
- **Cliente (Kotlin/LibGDX):** `client/social/lobby, client/social/minigames, client/social/mystery_gift`
- **Base de datos (PostgreSQL):** berry_trees, apricorn_trees, world_tv_shows, world_dewford_trend, mystery_gift_campaigns, player_mystery_claims
- **Contrato WebSocket / JSON:** `contracts/schemas/ws/social.schema.json, minigames.schema.json`
- **Frontera cliente/servidor:** En lugar de Link Cable/RFU GBA, el servidor hospeda salas WebSocket (`social/lobby`) para PvP, intercambios y los minijuegos cooperativos (`minigames`: `berry_crush`, `pokemon_jump`, `dodrio_berry_picking`, `roulette`, `slot_machine`, `mining_game`) y sincroniza TV/Moda Azuliza globalmente (`social/tv`, `social/events`).
- **Nota técnica:** Preserva íntegras las prioridades alta y media acordadas en el Bloque 1.
- **PBH `[core]` (0):** *(módulo puramente `[extendido]`)*
- **PBH `[extendido]` (15):** `berry.c`, `apricorn_tree.c`, `time_events.c`, `tv.c`, `battle_tv.c`, `dewford_trend.c`, `record_mixing.c`, `mystery_gift.c`, `wonder_news.c`, `cable_club.c`, `union_room.c`, `union_room_battle.c`, `berry_crush.c`, `pokemon_jump.c`, `dodrio_berry_picking.c`

### M09 — Cliente LibGDX — Renderizado Overworld, Cámara, Clima y Audio (Ola 5)
- **Backend (Go):** `(solo cliente)`
- **Cliente (Kotlin/LibGDX):** `client/render/overworld, client/render/weather, client/audio`
- **Base de datos (PostgreSQL):** (solo assets `data/assets/`)
- **Contrato WebSocket / JSON:** `consume `map_snapshot` y `entity_delta` (`ws/world.schema.json`)`
- **Frontera cliente/servidor:** 100% cliente LibGDX (`SpriteBatch`, `OrthographicCamera`, shaders de tinte día/noche y clima, OpenAL para BGM/SFX/gritos).
- **Nota técnica:** Sin lógica de reglas ni mutación de estado de juego.
- **PBH `[core]` (13):** `field_camera.c`, `field_door.c`, `field_effect.c`, `field_effect_helpers.c`, `field_screen_effect.c`, `field_weather.c`, `field_weather_effect.c`, `fldeff_escalator.c`, `fldeff_misc.c`, `tileset_anims.c`, `map_name_popup.c`, `event_object_lock.c`, `sound.c`
- **PBH `[extendido]` (5):** `cable_car.c`, `rayquaza_scene.c`, `credits.c`, `follower_helper.c`, `union_room_player_avatar.c`

### M10 — Cliente LibGDX — Escena de Combate, HUD y Animaciones (Ola 5 (core) / Ola 6 (animaciones extendidas))
- **Backend (Go):** `(solo cliente)`
- **Cliente (Kotlin/LibGDX):** `client/render/battle, client/render/battle/anims`
- **Base de datos (PostgreSQL):** (solo assets `data/assets/`)
- **Contrato WebSocket / JSON:** `consume `battle_event_batch` y envía `battle_action` (`ws/battle.schema.json`)`
- **Frontera cliente/servidor:** 100% cliente. Reproduce una cola secuencial de animaciones a partir de los `BattleEvent` JSON enviados por Go.
- **Nota técnica:** En Ola 5 el combate ya es 100% jugable con las animaciones base (`core`); en Ola 6 se portan los efectos visuales por tipo (`battle_anim_*.c`).
- **PBH `[core]` (14):** `battle_bg.c`, `battle_interface.c`, `battle_intro.c`, `battle_transition.c`, `battle_controller_player.c`, `battle_gfx_sfx_util.c`, `reshow_battle_screen.c`, `battle_anim_mon_movement.c`, `battle_anim_status_effects.c`, `battle_anim_throw.c`, `pokeball.c`, `evolution_graphics.c`, `trainer_pokemon_sprites.c`, `type_icons.c`
- **PBH `[extendido]` (29):** `battle_anim.c`, `battle_anim_bug.c`, `battle_anim_dark.c`, `battle_anim_dragon.c`, `battle_anim_effects_1.c`, `battle_anim_effects_2.c`, `battle_anim_effects_3.c`, `battle_anim_electric.c`, `battle_anim_fight.c`, `battle_anim_fire.c`, `battle_anim_flying.c`, `battle_anim_ghost.c`, `battle_anim_ground.c`, `battle_anim_ice.c`, `battle_anim_mons.c`, `battle_anim_new.c`, `battle_anim_normal.c`, `battle_anim_poison.c`, `battle_anim_psychic.c`, `battle_anim_rock.c`, `battle_anim_smokescreen.c`, `battle_anim_sound_tasks.c`, `battle_anim_utility_funcs.c`, `battle_anim_water.c`, `battle_controller_recorded_opponent.c`, `battle_controller_recorded_partner.c`, `battle_controller_recorded_player.c`, `pokemon_animation.c`, `trainer_slide.c`

### M11 — Cliente LibGDX — Pantallas, Menús, Diálogos y UI (Ola 5 (core) / Ola 6 (extendido))
- **Backend (Go):** `(solo cliente)`
- **Cliente (Kotlin/LibGDX):** `client/ui/screens, client/ui/widgets, client/ui/text`
- **Base de datos (PostgreSQL):** (solo preferencias locales en `option_menu`)
- **Contrato WebSocket / JSON:** `consume y envía mensajes JSON de `player`, `inventory` y `script_ui``
- **Frontera cliente/servidor:** 100% cliente sobre Scene2D/LibGDX con fuentes FreeType (TTF/UTF-8 en español), eliminando charmaps propietarios de GBA.
- **Nota técnica:** `union_room_chat.c` se implementa con chat de texto libre y filtros de moderación del servidor en lugar de Easy Chat.
- **PBH `[core]` (21):** `title_screen.c`, `main_menu.c`, `start_menu.c`, `option_menu.c`, `party_menu.c`, `item_menu.c`, `item_icon.c`, `pokemon_icon.c`, `pokemon_summary_screen.c`, `chooseboxmon.c`, `naming_screen.c`, `field_region_map.c`, `field_message_box.c`, `field_name_box.c`, `menu.c`, `menu_helpers.c`, `list_menu.c`, `script_menu.c`, `text_window.c`, `line_break.c`, `dynamic_placeholder_text_util.c`
- **PBH `[extendido]` (14):** `oak_speech.c`, `trainer_card.c`, `hof_pc.c`, `berry_tag_screen.c`, `braille.c`, `item_menu_icons.c`, `menu_specialized.c`, `mon_markings.c`, `mystery_gift_menu.c`, `mystery_gift_view.c`, `pokedex_area_region_map.c`, `pokedex_plus_hgss.c`, `pokenav_region_map.c`, `union_room_chat.c`

### M12 — Pipeline Modular de Datos (`data/`), Modelos Nativos y Live-Ops (Ola 0)
- **Backend (Go):** `tools/pbh-extractor + backend/internal/gamedata (model, loader, catalog, text)`
- **Cliente (Kotlin/LibGDX):** `client/core/gamedata (data classes nativas + kotlinx.serialization + delta cache)`
- **Base de datos (PostgreSQL):** catalog_overrides, live_config (solo parches dinámicos; el catálogo base vive en `data/`)
- **Contrato WebSocket / JSON:** `contracts/schemas/ws/catalog_sync.schema.json (`catalog_delta_sync`) + `contracts/schemas/gamedata/*.schema.json``
- **Frontera cliente/servidor:** Modelos 100% nativos en Go (`struct`) y Kotlin (`data class`) verificados en CI contra `contracts/fixtures/`. `data/` espeja la partición modular de PBH y acepta hot-patches en vivo desde `catalog_overrides`.
- **Nota técnica:** Se apoya en los esquemas de referencia de `tools/mapjson`, `tools/trainerproc`, `tools/wild_encounters`, `tools/learnset_helpers` y `tools/jsonproc`. En `pbh_src_include_go_package_map(1).txt`, las tablas estáticas de `src/data/` se etiquetan como `[data:json]` para separarlas del código Go de `gamedata/{catalog,text}`.
- **PBH `[core]` (3):** `move.c`, `strings.c`, `tilesets.c`
- **PBH `[extendido]` (2):** `landmark.c`, `mystery_gift_scripts.c`

## 4. Arquitectura de Datos en 3 Capas (`data/` Modular + Modelos Nativos + Live-Ops)

Para respetar la modularidad, documentación y tipado estricto de `src/data/` en PBH (evitando aglomerar todo en JSON monolíticos ilegibles) y, al mismo tiempo, permitir correcciones dinámicas en producción sin recompilar, los datos se organizan en **3 capas limpias**:

### Capa 1 — Modelos Nativos Documentados y Fuertemente Tipados (Go y Kotlin)
- En Go (`backend/internal/gamedata/model/`) y Kotlin (`client/core/gamedata/model/`) se definen `struct` y `data class` nativas e idiomáticas que replican la claridad y documentación campo por campo de las `struct` de PBH (`SpeciesInfo`, `MoveInfo`, `AbilityInfo`, `ItemInfo`, `TrainerDef`, `MapDef`, `WildEncounterTable`) junto con enums tipados (`PokemonType`, `GrowthRate`, `EggGroup`, `MoveCategory`, `MoveFlag`).
- Los archivos en `data/` usan **constantes simbólicas legibles** (`"TYPE_GRASS"`, `"ABILITY_OVERGROW"`, `"GROWTH_MEDIUM_SLOW"`), nunca números mágicos.
- La paridad entre Go y Kotlin se garantiza en CI mediante `contracts/schemas/gamedata/*.schema.json` y *Golden Fixtures* en `contracts/fixtures/` con deserialización estricta (`DisallowUnknownFields` en Go y `ignoreUnknownKeys = false` en `kotlinx.serialization`).

### Capa 2 — Árbol Modular en `data/` (Espejo Fiel de PBH, cero aglomeración)
El extractor (`tools/pbh-extractor/`) corre offline sobre `pbh_full/` y **conserva la misma partición granular de PBH** para mantener archivos cortos, trazables 1-a-1 con la Fase 1 y revisables en `git diff`:

```text
data/
├── manifest.json                         # Versión base y checksums SHA-256 por archivo
├── species/
│   ├── gen_1_families.json ... gen_9_families.json   # Espejo de src/data/pokemon/species_info/
│   └── form_changes.json                             # Espejo de form_change_tables.h
├── learnsets/
│   ├── level_up/gen_1.json ... gen_9.json            # Espejo de pokemon/level_up_learnsets/
│   ├── egg_moves.json
│   └── teachable_learnsets.json
├── moves/
│   └── gen_1.json ... gen_9.json                     # Particionado por generación (evita bloque gigante)
├── abilities/abilities.json
├── items/
│   ├── medicine.json, pokeballs.json, tms_hms.json, berries.json, key_items.json, held_items.json
├── trainers/
│   ├── gym_leaders.json, elite_four.json, rival_bosses.json, routes/
├── wild_encounters/                      # Particionado por grupo de mapas (rutas, cuevas, agua)
├── maps/<map_id>/                        # Espejo 1-a-1 de data/maps/<map_id>/
│   ├── map.json                          # Warps, NPCs, triggers, conexiones, clima
│   ├── layout.bin                        # Metatiles y elevación
│   └── scripts_ir.json                   # IR declarativo compilado desde scripts.inc
├── tilesets/<tileset_id>/                # Metatiles, comportamientos, colisiones y animaciones
├── i18n/es/                              # Textos UTF-8 por dominio (battle.json, items.json, ui.json, maps/)
└── assets/                               # Solo cliente LibGDX: TextureAtlas PNG + audio OGG (cries/bgm/sfx)
```

| Dominio | Fuentes PBH | Consumidor | Referencia de Esquema |
|---|---|---|---|
| **Especies y Learnsets** | `src/data/pokemon/species_info/*`, `level_up_learnsets/*`, `egg_moves.h`, `experience_tables.h` | Go + Kotlin | `tools/learnset_helpers/` |
| **Movimientos, Habilidades e Ítems** | `src/data/moves_info.h`, `abilities.h`, `items.h`, `battle_environment.h`, `trainers.party` | Go + Kotlin | `tools/trainerproc/`, `tools/jsonproc/` |
| **Mapas y Tilesets** | `data/maps/*/map.json`, `data/layouts/*`, `data/tilesets/*`, `data/maps/map_groups.json` | Go + Kotlin | `tools/mapjson/` |
| **Encuentros Salvajes** | `src/data/wild_encounters.json` | Solo Go | `tools/wild_encounters/` |
| **Scripts de Eventos** | `data/maps/*/scripts.inc`, `data/scripts/*.inc`, `data/script_cmd_table.inc`, `data/specials.inc` | Solo Go | `data/script_cmd_table.inc` |
| **Textos e i18n (ES)** | `data/text/*.inc`, `src/strings.c`, `src/data/text/*` | Go + Kotlin | Placeholders `{player}`, `{mon}`, `{item}` |
| **Gráficos y Audio** | `graphics/` (20,388 `[data]`) + `sound/` (1,772 `[data]`) | Solo Kotlin | `TextureAtlas` (PNG) + `OGG` (cries/bgm/sfx) |

### Capa 3 — Sistema Dinámico de Correcciones en Producción (`CatalogSnapshot` + Overrides)
Permite corregir stats, potencias, precios, tablas de encuentros, equipos de entrenadores, `level_caps` o textos en producción **sin recompilar ni reiniciar el servidor**:

1. **Snapshot Inmutable (`atomic.Pointer[CatalogSnapshot]`):** al arrancar, `gamedata/loader` lee el árbol modular `data/` + los registros activos de `catalog_overrides` en PostgreSQL, valida todas las referencias cruzadas (*fail-fast*) y publica un `CatalogSnapshot` inmutable en `gamedata/catalog`.
2. **Overrides Auditados en PostgreSQL (`catalog_overrides`):** cada parche guarda `(entity_type, entity_id, patch_jsonb, reason, active, version, updated_by, updated_at)` usando RFC 7396 JSON Merge Patch.
3. **Recarga Atómica con Zero Downtime:** al editar un override y disparar `NOTIFY catalog_reload` (o endpoint admin `/admin/catalog/reload`), Go construye un nuevo `CatalogSnapshot` (`Base + Overrides`) y ejecuta la validación estricta completa. Si el parche rompe cualquier contrato o referencia, **se rechaza atómicamente** y el snapshot anterior sigue sirviendo sin interrupción. Si pasa, se realiza el swap atómico: los combates ya iniciados conservan su snapshot original y todo lo nuevo usa el nuevo `catalog_version`.
4. **Sincronización Incremental a Clientes (`catalog_delta_sync`):** el servidor envía por WebSocket JSON únicamente el delta de overrides activos a los clientes conectados (y en el handshake inicial), actualizando su vista local sin requerir una nueva build del cliente.
5. **Promoción a Git:** cuando un hotfix en producción se vuelve definitivo, se consolida en el archivo modular correspondiente de `data/` y se desactiva el override en PostgreSQL.

*(Frontera clara: todo lo paramétrico del catálogo es editable en vivo; solo lógica ejecutable nueva de un efecto de combate requiere deploy de código Go.)*

## 5. Esquema Base de PostgreSQL 17 (`database/`)

Diseño modular declarativo (tablas en `database/tables/`, funciones atómicas PL/pgSQL `fn_*` con `FOR UPDATE` y `ERRCODE` explícitos en `database/functions/`):

- **Núcleo `[core]`:**
  - `accounts` y `characters`: identidad, posición (`map_id`, `x`, `y`, `facing`, `elevation`), `heal_map_id`, dinero (`money`), configuración Randomlocke (`run_seed`, `level_cap_mode`).
  - `pokemon_instances`: UUID, `character_id`, `species_id`, `nickname`, `level`, `exp`, `nature`, `ability_slot`, `ivs`, `evs`, `moves` (4 slots + PP), `held_item_id`, `current_hp`, `status1`, `friendship`, `is_shiny`, `origin_met_map`, `location_type` (`party`/`box`/`daycare`), `slot_index`.
  - `inventory_items`: `(character_id, pocket, item_id, quantity)` con `CHECK (quantity > 0)`.
  - `pokedex_entries`: `(character_id, species_id, seen, caught, first_caught_at)`.
  - `player_flags`, `player_vars`, `player_defeated_trainers`, `player_daily_flags`: persistencia limpia de los ámbitos de `event_data.c`.
  - `hall_of_fame_runs`: historial de equipos campeones.
  - `catalog_overrides` y `live_config`: parches dinámicos auditados (RFC 7396 `patch_jsonb`, `active`, `version`, `reason`, `updated_by`) y flags operativos en vivo (multiplicadores, `level_caps`, eventos activos).
- **Extendido `[extendido]` (Ola 6):**
  - `berry_trees`, `apricorn_trees`, `world_roamers`, `world_tv_shows`, `world_dewford_trend`, `mystery_gift_campaigns`, `player_mystery_claims`, `battle_replays`, `player_berry_powder`.

## 6. Roadmap Secuencial de Traducción e Implementación (Fase 3)

Cada ola se construye, prueba y cierra antes de abrir la siguiente:

1. **Ola 0 — Cimientos (`M12` + `contracts/` + transporte WebSocket/JSON + `database/`):** definir `contracts/schemas/` y `contracts/fixtures/`, implementar la interfaz `Codec` WebSocket+JSON en Go y Kotlin, escribir `tools/pbh-extractor/` modular (espejo de PBH), implementar los modelos nativos `gamedata/{model,loader,catalog,text}` con soporte de `catalog_overrides`, y levantar el esquema SQL `[core]` en PostgreSQL 17.
2. **Ola 1 — Dominio Pokémon y Economía (`M01` + núcleo `M02`):** traducir `core/{rng,mathutil}`, `mon/{entity,growth}`, `economy/{bag,shop}`, `world/{state,clock}` y `player`, y portar los tests de `test/pokemon.c`, `test/bag.c`, `test/random.c`, `test/species.c`, `test/save.c`.
3. **Ola 2 — Motor de Combate e IA (`M03` + `M04`):** traducir `battle/{state,engine,effects,gimmicks,ai,actor,setup}` y validarlo contra los **940 specs de `test/battle/`** portados a Go.
4. **Ola 3 — Overworld y Física de Grilla (`M05` + `M06`):** traducir `world/{mapgrid,movement,encounter,fieldops}` y los puzzles de gimnasio, con *interest management* por mapa y deltas incrementales.
5. **Ola 4 — Eventos, Tiendas, PC, Pokédex e Intercambio (`M07` + cierre `M02`):** construir `scriptvm`, `economy/{shop,trade}`, `mon/{growth,storage,pokedex}` y `player` (`hall_of_fame`).
6. **Ola 5 — Cliente LibGDX `[core]` (`M09` + `M10` + `M11`):** pantalla de título/login, renderizado de mapas/tilesets/clima/audio, predicción de movimiento, escena de combate con HUD y menús esenciales sobre modelos nativos Kotlin (`kotlinx.serialization`).
7. **Ola 6 — Capa `[extendido]` (`M08` + extras de `M01`–`M11`):** DexNav, `world/{farming,secretbase}`, `minigames`, `social/{lobby,tv,events}`, `frontier`, `contest`, Replays de combate, Guardería (`mon/breeding`), Roamers, Safari y animaciones por tipo.
