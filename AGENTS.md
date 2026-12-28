---
description: Normas estrictas de portado clean-room de Pokeemerald-Base-Hispana (PBH) a Go en pokemno_re
---

# Reglas de Trabajo — `pokemno_re` (PBH → Go)

## 1. Informar antes de editar
- **Nunca aplicar cambios de golpe** ni introducir refactorizaciones o extensiones no solicitadas.
- Antes de crear, modificar o reorganizar archivos, presentar un análisis concreto de lo encontrado en el código real y esperar confirmación.

## 2. Integridad de código y archivos
- **Mover archivos existentes solo con `mv` / `git mv`:** jamás leer un archivo para reescribirlo en otra ruta. Verificar integridad (`sha256sum` / `git diff`) y compilación (`go build`, `go vet`) tras mover.
- **No modificar documentos históricos en `docs/`:** si hace falta actualizar un documento de `docs/`, crear un archivo nuevo con un nombre que indique explícitamente que es una versión modificada, dejando el original intacto.

## 3. Protocolo obligatorio antes de portar cualquier archivo de PBH
Repositorio de referencia local: `/home/f4nk1/Projects/Pokeemerald-Base-Hispana/`.

1. **Analizar el par `.h` / `.c` y su contexto completo:**
   - Verificar siempre ambos sentidos (`.c` ↔ `.h`) y buscar todas las ocurrencias relacionadas por nombre en PBH.
   - Si comparten contexto y lógica, validar su relación real y unificarlos coherentemente en el port Go; no mezclar código de archivos ajenos dentro de un `.go` cuya cabecera `// PBH Ref:` apunta a otro origen sin aprobación previa.
2. **Rastrear toda dependencia hasta su origen real (cero inventos):**
   - Antes de escribir código, rastrear cada constante, enum, macro, tipo y función externa que usa el `.c`/`.h` hasta su definición original en PBH.
   - Si el tipo o constante ya existe en `backend/internal/constants/` (p. ej. `constants.FlagID`, `constants.Gen`, `constants.HoursPerDay`), **importarlo y usarlo siempre**; nunca redefinirlo localmente ni degradarlo a primitivos sueltos.
   - Si el origen en PBH estaba marcado como `[descartar]` en el mapa de trabajo, **no inventar un sustituto local**: rescatarlo donde corresponda (p. ej. `constants/`), documentarlo en el `.txt` e informarlo.
3. **Fidelidad completa en la traducción:**
   - Traducir la lógica completa de PBH con todas sus condiciones y casos borde (p. ej. consumo exacto de tiradas RNG en `lo == hi` / `min == max`, todas las ramas `#if` configurables, aritmética de punto fijo determinista).
   - No inventar hooks, abstracciones extra, campos muertos, globales mutables ni campos de hardware GBA descartado sin acordarlo antes.
   - Si una extensión de Go no existe en PBH (p. ej. una constante para sustituir una macro de C en `const`/`case`), comprobar primero que no existe en PBH, documentar explícitamente que fue agregada en Go y anotarlo en el `.txt`.

## 4. Arquitectura de paquetes y documentación de control
- Respetar la **Propuesta A** y el DAG definido en `pbh_src_include_go_package_map(1).txt`:
  - `backend/internal/constants/`: única fuente de verdad para constantes y enums de `include/constants/`.
  - `backend/internal/config/`: reglas configurables (`include/config/` y configuraciones derivadas explícitamente acordadas).
  - `backend/internal/core/`: primitivas puras **sin dependencias internas** (`core/rng`, `core/mathutil`).
- **Trazabilidad en `pbh_src_include_go_package_map(1).txt`:**
  - Documentar en este archivo toda unión `.h`/`.c`, rescate desde `[descartar]`, extensión Go o decisión especial (como constantes incluidas comentadas).
  - Marcar toda implementación o modificación hecha por IA con `--- cuidado revisar por ser implementacion de IA`.
- **Alcance FRLG:** todo archivo exclusivo de FireRed/LeafGreen permanece marcado como `[frlg-pendiente]` y excluido de implementación hasta evaluación futura.
