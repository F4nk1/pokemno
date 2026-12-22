#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SERVER_URL="${POKEMNO_SERVER_URL:-http://127.0.0.1:8080}"
BIN="$SCRIPT_DIR/lwjgl3/build/install/lwjgl3/bin/lwjgl3"
ROOM_NAME="Demo Hoenn"
ROOM_SEED="DEMO2026"

if [[ "${1:-}" == "--cleanup" ]]; then
  echo "Limpiando cuentas demo (demo1, demo2) y sala '$ROOM_NAME'..."
  docker exec pokemno_postgres psql -U postgres -d pokemno -c \
    "DELETE FROM rooms WHERE name = '$ROOM_NAME'; DELETE FROM users WHERE username IN ('demo1','demo2');"
  docker exec pokemno_postgres psql -U postgres -d pokemno -tAc \
    "SELECT 'users='||count(*) FROM users UNION ALL SELECT 'rooms='||count(*) FROM rooms;"
  exit 0
fi

if [[ ! -x "$BIN" ]]; then
  echo "Compilando distribución Desktop..."
  JAVA_HOME="${JAVA_HOME:-/usr/lib/jvm/java-21-openjdk}" "$SCRIPT_DIR/gradlew" -p "$SCRIPT_DIR" :lwjgl3:installDist --no-daemon
fi

echo "Abriendo demo interactiva de 2 jugadores contra $SERVER_URL ..."
"$BIN" \
  --server="$SERVER_URL" \
  --title="PokeMNO — Demo 1 (Bruno)" \
  --width=940 --height=529 --x=20 --y=40 \
  --user=demo1 --pass=demo12345 --room="$ROOM_NAME" --seed="$ROOM_SEED" --demo=1 &
PID1=$!

# Breve margen para que Demo 1 cree/encuentre la sala primero y ambos compartan exactamente la misma.
sleep 2.2

"$BIN" \
  --server="$SERVER_URL" \
  --title="PokeMNO — Demo 2 (Aura)" \
  --width=940 --height=529 --x=960 --y=40 --mute \
  --user=demo2 --pass=demo12345 --room="$ROOM_NAME" --seed="$ROOM_SEED" --demo=2 &
PID2=$!

cleanup() {
  kill "$PID1" "$PID2" 2>/dev/null || true
}
trap cleanup INT TERM

echo "PIDs: Demo 1=$PID1, Demo 2=$PID2 (Ctrl+C cierra ambas; usa --cleanup para borrar demo1/demo2 de PokeData)"
wait "$PID1" "$PID2" || true
