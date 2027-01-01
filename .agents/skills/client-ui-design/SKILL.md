---
name: client-ui-design
description: >-
  Runbook y normas estrictas de diseño, migración y verificación visual GPU para la
  interfaz Kotlin/LibGDX del cliente en pokemno_re (client/core-gdx/). Usar siempre
  al diseñar, modificar, auditar o depurar pantallas, componentes de uikit/, temas
  (DesignTokens/ThemeEngine), iconos PBH (IconAtlas) o layouts móviles en client/.
---

# Diseño y Verificación Visual de UI — Cliente `pokemno_re` (Kotlin + LibGDX)

Procedimiento estándar e invariantes obligatorios para cualquier trabajo de interfaz en `client/`.

---

## 1. Invariantes No Negociables del Cliente

1. **Separación lógica vs. motor gráfico:**
   - Todo lo que no dibuja en pantalla (`gamedata`, `constants`, `i18n`, `input`, `focus`, `overlay`, `settings`, `world`, `battle`, `player`, `ports`) vive en `client/core-logic/` (**0 imports de LibGDX/OpenGL**).
   - `client/core-gdx/` solo implementa renderizado, temas, adaptadores de entrada y pantallas Scene2D.
2. **Referencias sobre criterio propio:**
   - Las capturas de referencia en `/home/f4nk1/Pictures/` mandan sobre cualquier criterio estético.
   - Si falta la captura de una pantalla (p. ej. Resumen de Pokémon, Tienda, detalle individual de Pokédex o ventanas sociales MMO), **preguntar o marcarla pospuesta** en lugar de inventarla.
3. **Estética sobria y prohibiciones absolutas:**
   - Prohibidos neones, brillos decorativos, degradados futuristas, estética cyberpunk, tarjetas estilo app web, esquinas exageradamente redondeadas y emojis como iconos.
   - Prohibido escribir colores (`Color(...)`), tamaños o márgenes a mano dentro de pantallas o componentes: **100 % centralizado** en `DesignTokens.kt`, `ThemeEngine.kt` e `IconAtlas.kt`.
   - Prohibido dejar botones sin acción real o sin estado `DISABLED` explícito.
   - Interfaz **100 % en español** (con soporte UTF-8 real: `áéíóúüñ¡¿`).
   - Todo pixel art y recurso PBH usa filtro `TextureFilter.Nearest` y escalas enteras (`1×`, `2×`, `3×`...).
4. **Fronteras de alcance:**
   - No mezclar lógica de juego, red, guardado ni mejoras al mapa provisional congelado (`OverworldHudScreen.renderCrispOverworldTerrain()`) dentro de tareas puramente visuales.
   - Todo componente interactivo implementa los **5 estados explícitos** (`NORMAL`, `HOVER`, `PRESSED`, `SELECTED`, `DISABLED`) y soporta navegación completa por teclado, ratón y mando mediante `InputRouter`, `FocusScope` y `OverlayStack`.

---

## 2. Flujo Obligatorio por Pantalla / Componente

1. **Inspeccionar referencias primero:** leer las capturas relevantes de `/home/f4nk1/Pictures/` a resolución `high` y anotar jerarquía, paleta hex, bordes (`1px`/`2px`), densidad, estados y proporciones.
2. **Extender primero el tema/atlas central:**
   - Si hacen falta colores o dimensiones nuevas, añadirlos en `DesignTokens.kt` (agrupando subpaletas en `data class` anidadas dentro de `UiColors` para no cruzar el límite JVM de 255 parámetros) y en `ThemeEngine.kt`.
   - Si hacen falta sprites/iconos de PBH, extraerlos desde `assets_raw/graphics/` convirtiendo índice `0` de PNG indexado (`mode P`) a transparente `(0,0,0,0)` en `client/core-gdx/src/main/resources/icons/`.
3. **Implementar usando solo componentes base aprobados (`uikit/`):**
   - `DraggableWindow`, `UiButton`, `UiTabBar`, `UiList`, `ItemSlot`, `HpBar`/`ExpBar`, `UiTooltip`, `ChatPanel`, `ProvisionalConfirmDialog` (solo cuando el usuario apruebe un elemento provisional).
   - Consultar [references/libgdx-pitfalls.md](./references/libgdx-pitfalls.md) antes de tocar `OverlayStack`, `applyTheme`, tooltips, `ScrollPane` o capturas FBO.
4. **Conectar navegación y modos QA:**
   - Conectar la pantalla desde sus puntos reales de acceso (Dock, Menú `Esc`, flujos previos, `layoutHud()`, `applyTheme()`).
   - Añadir flags `--popup=` en `PokemnoGame.kt` para capturar todos los estados críticos automáticamente.

---

## 3. Runbook Obligatorio de Control de Calidad (Compilación + GPU Real)

Nunca declarar una pantalla lista solo porque compila. Ejecutar siempre:

1. **Compilación estricta (`-Werror`), pruebas y APK Android:**
   ```bash
   cd /home/f4nk1/Projects/pokemno_re/client
   JAVA_HOME=/usr/lib/jvm/java-21-openjdk ./gradlew \
     :core-logic:test :core-gdx:test :desktop:compileKotlin :android:assembleDebug
   ```
2. **Capturas GPU reales (FBO opaco exacto) cubriendo mínimo 4 escenarios:**
   - Vista principal en **`1280×720`**.
   - Estado interactivo (tooltip/submenú/selección) en **`1280×720`**.
   - **Lista o búsqueda vacía** en **`1280×720`** (verificar mensaje limpio y cero tooltips fantasma).
   - **Resolución compacta `960×540` con textos largos** (verificar recorte real con `...`, cero solapamientos con HUD/Dock/Equipo y márgenes limpios).
   - **Full HD `1920×1080`** (verificar escalado nítido `Nearest`, sin borrosidad ni estiramientos).

   Comando de captura:
   ```bash
   JAVA_HOME=/usr/lib/jvm/java-21-openjdk ./gradlew :desktop:run \
     --args="--screen=hud --capture-dir=<dir> --capture-tag=<tag> --width=1280 --height=720 --popup=<modo>"
   ```
3. **Auditoría visual obligatoria:**
   - Abrir **todas** las capturas generadas a resolución `high` y compararlas pixel a pixel contra las referencias en `/home/f4nk1/Pictures/`.
   - Revisar: contraste de textos pequeños/deshabilitados, cero doble foco azul simultáneo, cero recorte accidental en pestañas/botones, cero solapamiento de cantidades sobre sprites, alineación de barras y cifras, y pixel art nítido.
   - Si aparece cualquier defecto, **corregirlo, recompilar, recapturar y volver a inspeccionar** antes de entregar.
4. **Cierre controlado:**
   - Presentar informe con capturas al usuario y **esperar aprobación explícita** antes de hacer el commit local (sin `push`) y pasar a la siguiente pantalla.
