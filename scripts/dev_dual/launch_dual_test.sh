#!/usr/bin/env bash
# ==============================================================================
# launch_dual_test.sh — Clean 2-window Linux dev launcher with Endgame accounts
#
# Does NOT modify any project code or database/PokeData.sql.
# Usage:
#   ./scripts/dev_dual/launch_dual_test.sh [options]
#
# Options:
#   --no-build           Skip Gradle :lwjgl3:installDist if already built
#   --no-seed            Skip re-seeding PostgreSQL (keep current progress)
#   --reset-db           Recreate DB via PokeData.sh --apply (or Docker reset) first
#   --map=MAP_ID         Spawn map (default: MAP_LILYCOVE_CITY)
#   --room=NAME          Room name (default: "Dev Endgame Hoenn")
#   --server=URL         Backend URL (default: http://127.0.0.1:8080)
#   --unmute-all         Keep audio enabled on both windows (default: P2 muted)
#   -h, --help           Show this help
# ==============================================================================
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "${SCRIPT_DIR}/../.." && pwd)"
SEED_SQL="${SCRIPT_DIR}/seed_endgame.sql"
CLIENT_BIN="${ROOT_DIR}/client/lwjgl3/build/install/lwjgl3/bin/lwjgl3"

SERVER_URL="http://127.0.0.1:8080"
ROOM_NAME="Dev Endgame Hoenn"
ROOM_SEED="DEVENDGAME"
SPAWN_MAP="MAP_LILYCOVE_CITY"
P1_USER="bruno_dev"
P2_USER="aura_dev"
DEV_PASS="pokemno123"
JAVA21_HOME="${JAVA21_HOME:-/usr/lib/jvm/java-21-openjdk}"

NO_BUILD=0
NO_SEED=0
RESET_DB=0
UNMUTE_ALL=0

for arg in "$@"; do
    case "${arg}" in
        --no-build)    NO_BUILD=1 ;;
        --no-seed)     NO_SEED=1 ;;
        --reset-db)    RESET_DB=1 ;;
        --unmute-all)  UNMUTE_ALL=1 ;;
        --map=*)       SPAWN_MAP="${arg#--map=}" ;;
        --room=*)      ROOM_NAME="${arg#--room=}" ;;
        --server=*)    SERVER_URL="${arg#--server=}" ;;
        -h|--help)
            sed -n '2,18p' "$0"
            exit 0
            ;;
        *)
            echo "Unknown option: ${arg}" >&2
            exit 1
            ;;
    esac
done

# Load backend/.env if available for DB_* variables
if [[ -f "${ROOT_DIR}/backend/.env" ]]; then
    set -a
    # shellcheck disable=SC1091
    source "${ROOT_DIR}/backend/.env"
    set +a
fi

DB_HOST="${DB_HOST:-127.0.0.1}"
DB_PORT="${DB_PORT:-5432}"
DB_USER="${DB_USER:-postgres}"
DB_PASSWORD="${DB_PASSWORD:-pokemno_dev_pass}"
DB_NAME="${DB_NAME:-pokemno}"

STARTED_BACKEND_PID=""
P1_PID=""
P2_PID=""

cleanup() {
    echo ""
    echo "[dev-dual] Shutting down launched processes..."
    for pid in "${P1_PID}" "${P2_PID}" "${STARTED_BACKEND_PID}"; do
        if [[ -n "${pid}" ]] && kill -0 "${pid}" 2>/dev/null; then
            kill "${pid}" 2>/dev/null || true
        fi
    done
    wait 2>/dev/null || true
}
trap cleanup INT TERM EXIT

# Helper to execute psql either directly or via Docker postgres container
run_psql() {
    if command -v psql >/dev/null 2>&1 && PGPASSWORD="${DB_PASSWORD}" psql -h "${DB_HOST}" -p "${DB_PORT}" -U "${DB_USER}" -d "${DB_NAME}" -c "SELECT 1;" >/dev/null 2>&1; then
        PGPASSWORD="${DB_PASSWORD}" psql -h "${DB_HOST}" -p "${DB_PORT}" -U "${DB_USER}" -d "${DB_NAME}" "$@"
    elif command -v docker >/dev/null 2>&1 && docker ps --format '{{.Names}}' | grep -qx 'pokemno_postgres'; then
        docker exec -i pokemno_postgres psql -U "${DB_USER}" -d "${DB_NAME}" "$@"
    else
        echo "[dev-dual] ERROR: Cannot reach PostgreSQL (${DB_HOST}:${DB_PORT} or docker container 'pokemno_postgres')." >&2
        echo "           Start it with 'make docker-up' or local PostgreSQL first." >&2
        exit 1
    fi
}

# 1. Optional DB reset (also rebuilds Docker backend container so Fases 1-3 are live)
if [[ "${RESET_DB}" -eq 1 ]]; then
    echo "[dev-dual] Resetting database & rebuilding stack..."
    if command -v docker >/dev/null 2>&1 && docker ps -a --format '{{.Names}}' | grep -qx 'pokemno_postgres'; then
        (cd "${ROOT_DIR}" && make docker-reset)
        for _ in $(seq 1 30); do
            if curl -sf "${SERVER_URL}/health" >/dev/null 2>&1; then break; fi
            sleep 1
        done
    else
        (cd "${ROOT_DIR}" && make db-setup)
    fi
fi

# 2. Ensure backend is reachable (reuse running backend, or start local Go backend automatically)
if ! curl -sf "${SERVER_URL}/health" >/dev/null 2>&1; then
    echo "[dev-dual] Backend not detected at ${SERVER_URL}. Checking PostgreSQL..."
    if ! run_psql -c "SELECT 1;" >/dev/null 2>&1; then
        if command -v docker >/dev/null 2>&1; then
            echo "[dev-dual] Starting postgres via docker compose..."
            (cd "${ROOT_DIR}" && ./database/PokeData.sh >/dev/null && docker compose up -d postgres)
            for _ in $(seq 1 25); do
                if run_psql -c "SELECT 1;" >/dev/null 2>&1; then break; fi
                sleep 1
            done
        fi
    fi

    echo "[dev-dual] Starting local Go backend (logs: /tmp/pokemno-dual-backend.log)..."
    (
        cd "${ROOT_DIR}/backend"
        if [[ -x "./bin/pokemno-api" ]]; then
            exec ./bin/pokemno-api
        else
            exec go run ./cmd/server
        fi
    ) > /tmp/pokemno-dual-backend.log 2>&1 &
    STARTED_BACKEND_PID=$!

    for i in $(seq 1 30); do
        if curl -sf "${SERVER_URL}/health" >/dev/null 2>&1; then
            echo "[dev-dual] Backend ready at ${SERVER_URL}."
            break
        fi
        if ! kill -0 "${STARTED_BACKEND_PID}" 2>/dev/null; then
            echo "[dev-dual] ERROR: Backend failed to start. Last log lines:" >&2
            tail -n 30 /tmp/pokemno-dual-backend.log >&2
            exit 1
        fi
        sleep 1
        if [[ "${i}" -eq 30 ]]; then
            echo "[dev-dual] ERROR: Timed out waiting for backend at ${SERVER_URL}/health" >&2
            exit 1
        fi
    done
else
    echo "[dev-dual] Reusing running backend at ${SERVER_URL}."
fi

# Verify PostgreSQL schema matches the current PokeData.sql (Fase 1+)
if ! run_psql -tAc "SELECT 1 FROM information_schema.columns WHERE table_name='characters' AND column_name='play_time_seconds';" | grep -qx '1'; then
    echo "[dev-dual] ERROR: La base de datos actual tiene el esquema antiguo (anterior a la Fase 1)." >&2
    echo "           Ejecuta con --reset-db para aplicar el nuevo PokeData.sql y reconstruir el backend:" >&2
    echo "             ./scripts/dev_dual/launch_dual_test.sh --reset-db" >&2
    exit 1
fi

# 3. Bootstrap users + room + character rows through the real REST API (no fake hashes)
echo "[dev-dual] Bootstrapping '${P1_USER}' and '${P2_USER}' in room '${ROOM_NAME}'..."
ROOM_ID="$(
python3 - "${SERVER_URL}" "${ROOM_NAME}" "${ROOM_SEED}" "${P1_USER}" "${P2_USER}" "${DEV_PASS}" << 'PYEOF'
import json, sys, urllib.error, urllib.request

base, room_name, seed, p1, p2, pw = sys.argv[1:7]
base = base.rstrip("/")

def req(method, path, body=None, token=None):
    data = json.dumps(body).encode() if body is not None else None
    headers = {"Content-Type": "application/json"}
    if token:
        headers["Authorization"] = f"Bearer {token}"
    r = urllib.request.Request(base + path, data=data, headers=headers, method=method)
    try:
        with urllib.request.urlopen(r, timeout=10) as resp:
            raw = resp.read().decode()
            return json.loads(raw) if raw else {}
    except urllib.error.HTTPError as e:
        raw = e.read().decode()
        raise RuntimeError(f"HTTP {e.code} {path}: {raw}")

def ensure_login(user):
    try:
        res = req("POST", "/api/v1/login", {"username": user, "password": pw})
    except RuntimeError:
        res = req("POST", "/api/v1/register", {"username": user, "password": pw})
    return res["token"]["access_token"]

tok1 = ensure_login(p1)
tok2 = ensure_login(p2)

rooms = req("GET", "/api/v1/rooms", token=tok1).get("rooms") or []
target = next((r for r in rooms if r.get("name", "").lower() == room_name.lower()), None)
if not target:
    target = req("POST", "/api/v1/rooms", {
        "name": room_name,
        "seed": seed,
        "maxPlayers": 10,
        "rules": {
            "maxGeneration": 9,
            "megaEnabled": True,
            "permadeath": False,
            "levelCapByBadge": False,
            "firstEncounterOnly": False,
            "dupesClause": False,
            "shinyClause": True,
            "uniqueStarters": False,
            "randomizeStarters": False,
            "randomizeWild": False,
            "randomizeTrainers": False,
            "randomizeItems": False,
            "scaleByZoneBst": False,
        },
    }, token=tok1)

room_id = target["id"]
req("POST", f"/api/v1/rooms/{room_id}/join", {}, token=tok1)
req("POST", f"/api/v1/rooms/{room_id}/join", {}, token=tok2)
print(room_id)
PYEOF
)"

# 4. Resolve safe walkable side-by-side coordinates for SPAWN_MAP
read -r SPAWN_X1 SPAWN_Y1 SPAWN_X2 SPAWN_Y2 <<< "$(
python3 - "${ROOT_DIR}/backend/data/maps_collision.json" "${SPAWN_MAP}" << 'PYEOF'
import json, sys
maps = json.load(open(sys.argv[1]))
mid = sys.argv[2]
if mid not in maps:
    print(f"Map '{mid}' not found in maps_collision.json", file=sys.stderr)
    sys.exit(1)
m = maps[mid]
w, h = m["width"], m["height"]
walk = m["walkable"]
spot = m.get("flySpot") or {"x": w // 2, "y": h // 2}
x1, y1 = int(spot["x"]), int(spot["y"])
# Find an adjacent walkable tile for P2
for dx, dy in ((1, 0), (-1, 0), (0, 1), (0, -1), (0, 0)):
    nx, ny = x1 + dx, y1 + dy
    if 0 <= nx < w and 0 <= ny < h and walk[ny * w + nx] == 1:
        print(x1, y1, nx, ny)
        sys.exit(0)
print(x1, y1, x1, y1)
PYEOF
)"

# 5. Apply idempotent endgame seed SQL for ONLY the two dev characters
if [[ "${NO_SEED}" -eq 0 ]]; then
    echo "[dev-dual] Seeding endgame accounts in ${SPAWN_MAP} ((${SPAWN_X1},${SPAWN_Y1}) & (${SPAWN_X2},${SPAWN_Y2}))..."
    run_psql \
        -v room_id="${ROOM_ID}" \
        -v p1_user="${P1_USER}" \
        -v p2_user="${P2_USER}" \
        -v spawn_map="${SPAWN_MAP}" \
        -v spawn_x1="${SPAWN_X1}" \
        -v spawn_y1="${SPAWN_Y1}" \
        -v spawn_x2="${SPAWN_X2}" \
        -v spawn_y2="${SPAWN_Y2}" \
        < "${SEED_SQL}" >/dev/null
    echo "[dev-dual] Endgame seed applied cleanly (8 badges, 16 Fly cities, Lv.70 teams + PC, full bag)."
fi

# 6. Build desktop distribution ONCE (unless --no-build and binary already exists)
if [[ "${NO_BUILD}" -eq 0 ]] || [[ ! -x "${CLIENT_BIN}" ]]; then
    echo "[dev-dual] Building desktop client (:lwjgl3:installDist)..."
    JAVA_HOME="${JAVA21_HOME}" "${ROOT_DIR}/client/gradlew" -p "${ROOT_DIR}/client" :lwjgl3:installDist --no-daemon
fi

# 7. Detect Linux monitor geometry (2 monitors -> 1 window per monitor; 1 monitor -> side-by-side)
read -r W1 H1 X1 Y1 W2 H2 X2 Y2 <<< "$(
python3 - << 'PYEOF'
import re, subprocess

monitors = []
try:
    out = subprocess.check_output(["xrandr", "--listmonitors"], text=True, stderr=subprocess.DEVNULL)
    for line in out.splitlines():
        m = re.search(r"(\d+)/\d+x(\d+)/\d+\+(-?\d+)\+(-?\d+)", line)
        if m:
            monitors.append(tuple(int(g) for g in m.groups()))
except Exception:
    pass

if len(monitors) >= 2:
    # Sort left-to-right by X offset
    monitors.sort(key=lambda t: t[2])
    (mw1, mh1, mx1, my1), (mw2, mh2, mx2, my2) = monitors[0], monitors[1]
    w1 = min(1280, max(800, mw1 - 60))
    h1 = min(720, max(540, mh1 - 100))
    w2 = min(1280, max(800, mw2 - 60))
    h2 = min(720, max(540, mh2 - 100))
    x1 = mx1 + max(0, (mw1 - w1) // 2)
    y1 = my1 + max(30, (mh1 - h1) // 2)
    x2 = mx2 + max(0, (mw2 - w2) // 2)
    y2 = my2 + max(30, (mh2 - h2) // 2)
    print(w1, h1, x1, y1, w2, h2, x2, y2)
elif len(monitors) == 1:
    mw, mh, mx, my = monitors[0]
    half = max(640, (mw - 24) // 2)
    h = min(720, max(500, mh - 100))
    y = my + max(30, (mh - h) // 2)
    print(half, h, mx + 6, y, half, h, mx + half + 14, y)
else:
    print(940, 680, 10, 40, 940, 680, 960, 40)
PYEOF
)"

# 8. Launch both desktop clients with isolated LibGDX prefs under /tmp
mkdir -p /tmp/pokemno-dual-p1 /tmp/pokemno-dual-p2

P2_MUTE_FLAG="--mute"
if [[ "${UNMUTE_ALL}" -eq 1 ]]; then
    P2_MUTE_FLAG=""
fi

echo "[dev-dual] Launching Window 1 (${P1_USER}) at ${W1}x${H1}+${X1}+${Y1}..."
JAVA_HOME="${JAVA21_HOME}" JAVA_OPTS="-Duser.home=/tmp/pokemno-dual-p1" \
    "${CLIENT_BIN}" \
    --server="${SERVER_URL}" \
    --title="PokeMNO [P1: ${P1_USER}]" \
    --width="${W1}" --height="${H1}" --x="${X1}" --y="${Y1}" \
    --user="${P1_USER}" --pass="${DEV_PASS}" --room="${ROOM_NAME}" --seed="${ROOM_SEED}" \
    > /tmp/pokemno-dual-p1.log 2>&1 &
P1_PID=$!

# Slight stagger so P1 connects first cleanly before P2 joins
sleep 1

echo "[dev-dual] Launching Window 2 (${P2_USER}) at ${W2}x${H2}+${X2}+${Y2}..."
# shellcheck disable=SC2086
JAVA_HOME="${JAVA21_HOME}" JAVA_OPTS="-Duser.home=/tmp/pokemno-dual-p2" \
    "${CLIENT_BIN}" \
    --server="${SERVER_URL}" \
    --title="PokeMNO [P2: ${P2_USER}]" \
    --width="${W2}" --height="${H2}" --x="${X2}" --y="${Y2}" \
    --user="${P2_USER}" --pass="${DEV_PASS}" --room="${ROOM_NAME}" --seed="${ROOM_SEED}" \
    ${P2_MUTE_FLAG} \
    > /tmp/pokemno-dual-p2.log 2>&1 &
P2_PID=$!

echo "[dev-dual] Both windows running! Close both windows or press Ctrl+C to stop."
echo "           Logs: /tmp/pokemno-dual-p1.log | /tmp/pokemno-dual-p2.log"

wait "${P1_PID}" || true
wait "${P2_PID}" || true
