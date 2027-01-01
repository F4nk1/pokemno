# 07 — Estado Actual del Proyecto, Historial de Avances y Hoja de Ruta (`pokemno_re`)

> **Fecha de corte:** 1 de enero de 2027  
> **Rama activa:** `main` en commit `c6c70dc` (árbol de trabajo limpio; **16 commits locales** por delante de `origin/main`, cuyo último commit remoto es `37d3d6f` — cierre de P12).  
> **Fuente canónica de referencia:** `/home/f4nk1/Projects/Pokeemerald-Base-Hispana` (PBH, commit `74c8121f`).  
> **Documentos históricos intactos:** `docs/01_*` a `docs/06_*` permanecen sin modificar conforme a `AGENTS.md`.

---

## 1. Resumen Ejecutivo del Estado Real

El proyecto ha completado **cuatro grandes bloques estructurales** verificados con compilación y pruebas reales, dejando el repositorio en un estado completamente compilable y limpio antes de encarar la capa de servidor MMO/BD, el Cimiento 5 del cliente y el renderizado real de mapas/sprites/audio:

| Área | Estado actual | Métricas verificadas | Verificación |
|---|---|---|---|
| **Backend — Motor de Dominio Go (`backend/internal/`)** | **Completo (P01–P12)** | `353` archivos `.go` en 16 subsistemas; `0` globales mutables exportadas | `go test ./...` en verde (`15` tests en `gamedata/loader` y `testutil`) |
| **Catálogo de Datos (`data/`)** | **Completo (Bloque A)** | `85` archivos JSON (`84` con SHA-256 en `data/manifest.json`) | Paridad estricta verificada en Go y Kotlin (`DisallowUnknownFields` / `ignoreUnknownKeys = false`) |
| **Recursos Originales (`assets_raw/`)** | **Congelado (Bloque B)** | `22,357` archivos (`31.50 MB` reales), ignorado en `.gitignore` | `22,357 / 22,357` verificados por SHA-256 contra PBH (`0` mismatches) |
| **Herramientas CLI (`tools/`)** | **Activas (en pausa de decisión)** | `5` módulos Go en `go.work` (`22` archivos `.go`, `15,456` líneas) | `pbh-catalog -check` y generadores deterministas validados |
| **Cliente — Cimientos 1 a 4 (`client/`)** | **Completos (PC + Android)** | `89` archivos `.kt` (`43` en `core-logic`, `34` en `core-gdx`, `desktop`, `android`, `8` suites test) | `./gradlew :core-logic:test :core-gdx:test :desktop:compileKotlin :android:assembleDebug` (`24` `@Test`, `-Werror` limpio) |
| **Cliente — Rediseño UI (Fases 1, 2 y 3)** | **Completo (11/11 pantallas Desktop)** | `11` pantallas aprobadas y conectadas + `221` sprites/iconos PBH + `3` fuentes TTF UTF-8 | Capturas GPU reales verificadas en `960×540`, `1280×720` y `1920×1080` |
| **Cliente — Cimiento 5, Fase Visual/Audio y Android UI** | **Pendiente** | Sin implementar aún (Cimiento 5, tilesets horneados, renderer real de Hoenn, audio, adaptación táctil) | — |
| **Servidor MMO, Red y Base de Datos (`cmd/server`, `database/`, `contracts/`)** | **Pendiente (en espera de investigación del usuario)** | No creados todavía; puertos `*Port` y `PlayerSaveRepository` preparados en `backend/internal/` | — |

---

## 2. Cronología Completa de Commits y Hitos Cerrados (`main`)

### Fase de Portado Clean-Room PBH → Go (`P01`–`P12`, ya en `origin/main`)
| Commit | Hito | Contenido cerrado |
|---|---|---|
| `d6f66e3` | Base inicial | Configuración inicial del repositorio y `constants`/`config` base. |
| `da90a05` | P03 `core` | Primitivas puras `core/rng` y `core/mathutil` sin dependencias internas. |
| `a47386c` | P04 `gamedata` | Modelos Go, `CatalogSnapshot`, `loader.go`, `MergePatch` RFC 7396 y `text/`. |
| `8bbfb7b` | Auditoría P01–P04 | Correcciones de auditoría P01–P04 y reclasificaciones en el mapa de paquetes. |
| `d69fd83` | P05 `mon` | Entidad Pokémon, crecimiento, crianza, almacenamiento PC, Pokédex y rescates. |
| `cccce9a` | P06 `economy` | Mochila (`bag`), tienda (`shop`, sin XOR de memoria) e intercambios (`trade`). |
| `3fc2788` | P07 `battle` | `battle/{state,engine,ai,actor,setup}` + `tools/pbh-battle-scripts`. |
| `68fe1cc` | P08 `world` (M1–M5) | `world/{state,clock,mapgrid,movement,farming,secretbase,encounter,fieldops}` + `tools/pbh-world-data`. |
| `04f58fd` | P08 cierre (M6+) | `scriptvm`, `social/{lobby,tv,events}`, `minigames`, `world_port.go` + `tools/pbh-overworld-scripts`. |
| `45f66de` | Gobernanza | Endurecimiento de `AGENTS.md` y runbook `.agents/skills/pbh-port-verify/SKILL.md`. |
| `741c2e6` | P09 `player` + `persistence` | Identidad/ficha/Hall of Fame + contratos ACID `PlayerSaveRepository` y `MemorySaveStore` (Opción A). |
| `4b03ba8` | P10 `frontier` | 7 instalaciones del Frente Batalla + Battle Tents + Apprentice + Trainer Hill + `tools/pbh-frontier-data`. |
| `eb5bd6d` | P11 `contest` | Concursos, Pokécubos, Licuabayas y PokéNav Condiciones en Go puro. |
| `37d3d6f` | P12 `testutil` | Arnés de pruebas, RNG riggeado, utilidades debug y suites de integración P01–P11 (**último commit en `origin/main`**). |

### Bloques A, B y C — Datos, Recursos, Cimientos y Rediseño UI (`16` commits locales)
| Commit | Hito | Contenido cerrado |
|---|---|---|
| `b325b97` | **Bloque A (`data/`)** | Extracción completa A1–A5 + corrección forense + Opción B1 (`85` JSON, `manifest.json`, `tools/pbh-catalog`). |
| *(gitignored)* | **Bloque B (`assets_raw/`)** | Copia exacta SHA-256 de `22,357` originales Emerald de PBH (`graphics/`, `tilesets/`, `sound/`). |
| `ec2fd0f` | **Cimiento 1** | Esqueleto Gradle multiplataforma (`core-logic`, `core-gdx`, `desktop`, `android`) y `PlatformBridge`. |
| `cf0bd05` | **Cimiento 2** | Paridad estricta de `constants/`, `gamedata/` (`85` JSON + SHA-256), `MergePatch` e `i18n/es` en Kotlin. |
| `c3fe052` | **Cimiento 3** | Resiliencia de entrada, `FocusNavigator`, `OverlayStack`, `InputRouter` y motor reactivo de `Settings` (8 categorías). |
| `186e878` | **Cimiento 4 + Fase 2 + Borrador HUD** | `ThemeEngine`, sistema de diseño sobrio Fase 2 (con 7 correcciones aprobadas), eliminación de `ComponentShowcaseApp` y borrador de HUD/chat. |
| `7b57cf4` | **Fase 3 — Pantalla 1** | HUD de overworld (con mapa provisional congelado) y `ChatPanel`. |
| `e9e8e4a` | **Fase 3 — Pantalla 2** | Menú principal en juego (`Esc`) de 4 columnas + `ProvisionalConfirmDialog`. |
| `348c7ad` | **Fase 3 — Pantalla 3** | Equipo (`PartyHoverPopover`, badges PBH de tipo/estado y menú provisional de acciones). |
| `a239fc5` | **Fase 3 — Pantalla 4** | Mochila (8 pestañas trapezoidales, búsqueda viva, 75 iconos PBH, MT/MO y menú provisional). |
| `65c72a5` | **Fase 3 — Pantalla 5** | Batalla (solo UI: 5 modos interactivos, sprites PBH 64×64, categorías y tooltip de movimiento). |
| `84b8c37` | **Fase 3 — Pantalla 6** | Configuración (`SettingsOverlay` migrado al tema) + eliminación de los 4 archivos de widgets viejos de Cimiento 4. |
| `26a5017` | **Fase 3 — Pantalla 7** | Diálogos (bocadillo blanco con cola diagonal sin costura + menú flotante oscuro + velocidad de texto). |
| `f429827` | **Fase 3 — Pantalla 8** | Caja PC (inspector izquierdo con sprite/IVs/EVs/marcas/movimientos + grilla 10×6 + columna equipo). |
| `28f3166` | **Fase 3 — Pantalla 9** | Pokédex (barra de 5 filtros, grilla 12 columnas con 70 especies PBH, tooltip blanco y progreso inferior). |
| `b4f0c1f` | **Fase 3 — Pantalla 10** | Ficha de Entrenador (cabecera plateada arrastrable, Bruno PBH 2×, 5 stats pixel art y 8 medallas de Hoenn PBH). |
| `c6c70dc` | **Fase 3 — Pantalla 11** | Flujo Inicio de sesión, Servidores y Selección de personaje conectado en ciclo completo con `Cerrar sesión`. |

---

## 3. Brecha Exacta frente a la Arquitectura Objetivo (`docs/06_*`)

Comparando el estado actual contra `docs/06_fase2_arquitectura_y_mapa_modulos_MODIFICADO_propuesta_A.md`:

| Componente en `docs/06_*` | Estado actual | Qué falta exactamente |
|---|---|---|
| `backend/internal/*` (M01–M08) | **Implementado** | Cobertura extendida de tests contra `Pokeemerald-Base-Hispana/test/` y revisión humana de marcas IA. |
| `data/` (M12) | **Implementado** | Listo (`85` JSON + `manifest.json` SHA-256). |
| `contracts/` (`schemas/` + `fixtures/`) | **No existe aún** | Definir esquemas JSON y *Golden Contract Tests* cuando se cierre el diseño del transporte (Punto 2). |
| `database/` (PostgreSQL 17 u otra BD) | **No existe aún** | Definir motor/esquema, migraciones SQL, adaptador real de `persistence.PlayerSaveRepository` y tabla `catalog_overrides`. |
| `backend/cmd/server/` | **No existe aún** | Binario ejecutable del servidor MMO, autenticación, canales/instancias, red, bucle multijugador y chat real. |
| `client/core-logic` (Cimientos 1–3) | **Implementado** | Falta **Cimiento 5** (`world/`, `battle/`, `player/`, `ports/`). |
| `client/core-gdx` — UI (M11 parcial) | **Implementado (11 pantallas Desktop)** | Faltan pantallas pospuestas (Resumen, Tienda, Detalle Pokédex, sociales MMO), conectar UI a `CatalogSnapshot`/`ClientPlayerState` y adaptación móvil Android. |
| `client/core-gdx` — Render Mundo y Combate (M09–M10) | **No implementado aún** | Horneado de 68 tilesets 16×16, renderer real de mapas de Hoenn (reemplazando el mapa provisional), sprites completos RGBA/shiny + caché LRU, 20 marcos PBH y animaciones. |
| `client/core-gdx` — Audio (M09) | **No implementado aún** | `AudioManager` conectado a `SettingsStore`: `cries/*.wav` en dev, pruebas `.ogg` para prod, exportación única BGM/SFX con `agbplay`. |
| `client/android` | **Compila APK base** | Adaptación táctil de las 11 pantallas de Fase 3, `HudLayoutEditor` y manejo fino de IME/gestos sin hover. |
| `client/ios` | **Diferido** | Crear módulo cuando se requiera implementando `PlatformBridge`. |

---

## 4. Rutas Posibles para Continuar (Dependencias)

1. **Ruta Cliente Lógica (`Cimiento 5` en `client/core-logic`):** sin bloqueos externos; habilita colisiones reales de `data/world/`, cola de eventos de combate, `ClientPlayerState` y los puertos `SessionPort` / `AudioPort` / `AssetIndex`.
2. **Ruta Cliente Visual y Audio (`M09`–`M10` en `client/core-gdx`):** depende de Cimiento 5 (recomendado) y de conversión puntual de `assets_raw/` → `client/assets/` (tilesets, sprites completos, 20 marcos PBH y audio `.wav`/`.ogg`).
3. **Ruta UI Completa y Móvil:** requiere capturas de referencia (o autorización de diseño Fase 2) para las pantallas pospuestas y definir alcance de adaptación Android.
4. **Ruta Servidor MMO, Red y BD (Punto 2):** bloqueada únicamente a la espera del resultado de la investigación del usuario sobre BD y protocolo de red (sin Protobuf).
5. **Ruta Calidad / Auditoría Backend (Punto 4):** sin bloqueos técnicos; requiere acordar prioridad de suites a portar desde `Pokeemerald-Base-Hispana/test/` y qué módulos auditados por IA revisar primero.

---

## 5. Documentos Relacionados en `docs/`

- `docs/08_backend_datos_y_herramientas.md` — Detalle del backend Go, `data/`, `assets_raw/`, `tools/`, FRLG y marcas IA.
- `docs/09_cliente_arquitectura_cimientos_y_pendientes.md` — Detalle técnico de Cimientos 1–4, Cimiento 5 pendiente, Fase Visual/Audio y Android.
- `docs/10_cliente_sistema_diseno_y_pantallas_ui.md` — Sistema de diseño Fase 2, catálogo completo de las 11 pantallas de Fase 3, pospuestas y provisionales.
- `docs/11_decisiones_acordadas_y_pendientes.md` — Registro maestro de decisiones cerradas y decisiones abiertas en espera de respuesta.
