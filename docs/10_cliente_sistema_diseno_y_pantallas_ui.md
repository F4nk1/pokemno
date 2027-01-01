# 10 — Sistema de Diseño (Fase 2) y Catálogo Completo de Pantallas UI (Fase 3)

> **Propósito:** Documentar la especificación exacta del sistema de diseño aprobado, los componentes reutilizables en `client/core-gdx/`, las 11 pantallas aprobadas de Fase 3, sus recursos gráficos PBH, los modos de prueba/captura QA, los elementos provisionales y las pantallas pospuestas.

---

## 1. Reglas Estéticas Estrictas del Rediseño

- **Fuente de autoridad visual:** las `67` capturas de referencia en `/home/f4nk1/Pictures/` (`screenshot-1797908512.png` a `screenshot-1797909411.png`).
- **Prohibiciones permanentes:**
  - Cero neones, brillos decorativos, degradados futuristas o estética cyberpunk.
  - Cero tarjetas estilo app web, esquinas exageradamente redondeadas o emojis como iconos.
  - Cero colores, tamaños o márgenes escritos a mano dentro de componentes (100 % centralizados en `DesignTokens` y `ThemeEngine`).
  - Cero botones muertos (todo control tiene acción funcional o feedback claro, o estado `DISABLED` real).
- **Requisitos obligatorios:**
  - Interfaz 100 % en **español** con tildes, `ñ`, `¡`, `¿`.
  - Pixel art escalado estrictamente con filtro **`Nearest`** (sin borrosidad).
  - Control de calidad visual en múltiples resoluciones (`960×540`, `1280×720`, `1920×1080`), textos largos con recorte `...` y estados vacíos.

---

## 2. Sistema de Diseño Central (`client/core-gdx/.../theme/` y `uikit/`)

### Núcleo de Tema y Recursos
| Archivo | Responsabilidad |
|---|---|
| `theme/DesignTokens.kt` | Fuente única de colores (presets `DARK`, `LIGHT`, `EMERALD_CLASSIC`, `HIGH_CONTRAST` + remapeo de daltonismo + subgrupos `TrainerCardColors` y `PreGameColors`), espaciados, bordes y dimensiones. |
| `theme/ThemeEngine.kt` | Genera NinePatch/drawables por estado (`NORMAL`, `HOVER`, `PRESSED`, `SELECTED`, `DISABLED`), marcos, pestañas trapezoidales, bocadillos de diálogo, cuadrícula de retrato y gestión segura de texturas retiradas. |
| `theme/FontProvider.kt` + `FontRole.kt` | 3 tipografías TTF UTF-8 embebidas (`pixel_classic.ttf`, `clean_sans.ttf`, `high_legibility.ttf`) recargables en vivo por rol (`UI_BODY`, `DIALOGUE`, `CHAT`, `TITLE`, `CAPTION`, `STATS_MONO`). |
| `theme/IconAtlas.kt` | Iconos pixel art procedurales (cero emojis) + carga `Nearest` de `221` sprites/iconos PBH RGBA en `client/core-gdx/src/main/resources/icons/`: `items/` (`75`), `pokemon/` (`70`), `battle/` (`39`: sprites `front`/`back` 64×64 + 3 categorías), `types/` (`18`), `trainer/` (`12`: `brendan`, `may`, `steven`, `rayquaza` + `badge_0..7`) y `status/` (`7`). |

### Componentes Base Aprobados (`client/core-gdx/.../uikit/`)
Solo existen estos archivos limpios (tras eliminar los 4 archivos obsoletos de Cimiento 4):
1. `DraggableWindow.kt` — Ventana arrastrable Familia A (`#3E505E` cabecera / `#3A3F42` cuerpo) con límites en pantalla y botón `×`.
2. `UiButton.kt` — Variantes `STANDARD`, `DANGER`, `MENU_ROW`, `MENU_ROW_DANGER`, `ESC_MENU_TILE`, `ESC_MENU_DANGER`, `ESC_HEADER_BTN`, `BATTLE_COMMAND`, `ICON`.
3. `UiTabBar.kt` — Estilos `CLASSIC_TOP`, `BAG_TRAPEZOID` (con iconos PBH desaturados cuando están inactivos), `SIDEBAR_VERTICAL`, `CHAT_COMPACT`.
4. `UiList.kt` — Lista desplazable con filas alternas, recorte `...` y columna derecha `xN`.
5. `ItemSlot.kt` — Casilla 48×52 con zona de sprite separada de la franja de cantidad (cero solapamiento).
6. `HpBar.kt` — Barras `HpBar` (2 tonos planos verde/amarillo/rojo + deshabilitado) y `ExpBar` alineadas por columnas.
7. `UiTooltip.kt` — Variantes `INSPECTION_LIGHT` (blanco con puntero) y `HUD_DARK` (oscuro con insignia de tecla).
8. `ChatPanel.kt` — Chat colapsable/expandible con canales, prefijo blanco, texto crema/azul, enlaces y captura de teclado segura.
9. `ProvisionalConfirmDialog.kt` — Modal de confirmación (Sí/No) marcado explícitamente como **provisional**, con foco inicial en `Cancelar` en acciones destructivas.
10. `UiKitBase.kt` + `UiControlState.kt` — `ThemeAware`, `ThemePropagation`, `ThemedLabel`, `ToastBanner`, `FocusBoundsHelper`.

> **Herramienta de QA conservada:** `showcase/DesignSystemGalleryScreen.kt` (accesible con `--screen=gallery`). `ComponentShowcaseApp.kt` ya fue eliminada.

---

## 3. Catálogo de las 11 Pantallas Aprobadas (Fase 3)

| # | Pantalla | Archivo(s) `.kt` | Referencias `Pictures/` | Conexiones y detalles relevantes |
|---|---|---|---|---|
| **1** | **HUD y Chat** | `OverworldHudScreen.kt`, `ChatPanel.kt` | `8552`–`8634`, `8740`, `8863`–`8941`, `8997`–`9007`, `9339`–`9347` | Info superior izquierda sin caja, barra rápida 1–9 paginada, barra lateral de equipo, chat colapsable/expandible, dock inferior derecho + popups `COMUNIDAD`/`JCJ`/`MENÚ`. **Restricción activa:** el mapa placeholder de `renderCrispOverworldTerrain()` está **congelado** sin cambios hasta la fase de renderer real. |
| **2** | **Menú `Esc`** | `EscMenuOverlay.kt` | `9025`, `9030` | Overlay central de 4 columnas (`TÚ`, `COMUNIDAD`, `JCJ`, `SESIÓN`) con cabecera de estado, atajos y confirmaciones provisionales para `Cerrar sesión` y `Salir`. |
| **3** | **Equipo** | `PartyHoverPopover.kt` + `OverworldHudScreen.kt` | `8916`, `8941`, `8953`, `8959` | Barra lateral interactiva + popover detallado con sprite, PS/EXP, naturaleza coloreada (`+`/`-`), objeto equipado, badges PBH de tipo y estado (`PAR`/`ENV`/`DEB`), y **menú provisional** de acciones (líder, seguidor, quitar objeto, curar). |
| **4** | **Mochila** | `BagWindow.kt` | `8643`–`8723` | 8 pestañas trapezoidales PBH, buscador vivo (`InputRouter.textCapture`), grilla de `ItemSlot`, lista 2 columnas de MT/MO, tooltip blanco y **menú contextual provisional** (Usar, Registrar en barra rápida, Tirar con confirmación). |
| **5** | **Batalla (solo UI)** | `BattleUiOverlay.kt` | `9218`–`9308` | 5 modos interactivos (`MAIN`, `FIGHT` + tooltip blanco de movimiento, `BAG`, `POKEMON` 3×2, `MESSAGE`), HUD enemigo/jugador, sprites PBH 64×64 (`front`/`back`) centrados sobre plataformas y barra rápida de combate. Accesible desde `JCJ → Vista de combate (UI)`. |
| **6** | **Configuración** | `SettingsOverlay.kt` | `9332`–`9411` | Migrado a `DraggableWindow` + `UiTabBar(SIDEBAR_VERTICAL)` + grilla 2 columnas `#405564`, controles en vivo (`ActionMap`, fuentes, escala, tema, audio, accesibilidad), rollback con `Cancelar` y temporizador 10 s de pantalla. Accesible desde Inicio, Menú `Esc` y atajo `MENU`. |
| **7** | **Diálogos** | `DialogueOverlay.kt` | `9124`, `9164`–`9187` | Bocadillo blanco con cola diagonal sin costura, indicador de avance, menú flotante oscuro (`#363B40`) y velocidad de texto conectada en vivo a `OptionsTextSpeed` / `reduceMotion`. Accesible al pulsar el NPC `[ARPT] Jorgitxxd` o el terminal PC. |
| **8** | **Caja PC** | `PcBoxWindow.kt` | `9139`–`9151` | Panel izquierdo (sprite PBH 64×64, tipos, IVs `0` rojo / `31` verde, EVs, marcas, 4 movimientos) + panel derecho (pestañas `B1..B11`, `+` nueva caja, grilla `10×6`, columna Equipo de 6 ranuras, mover/intercambiar, ordenar, búsqueda con atenuación, tooltip blanco y liberación con confirmación). |
| **9** | **Pokédex** | `PokedexWindow.kt` | `8787`, `8827` | Barra de 5 filtros (Región Nacional/Hoenn/Kanto, buscador vivo, estado, mapa Ruta 102, categorías competitivas), cuadrícula desplazable 7–12 columnas en marco oscuro hundido con `70` especies PBH (4 estados: silueta, visto, borde verde EO, borde azul obtenido/foco), tooltip blanco y pie de progreso de 2 filas. |
| **10** | **Ficha de Entrenador** | `TrainerCardWindow.kt` | `8838` | Tarjeta arrastrable con cabecera plateada rayada, sello `POKEMNO`, pestaña diagonal `Emitida`, retrato cuadriculado con Bruno PBH a 2× (`128×128`), 5 filas de estadísticas con iconos pixel art propios y estuche inferior con las 8 medallas reales de Hoenn extraídas de PBH e inspección por tooltip. |
| **11** | **Inicio, Servidores y Personaje** | `PreGameFlowScreen.kt` | `8512`, `8528`, `8540` | Flujo circular completo: `INICIO DE SESIÓN` (damero oscuro + Rayquaza PBH + `POKEMNO` + `Datos cargados` + `Anuncios` + 8 botones utilitarios con `Configuración` en vivo) → `SELECCIÓN DE SERVIDOR` (activo + mantenimiento deshabilitado) → `Selección de personaje` (3 tarjetas con Bruno/Aura/Máximo PBH y equipos 3×2, crear/eliminar) → entra a `OverworldHudScreen` sincronizando el entrenador activo, y `Cerrar sesión` regresa a Inicio. |

---

## 4. Pantallas Pospuestas y Elementos Provisionales

### Pantallas pospuestas fuera de Fase 3 (sin captura en `Pictures/`)
- **Resumen de Pokémon** (*Pokémon Summary*).
- **Tienda** (*Poké Mart*).
- **Detalle individual de especie de Pokédex** (hoy pulsar una casilla selecciona y notifica que el detalle está pospuesto).
- **Ventanas sociales MMO:** `Amigos [V]`, `Equipo / Clan [G]`, `Mercado Global / GTL [P]`, `Correo`, `Tienda de Regalos` y pestaña `Utilidades` de Configuración.
- **Adaptación de interfaz móvil Android.**

### Elementos marcados como provisionales (usando componentes aprobados de Fase 2)
- `ProvisionalConfirmDialog` (salir, cerrar sesión, tirar objeto, liberar Pokémon, eliminar personaje).
- Menú contextual de objeto en `BagWindow` (`Usar`, `Registrar`, `Tirar`).
- Menú contextual de acciones al pulsar un miembro en la barra lateral de `Equipo`.

---

## 5. Ejecución y Flags CLI / QA Disponibles (`DesktopLauncher.kt` y `PokemnoGame.kt`)

```bash
cd /home/f4nk1/Projects/pokemno_re/client
JAVA_HOME=/usr/lib/jvm/java-21-openjdk ./gradlew :desktop:run
```

- `--screen=login` *(por defecto en Desktop)* · `--screen=hud` · `--screen=gallery`
- `--width=<px>` · `--height=<px>` · `--capture-dir=<ruta>` · `--capture-tag=<nombre>`
- `--chat-open=true` · `--collapsed-chat=true` · `--empty-list=true` · `--long-text=true` · `--tooltip=hotbar|dock`
- `--popup=<modo>`: `menu`, `community`, `pvp`, `esc-menu`, `esc-confirm`, `party-hover`, `party-nature`, `party-status-largo`, `party-actions`, `bag-items`, `bag-pokeballs`, `bag-tm-menu`, `bag-empty`, `bag-search-empty`, `bag-compact-largo`, `bag-medicine`, `battle-main`, `battle-fight-tooltip`, `battle-bag`, `battle-bag-empty`, `battle-pokemon`, `battle-compact-largo`, `battle-fhd-msg`, `settings-interface`, `settings-audio`, `settings-controls`, `settings-compact-largo`, `settings-fhd`, `dialogue-pc`, `dialogue-npc`, `dialogue-compact-largo`, `pc-main`, `pc-tooltip`, `pc-empty`, `pc-compact-largo`, `pc-fhd-filter`, `pokedex-main`, `pokedex-empty`, `pokedex-compact-hoenn`, `pokedex-fhd`, `trainer-main`, `trainer-tooltip`, `trainer-compact-largo`, `trainer-fhd`, `login-main`, `server-select`, `char-select`, `char-empty`, `login-compact`, `char-fhd`.
