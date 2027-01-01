# Errores Técnicos Reales en Kotlin / LibGDX / Scene2D y Sus Soluciones (`pokemno_re`)

Catálogo de fallos concretos encontrados y resueltos durante el desarrollo de `client/core-gdx/`. Consultar antes de implementar o refactorizar ventanas, temas, overlays o extracción de recursos PBH.

---

## 1. `NullPointerException` por orden de inicialización en herencia Kotlin
- **Síntoma:** `Cannot invoke "...setStyle(...)" because "this.scrollPane" is null` al construir una subclase de `DraggableWindow` / ventana base.
- **Causa:** invocar un método `open`/`override` como `applyTheme()` dentro del bloque `init` de la superclase ejecuta el `override` de la subclase **antes** de que se inicialicen las propiedades de la subclase.
- **Regla:** nunca llamar a métodos sobreescribibles de refresco visual desde el `init` de una clase base; cada subclase invoca `applyTheme(theme)` al final de su propio `init`.

## 2. `StackOverflowError` en `ThemePropagation.propagate(...)`
- **Síntoma:** recursión infinita al recargar tema en vivo.
- **Causa:** llamar `ThemePropagation.propagate(this, theme)` dentro de `override fun applyTheme(theme)` vuelve a invocar `applyTheme` sobre `this`.
- **Regla:** propagar únicamente sobre contenedores hijos explícitos (p. ej. `arenaFrame`, `leftSidebar`, `statsFooter`), nunca sobre `this`.

## 3. Ventana que se cierra sola al cambiar pestaña o filtro (`OverlayStack`)
- **Síntoma:** `BagWindow` / `PcBoxWindow` / `PokedexWindow` desaparece al cambiar de bolsillo o escribir en el buscador.
- **Causa:** llamar `router.overlayStack.replaceTopInLayer(...)` reutilizando el mismo `overlayId` hace `pop` del nodo previo y dispara `oldNode.onClosed()`, cerrando la ventana.
- **Regla:** mantener **un único `FocusScope` persistente** (habitualmente `FocusPolicy.SpatialFallback`) y actualizar sus elementos in-place con `scope.setItems(...)` en vez de reemplazar el `OverlayNode`.

## 4. Tooltips fantasma en `(0, 0)` y doble borde de foco simultáneo
- **Síntoma:** al abrir una ventana o filtrar a lista vacía aparece un tooltip clavado en la esquina inferior izquierda, o dos casillas/controles muestran foco azul a la vez.
- **Causa:** `overlayStack.push(...)` dispara `onFocusChanged(true)` sobre el foco por defecto **antes** de que `ScrollPane` / `Table` ejecuten `layout()` (coordenadas `(0, 0)`), y los hooks QA resaltaban otro elemento sin limpiar el foco previo.
- **Regla:**
  - Usar un flag `suppressFocusTooltip` durante `open()` y `setupForQa()`.
  - Mostrar tooltips de foco solo cuando `isVisible && stage != null && width > 0f && height > 0f`.
  - Llamar `tooltip.hideTooltip()` siempre al reconstruir grillas/listas, al arrastrar la ventana y en `onFocusChanged(false)`.
  - Limpiar el estado visual de foco de todos los hermanos antes de fijar una selección QA.

## 5. `java.lang.ClassFormatError` en `UiColors` (límite JVM de 255 parámetros)
- **Síntoma:** compila en `compileKotlin`, pero falla al ejecutar `:core-gdx:test` con `ClassFormatError`.
- **Causa:** Kotlin genera `copy$default(...)` con parámetros adicionales de máscara de bits; un `data class` plano con ~220+ campos excede el límite estricto de 255 slots de parámetros de método en JVM.
- **Regla:** agrupar los colores específicos de cada pantalla grande en subestructuras `data class` dentro de `UiColors` (como `TrainerCardColors`, `PreGameColors`).

## 6. Fidelidad de pixel art, PNG indexados de PBH y capturas FBO
- **PNG indexados de PBH (`assets_raw/graphics/`):** vienen en modo `P` con color opaco en el índice `0` (menta/gris/morado). Toda extracción a `client/core-gdx/src/main/resources/icons/` debe convertir a `RGBA` forzando píxeles con índice `0` a `(0, 0, 0, 0)` (y para `icon.png` de Pokémon de `32×64`, recortar el primer frame superior `32×32`).
- **Escalado nítido:** aplicar siempre `Texture.TextureFilter.Nearest` y usar escalas enteras (`1×`, `2×`, `3×`...); evitar `setFontScale` fraccionarios (como `2.25f`) que emborronan fuentes bitmap.
- **Capturas offscreen con `FrameBuffer`:** los blends semitransparentes escriben alfa `< 1` en el FBO y destiñen scrims al exportar a PNG. Forzar el canal alfa de salida a `0xFF` por píxel antes de escribir el PNG para reflejar exactamente lo que compone la GPU en pantalla.

## 7. Recorte real con `...`, costuras de 1 px y límites de `stage`
- **Ellipsis real en `Table`:** sin `.minWidth(0f).prefWidth(0f)` en la celda padre o el `Label`, Scene2D prefiere ensanchar la tabla en vez de truncar con `...`.
- **Costura de 1 px en colas de bocadillo (`DialogueOverlay`):** añadir `tailImage` **después** de `bubbleTable` en orden Z con un solape de `2 px` sobre el borde inferior del globo.
- **Solapamiento en `960×540`:** limitar siempre el alto/ancho de ventanas arrastrables reservando la altura del Dock inferior (`sz.dockIconBtnSize`) y clamplear popovers laterales con un `maxTopY` debajo de la barra rápida superior.
- **Sprites en arena de combate:** anclar sprites con coordenadas normalizadas sobre `arenaFrame` y escalas enteras (`2×`/`3×`/`4×`) para que permanezcan centrados sobre las plataformas ovales en `960×540`, `1280×720` y `1920×1080`.
