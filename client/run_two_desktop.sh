#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SERVER_URL="${1:-http://127.0.0.1:8080}"
BIN="$SCRIPT_DIR/lwjgl3/build/install/lwjgl3/bin/lwjgl3"

if [[ ! -x "$BIN" ]]; then
  echo "Compilando distribución Desktop..."
  JAVA_HOME="${JAVA_HOME:-/usr/lib/jvm/java-21-openjdk}" "$SCRIPT_DIR/gradlew" -p "$SCRIPT_DIR" :lwjgl3:installDist --no-daemon
fi

echo "Abriendo 2 instancias de PokeMNO contra $SERVER_URL ..."
"$BIN" --server="$SERVER_URL" --title="PokeMNO — Jugador 1" --width=940 --height=529 --x=20 --y=40 &
PID1=$!
"$BIN" --server="$SERVER_URL" --title="PokeMNO — Jugador 2" --width=940 --height=529 --x=960 --y=40 --mute &
PID2=$!

cleanup() {
  kill "$PID1" "$PID2" 2>/dev/null || true
}
trap cleanup INT TERM

echo "PIDs: Jugador 1=$PID1, Jugador 2=$PID2 (Ctrl+C cierra ambas)"
wait "$PID1" "$PID2" || true
