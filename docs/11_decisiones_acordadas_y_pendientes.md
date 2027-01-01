# 11 — Registro de Decisiones Acordadas, Diferidas y Pendientes de Confirmación

> **Propósito:** Centralizar en un único registro verificable todas las decisiones firmes tomadas durante el desarrollo (para no reabrirlas ni contradecirlas) y todos los puntos que siguen abiertos a la espera de investigación, capturas o decisión explícita del responsable del proyecto.

---

## 1. Decisiones Abiertas — En Espera de Respuesta o Investigación

### D1. Arquitectura de Servidor MMO, Protocolo de Red y Base de Datos *(Punto 2)*
- **Estado:** **En pausa esperando investigación del usuario** (*«para el punto 2 yo ya te aviso cuando termine investigar la mejor alternativa»*).
- **Restricción fija ya acordada:** **NO usar Protobuf**.
- **Qué falta definir para desbloquear `backend/cmd/server/`, `database/` y `contracts/`:**
  1. Motor de base de datos persistente (PostgreSQL 17 según `docs/06_*` u otra alternativa) y estrategia de caché/sesiones.
  2. Transporte y protocolo Cliente ↔ Servidor (WebSocket JSON, TCP/QUIC, REST + WS, etc.) para implementar `SessionPort` en el cliente y el gateway en Go.
  3. Modelo de concurrencia del servidor autoritativo (canales/instancias de mapa, visibilidad *interest management*, autenticación de cuentas/personajes y persistencia de `catalog_overrides`).

### D2. Orden del Siguiente Bloque de Trabajo en `client/`
- **Estado:** Listo para elegir tras cerrar Fase 3 (11/11 pantallas Desktop aprobadas).
- **Opciones disponibles para priorizar:**
  1. **Cimiento 5 (`core-logic`):** colisiones y elevación sobre `data/world/`, locomoción/reconciliación, cola de batalla (`BattleEventQueue`/`BattleMessageFormatter`), `ClientPlayerState` y puertos (`SessionPort`, `AudioPort`, `AssetIndex`).
  2. **Fase Visual y Audio real (`M09`–`M10`):** hornear los 68 tilesets Emerald, construir el renderer real de Hoenn (reemplazando el mapa provisional congelado), convertir sprites completos RGBA/shiny + caché LRU, cargar los 20 marcos de diálogo PBH e implementar `AudioManager` (`.wav`/`.ogg` + BGM/SFX vía `agbplay`).
  3. **Adaptación móvil Android:** adaptar las 11 pantallas de Fase 3 a tacto + `HudLayoutEditor` + IME.
  4. **Pasar primero al Servidor/BD (D1)** en cuanto concluya la investigación del usuario.

### D3. Capturas Faltantes de Pantallas Pospuestas y Confirmación de Provisionales
- **Estado:** Pospuestas deliberadamente para no inventar estética sin referencia.
- **Pantallas sin captura en `/home/f4nk1/Pictures/`:**
  - Resumen de Pokémon (*Pokémon Summary*).
  - Tienda (*Poké Mart*).
  - Detalle individual de especie en Pokédex.
  - Ventanas sociales MMO (`Amigos`, `Equipo/Clan`, `Mercado Global/GTL`, `Correo`, `Tienda de Regalos`, pestaña `Utilidades` de Ajustes).
- **Elementos provisionales actuales:** `ProvisionalConfirmDialog`, menú contextual de objeto en Mochila y acciones contextuales en Equipo.
- **Decisión pendiente:** aportar capturas cuando se quieran abordar, o autorizar su diseño limpio usando exclusivamente los componentes aprobados de Fase 2; y confirmar si los elementos provisionales quedan como definitivos.

### D4. Destino Final de la Carpeta `tools/`
- **Estado:** **Congelada sin cambios por indicación del usuario** (*«no hacemos nada de momento con tools/ primero terminamos con todo y de ahi con calma ya veo que hacer»*).
- **Situación actual:** 5 módulos Go en `go.work` (`22` archivos `.go`, `15,456` líneas).
- **Decisión pendiente:** al finalizar el resto del proyecto, decidir si se mantienen en el repo como herramientas oficiales de regeneración/auditoría (`--check`), se mueven a un repositorio/carpeta aparte o se retiran.

### D5. Estrategia de Pruebas Extendidas y Revisión de Código IA *(Punto 4)*
- **Estado:** En pausa (*«la 2 y 4 quedan ahi»*).
- **Situación actual:**
  - `backend/` tiene `15` tests en `gamedata/loader` y `testutil`; `35` paquetes internos no tienen `*_test.go` propios.
  - `pbh_src_include_go_package_map(1).txt` contiene `623` marcas `--- cuidado revisar por ser implementacion de IA`.
  - Existen 2 archivos en `backend/internal/constants/` (`fame_checker.go` y `trainer_tower.go`) señalados como `AUDITORIA MAP_MISMATCH` frente a su etiqueta `[frlg-pendiente]`.
- **Decisión pendiente:** definir qué baterías de `Pokeemerald-Base-Hispana/test/` portar primero sobre `testutil` con `data/` real, qué módulos críticos priorizar para revisión humana y qué hacer con los 2 archivos FRLG de `constants/`.

### D6. Publicación Git (`push`) y Limpieza Menor de Desarrollo
- **Estado:**
  - **16 commits locales** en `main` sin `push` a `origin/main` (respetando la regla de commits solo en local).
  - `DesignSystemGalleryScreen.kt` (`--screen=gallery`) sigue en `core-gdx` como pantalla de QA del sistema de diseño.
  - `assets_raw/` permanece en la raíz del proyecto (ignorado en `.gitignore`), como se decidió dejar por ahora.
- **Decisión pendiente:** cuándo hacer `push`, si mantener `--screen=gallery` permanentemente o retirarla en producción, y si conservar o retirar `assets_raw/` una vez generados los assets finales en `client/assets/`.

### D7. Cierre Definitivo del Repositorio Legado `/home/f4nk1/Projects/pokemno`
- **Estado:** Se descartaron sus scripts `.py` y su arquitectura; el cliente Kotlin/LibGDX actual se diseñó y construyó desde cero bajo reglas clean-room.
- **Decisión pendiente:** confirmar si `/home/f4nk1/Projects/pokemno` se da por descartado definitivamente sin rescatar nada adicional.

---

## 2. Decisiones Ya Cerradas (Acuerdos Firmes)

| Área | Decisión cerrada | Referencia / Efecto |
|---|---|---|
| **Normas de portado** | Informar antes de editar, cero cambios de golpe, cero inventos, no modificar documentos históricos en `docs/`. | `AGENTS.md` |
| **Arquitectura Backend** | Propuesta A (espejo semántico PBH) + DAG estricto + cero globales mutables exportadas + desacoplo vía `*Port`. | `docs/06_fase2_arquitectura_y_mapa_modulos_MODIFICADO_propuesta_A.md` |
| **Persistencia P09** | Opción A (contratos ACID `PlayerSaveRepository` + `MemorySaveStore`); XOR de memoria GBA descartado. | Commit `741c2e6` |
| **Catálogo `data/`** | Formato JSON modular (sin Protobuf), extracción directa sin invención IA, Opción B1 aplicada (`ingame_trades.json` y `default_winners.json` en `data/`; los 4 casos técnicos en Go). | Commit `b325b97` |
| **Alcance FRLG** | Los 20 archivos `[frlg-pendiente]` quedan diferidos/abandonados hasta tener Esmeralda sólido en producción. | `pbh_src_include_go_package_map(1).txt` |
| **Recursos originales** | Mantener originales de PBH intactos en `assets_raw/` (ignorado en `.gitignore`) y convertir solo por trozos al desarrollar cada módulo visual/audio del cliente. | Bloque B |
| **Gritos de Pokémon** | Ambas alternativas: usar los `1,161` `.wav` directos en desarrollo y probar/afinar compresión `.ogg` para producción. | Bloque B / `docs/08_*` |
| **Motor de Cliente** | Kotlin + LibGDX (Godot descartado), PC + Android (iOS listo por `PlatformBridge`), sin scripts `.py` monolíticos. | `client/` (Cimientos 1–4) |
| **Estética UI** | Réplica fiel a las 67 capturas de `/home/f4nk1/Pictures/`, 100 % español, tokens centralizados, pixel art `Nearest`, cero neones/cyberpunk/emojis. | Fases 1–3 (`186e878`..`c6c70dc`) |
| **Mapa provisional** | El mapa de prueba en `OverworldHudScreen.renderCrispOverworldTerrain()` permanece congelado sin añadidos ni mejoras hasta la fase de renderer real de mapas PBH. | Commit `7b57cf4` |
| **Flujo de commits** | Commits locales por hito/pantalla aprobada; nunca hacer `git push` sin orden explícita. | `main` (`16` commits locales) |
