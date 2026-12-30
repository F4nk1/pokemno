---
name: pbh-port-verify
description: >-
  Runbook de verificación completa para hitos de portado PBH -> Go en pokemno_re.
  Usar al cerrar cualquier hito o fase (P09-P12), tras modificar generadores en tools/,
  o antes de actualizar pbh_src_include_go_package_map(1).txt.
---

# Verificación de Hitos y Cierre de Fase (`pokemno_re`)

Procedimiento estándar de validación antes de dar por completado cualquier hito o fase en `pokemno_re`.

## 1. Compilación, análisis estático e higiene

Ejecutar desde la raíz `/home/f4nk1/Projects/pokemno_re`:

1. Formato y compilación:
   ```bash
   gofmt -l backend/internal/ tools/
   (cd backend && go build -gcflags="-e" ./... && go vet ./...)
   ```
2. Compilación de herramientas (sin dejar binarios en el repo):
   ```bash
   (cd tools/pbh-world-data && go build -o /dev/null -gcflags="-e" . && go vet ./...)
   (cd tools/pbh-battle-scripts && go build -o /dev/null -gcflags="-e" . && go vet ./...)
   (cd tools/pbh-overworld-scripts && go build -o /dev/null -gcflags="-e" . && go vet ./...)
   (cd tools/pbh-frontier-data && go build -o /dev/null -gcflags="-e" . && go vet ./...)
   ```
3. Diagnósticos de `gopls` sobre los paquetes tocados:
   ```bash
   (cd backend && ~/go/bin/gopls check ./internal/<paquete>/*.go)
   ```
4. Invariantes de arquitectura y documentos históricos:
   ```bash
   grep -rn '^var [A-Z]' backend/internal/<paquetes_tocados>/ || echo "0 exported vars"
   git diff --stat docs/
   ```
   - `grep` debe devolver **0 coincidencias** en los paquetes nuevos/modificados.
   - `git diff --stat docs/` debe estar **vacío**.

## 2. Integridad determinista de generadores (`--check`)

Ejecutar siempre desde la **raíz del repositorio** (usan rutas relativas a `backend/internal/`):

```bash
go run ./tools/pbh-world-data --pbh /home/f4nk1/Projects/Pokeemerald-Base-Hispana --check
go run ./tools/pbh-battle-scripts --pbh /home/f4nk1/Projects/Pokeemerald-Base-Hispana --check
go run ./tools/pbh-overworld-scripts --pbh /home/f4nk1/Projects/Pokeemerald-Base-Hispana \
  --out-go /home/f4nk1/Projects/pokemno_re/backend/internal/scriptvm/script_ids_gen.go --check
go run ./tools/pbh-frontier-data --pbh /home/f4nk1/Projects/Pokeemerald-Base-Hispana --check
```

- Verificar **0 avisos** en `pbh-overworld-scripts`.
- Si se modifican parsers de cabeceras C en `tools/`, comprobar siempre que `flags_frlg.h` y `metatile_behaviors_frlg.h` queden excluidos y que `vars_frlg.h` se cargue antes de `vars.h` (`include/constants/vars.h:4`).

## 3. Ejecución de pruebas y suites de regresión

Para ejecutar suites aisladas sin ensuciar el repositorio:

1. Preparar directorio temporal en `/tmp/pokemno_verify` copiando `backend/` y las carpetas `*_check` relevantes (eliminando cualquier `go.mod` anidado como el de `gamedata_check/`).
2. Emitir datos reales de Emerald si se corren pruebas de mundo/scripts:
   - `pbh-world-data --out /tmp/pokemno_verify/world_data --check` → `PBH_M1_WORLD_DATA_DIR`
   - `pbh-overworld-scripts --out /tmp/pokemno_verify/scripts_data --out-go ... --check` → `PBH_M6_SCRIPTS_DIR`
3. Ejecutar todas las suites afectadas y de regresión (`world_check`, `battle_check`, `economy_check`, `mon_audit_check`, `gamedata_check`, más las nuevas de P09–P12).
4. **Limpiar siempre `/tmp/pokemno_verify`** al finalizar.

## 4. Auditoría de `pbh_src_include_go_package_map(1).txt`

Al actualizar trazabilidad en `pbh_src_include_go_package_map(1).txt`:

1. Comparar por **(sección `src`/`include`, subdirectorio/etiqueta, nombre de archivo)** — nunca solo por basename (evita colisiones como `include/constants/siirtc.h` vs `include/siirtc.h`).
2. Nunca escribir etiquetas entre corchetes (`[frlg-pendiente]`, `[descartar]`, `[P##]`) dentro de comentarios libres para no distorsionar `grep`.
3. Verificar con conteo automático antes y después que:
   - El total de archivos mapeados siga siendo **996** (`src/: 546 | include/: 450`).
   - Los contadores del encabezado (`[P##]`, `[frlg-pendiente]`, `[descartar]`, `[descartar] [grafico]`) coincidan exactamente con las líneas del cuerpo.
   - Toda línea modificada o implementada por IA incluya `--- cuidado revisar por ser implementacion de IA`.
