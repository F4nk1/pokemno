# 09 — Cliente Kotlin/LibGDX: Cimientos 1–4 Implementados, Cimiento 5 y Fase Visual/Audio Pendientes

> **Propósito:** Documentar la arquitectura técnica real del cliente en `client/` (PC + Android, iOS preparado por interfaz), el estado exacto de los 5 Cimientos definidos en el plan de cliente y todo lo pendiente para conectar lógica de juego, renderizado real de mapas/combate, audio y móvil Android.

---

## 1. Stack Técnico Verificado (`client/`)

| Componente | Versión en uso | Notas |
|---|---|---|
| **JDK** | OpenJDK 21 (`/usr/lib/jvm/java-21-openjdk`) | Fijar `JAVA_HOME=/usr/lib/jvm/java-21-openjdk` (el default del SO es Java 27). |
| **Gradle Wrapper** | `9.1.0` | `./gradlew` oficial incluido en `client/`. |
| **Kotlin** | `2.3.20` | Compilación estricta con `allWarningsAsErrors = true` (`-Werror`). |
| **Android Gradle Plugin (AGP)** | `9.0.1` | Soporte Kotlin built-in (sin plugin legado `kotlin-android`). |
| **Android SDK** | `compileSdk 35`, `targetSdk 35`, `minSdk 24`, `buildTools 36.0.0` | APK Debug compila limpio (`:android:assembleDebug`). |
| **LibGDX** | `1.13.1` | `gdx`, `gdx-freetype`, `gdx-backend-lwjgl3`, `gdx-backend-android`. |
| **Mando (Gamepad)** | `gdx-controllers 2.2.4` | Módulos `core`, `desktop` y `android` conectados. |
| **Serialización y Reactividad** | `kotlinx.serialization-json` + `kotlinx-coroutines-core` | Modo estricto (`ignoreUnknownKeys = false`), `StateFlow` en `SettingsStore` y `PlatformBridge`. |
| **Pruebas** | `kotlin-test` / JUnit 5 | `24` tests `@Test` en `8` suites (`7` en `:core-logic`, `1` en `:core-gdx`). |

### Estructura de módulos Gradle (DAG estricto)
```text
client/
├── core-logic/   # Kotlin JVM puro (0 imports de LibGDX/OpenGL) — 43 archivos .kt + 7 suites de test
├── core-gdx/     # LibGDX + Scene2D + FreeType — 34 archivos .kt + 1 suite de test + 221 iconos PBH + 3 TTF
├── desktop/      # Launcher LWJGL3 + DesktopPlatformBridge (CLI flags y captura FBO)
└── android/      # AndroidLauncher + AndroidPlatformBridge (WindowInsetsCompat, IME, háptica)
```

---

## 2. Qué Está Implementado — Cimientos 1 a 4

### Cimiento 1 (`ec2fd0f`) — Base Multiplataforma y `PlatformBridge`
- `platform/PlatformBridge.kt`, `DeviceProfile.kt`, `SafeAreaInsets.kt`, `DisplayModeSpec.kt`, `HapticKind.kt`.
- Implementaciones concretas en `DesktopPlatformBridge.kt` (listener real de pérdida de foco de ventana, modos de pantalla, almacenamiento XDG/`~/.pokemno`) y `AndroidPlatformBridge.kt` (`WindowInsetsCompat` para notch/barras/IME, teclado virtual, háptica, `keepScreenOn`).
- Verificado por `PlatformBridgeContractTest.kt`.

### Cimiento 2 (`cf0bd05`) — `constants`, `gamedata` e `i18n` en `:core-logic`
- `constants/PokemonConstants.kt` — enums e IDs alineados con `backend/internal/constants/`.
- `gamedata/model/*.kt` (`8` archivos `@Serializable`: `Manifest`, `Species`, `Moves`, `Items`, `Trainers`, `WorldData`, `FrontierContest`, `Scripts`) incluyendo adaptadores para particularidades reales de Go (`GoUint8ListSerializer` para slices `[]uint8` en Base64/array, `coerceInputValues = true` para slices `nil` como `null`).
- `gamedata/catalog/CatalogSnapshot.kt` + `MergePatch.kt` (RFC 7396).
- `gamedata/loader/DataSource.kt` + `CatalogLoader.kt` (carga estricta con `ignoreUnknownKeys = false` + verificación de los 84 checksums SHA-256 de `data/manifest.json`).
- `i18n/TextCatalog.kt` + `TextExpander.kt` (tildes, `ñ`, `¡¿`, placeholders).
- Verificado por `RealCatalogParityTest.kt`, `MergePatchTest.kt` y `TextExpanderTest.kt` contra el `data/` real del repositorio.

### Cimiento 3 (`c3fe052`) — Motor de Jugabilidad, Foco, Overlays y Configuración Reactiva (`:core-logic`)
- **Entrada y resiliencia (`input/`):** `InputAction`, `InputMode` (`KEYBOARD`, `MOUSE`, `GAMEPAD`, `TOUCH` automático), `InputBinding` (presets + detector de conflictos), `KeyRepeatController` (DAS/ARR solo en navegación, nunca repite `CONFIRM`/`CANCEL`), `InputBuffer`, `StuckKeyGuard` (purga al perder foco/Alt+Tab) y `TextInputCapture` (suspende atajos globales al escribir en chat o buscadores).
- **Foco único (`focus/`):** `Focusable`, `FocusPolicy` (`LinearVertical`, `LinearHorizontal`, `Grid2D`, `SpatialFallback`), `FocusScope` (foco inicial + memoria de foco + `onEnsureVisible`) y `FocusNavigator`.
- **Aislamiento modal (`overlay/`):** `OverlayLayer` (`WORLD`, `HUD`, `SCREEN`, `MODAL`, `SYSTEM_TOAST`), `OverlayNode`, `OverlayStack`, `TransitionGate` (anti-doble-confirm) e `InputRouter` único.
- **Configuración declarativa y reactiva (`settings/`):** `SettingDescriptor`, `SettingsModels` (`DeviceSettings` vs `AccountSettings` con **8 categorías completas** + las 6 opciones PBH de `include/global.h`), `SettingsRegistry`, `SettingsMigrator` (por `schemaVersion`), `SettingsValidator` (sanitización ante JSON corrupto), `SettingsStorage` (guardado atómico `tmp` + rename con debounce) y `SettingsStore` (`StateFlow` + staging/reversión 10 s para cambios de display PC).
- Verificado por `InputAndResilienceTest.kt`, `FocusAndOverlayRouterTest.kt` y `SettingsEngineTest.kt`.

### Cimiento 4 (`186e878` → `c6c70dc`) — Motor Gráfico Base + Sistema de Diseño + 11 Pantallas UI
- **Motor visual y adaptadores (`core-gdx`):**
  - `viewport/DualViewportRig.kt` (WorldViewport pixel-perfect + UiViewport con `SafeAreaInsets`) y `RenderSafetyLoop.kt` (clamp de delta + aislamiento de errores).
  - `input/GdxInputAdapter.kt` (LWJGL3 + Android + `gdx-controllers`).
  - `mobile/MobileControlsOverlay.kt` (`VirtualDpad` y `VirtualActionButtons` base; falta adaptación completa de pantallas).
  - `theme/`: `DesignTokens`, `ThemeEngine`, `ThemePalette`, `FontProvider` (3 TTF embebidas UTF-8 recargables en vivo), `FontRole`, `IconAtlas`.
  - `uikit/` y `screens/`: todo el sistema de diseño de Fase 2 y las 11 pantallas aprobadas de Fase 3 (detalladas en `docs/10_cliente_sistema_diseno_y_pantallas_ui.md`).
  - **Limpieza realizada:** eliminados `ComponentShowcaseApp.kt` y los 4 archivos de widgets antiguos de Cimiento 4 (`ModalWindow`, `CommandAndSlotGrids`, `TabsContextDialogue`, `StepperTextTooltip`).

---

## 3. Qué FALTA por Implementar en el Cliente

### A. Cimiento 5 (Aprobado en el plan de cliente, aún NO implementado)
Quedó pausado tras Cimiento 4 para priorizar el rediseño completo de la UI. Vive en `client/core-logic/` (Kotlin puro + tests headless):

```text
client/core-logic/src/main/kotlin/com/pokemno/client/
├── world/
│   ├── MetatileBehavior.kt       # Predicados de tiles permitidos (espejo de backend world/mapgrid)
│   ├── FieldMapCollision.kt      # Colisiones y elevación leyendo data/world/{maps,layouts,tilesets}.json
│   ├── AvatarLocomotion.kt       # Máquina de estados caminar / correr / bici / surf (predicción local)
│   └── PositionReconciler.kt     # Reconciliación suave ante correcciones del servidor
├── battle/
│   ├── BattleViewState.kt        # Estado de solo lectura de combate (0 % cálculo de daño en cliente)
│   ├── BattleEventQueue.kt       # Cola secuencial paso a paso para animaciones/mensajes
│   └── BattleMessageFormatter.kt # Formateo en español desde data/i18n/es/battle.json
├── player/
│   └── ClientPlayerState.kt      # Estado confirmado de equipo, mochila, PC, Pokédex, dinero y mapa
└── ports/
    ├── SessionPort.kt            # Intenciones salientes y flujo de eventos entrantes (agnóstico al transporte)
    ├── AudioPort.kt              # Contrato de reproducción BGM / SFX / Cry / UI según volúmenes de SettingsStore
    └── AssetIndex.kt             # Resolución lógica speciesId / mapId / bgmId -> descriptor de recurso
```

### B. Conexión de la UI de Fase 3 a Datos y Estado Reales
- Hoy las 11 pantallas de Fase 3 usan listas y modelos de prueba en memoria para mantener la frontera de diseño limpia.
- Falta conectar `BagWindow`, `PokedexWindow`, `PcBoxWindow`, `BattleUiOverlay`, `DialogueOverlay`, `TrainerCardWindow`, `OverworldHudScreen` y `PreGameFlowScreen` con `CatalogSnapshot`, `ClientPlayerState` y `SessionPort`.

### C. Fase Visual y Audio Real (`M09`–`M10` + conversiones desde `assets_raw/`)
1. **Tilesets y Renderer Real de Hoenn:**
   - Micro-herramienta dedicada a hornear los `68` tilesets Emerald (`assets_raw/tilesets/` → `client/assets/tilesets/<id>/{bottom.png,top.png,anim/,tileset.json}`).
   - Renderer real por capas (`bottom` / entidades / `top`), bordes infinitos y conexiones de mapas reales (Villa Raíz ↔ Ruta 101 ↔ Pueblo Escaso ↔ Ruta 102...), **reemplazando definitivamente el mapa placeholder congelado** de `OverworldHudScreen.renderCrispOverworldTerrain()`.
2. **Sprites Completos y Caché LRU:**
   - Conversión puntual de `assets_raw/graphics/` → `client/assets/sprites/` (PNG RGBA con índice `0` transparente y variantes `shiny` desde `.pal`) para los >1,500 Pokémon, NPCs/overworld, puertas, clima, efectos de campo y animaciones de combate.
   - Integración de los **20 marcos de ventana de PBH** (`assets_raw/graphics/text_window/`, `windowFrameType 0..19` ya presente en `SettingsModels` pero aún sin cargar gráficos reales).
   - `AssetRegistry` con `AssetManager`, caché LRU acotada y `dispose()` estricto (cero fugas de VRAM).
3. **Motor de Audio (`AudioManager` implementando `AudioPort`):**
   - Reproducción de los `1,161` gritos (`cries/*.wav` en desarrollo + prueba de compresión `.ogg` para producción).
   - Exportación única de BGM (420) y SFX (110) a `.ogg` vía `agbplay` conservando loops exactos.
   - Enlace real a los controles de volumen, mute en segundo plano y salida `STEREO`/`MONO` de `SettingsOverlay`.

### D. Adaptación Móvil Android (Pospuesta explícitamente)
- Adaptar las 11 pantallas rediseñadas de Fase 3 a pantallas táctiles (objetivos táctiles ≥ 44–48 dp, reemplazo de tooltips *hover* por *long-press* o botón `?`, reorganización de ventanas anchas como Caja PC / Pokédex / Configuración en teléfonos pequeños).
- Implementar el editor táctil en vivo `HudLayoutEditor` (arrastrar, escalar, opacidad y restaurar D-Pad/botones).
- Validar empuje/reacomodo con teclado virtual IME en Chat, Login y buscadores de Mochila/PC/Pokédex.

### E. Reglas Técnicas Críticas Aprendidas en LibGDX (para no introducir regresiones)
- **No usar `replaceTopInLayer` con el mismo `overlayId`** sobre una ventana ya abierta (dispara `oldNode.onClosed()` y la cierra); usar un `FocusScope` persistente y actualizar con `setItems(...)`.
- **No invocar `ThemePropagation.propagate(this, theme)` dentro de `override fun applyTheme`** (produce `StackOverflowError`); propagar solo sobre contenedores hijos.
- **No llamar `applyTheme` desde un bloque `init` de clase base antes de inicializar propiedades de subclases** (orden de inicialización de Kotlin).
- **Límite JVM de 255 parámetros en `data class`:** mantener agrupadas las subpaletas en `UiColors` (como `TrainerCardColors` y `PreGameColors`) para no exceder el límite de `copy$default`.
- **Transparencia de PNG PBH:** los PNG de `assets_raw/graphics/` son modo indexado `P` con índice `0` opaco; toda extracción debe convertir a RGBA forzando índice `0 → (0,0,0,0)`.
