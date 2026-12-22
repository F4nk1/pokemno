#!/usr/bin/env bash
# ==============================================================================
# migrate.sh — Versioned PostgreSQL migrations via goose (goose_db_version)
# Usage:
#   ./database/migrate.sh [up|down|status|version|redo|reset]
#   ./database/migrate.sh --recreate-db   (DEV ONLY: drop & recreate DB + up)
# ==============================================================================
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"
MIGRATIONS_DIR="${SCRIPT_DIR}/migrations"
ENV_FILE="${ROOT_DIR}/backend/.env"

if [[ -f "${ENV_FILE}" ]]; then
    set -a
    # shellcheck disable=SC1090
    source "${ENV_FILE}"
    set +a
fi

DB_HOST="${DB_HOST:-localhost}"
DB_PORT="${DB_PORT:-5432}"
DB_USER="${DB_USER:-postgres}"
DB_PASSWORD="${DB_PASSWORD:-pokemno_dev_pass}"
DB_NAME="${DB_NAME:-pokemno}"
DB_SSLMODE="${DB_SSLMODE:-disable}"
export DB_HOST DB_PORT DB_USER DB_PASSWORD DB_NAME DB_SSLMODE

run_goose() {
    local action="$1"
    if command -v goose >/dev/null 2>&1; then
        local dsn="postgres://${DB_USER}:${DB_PASSWORD}@${DB_HOST}:${DB_PORT}/${DB_NAME}?sslmode=${DB_SSLMODE}"
        goose -dir "${MIGRATIONS_DIR}" postgres "${dsn}" "${action}"
    else
        (cd "${ROOT_DIR}/backend" && go run ./cmd/migrate -dir "${MIGRATIONS_DIR}" "${action}")
    fi
}

CMD="${1:-up}"
if [[ "${CMD}" == "--recreate-db" ]]; then
    echo "WARNING: Recreating PostgreSQL database '${DB_NAME}' (dev only)..."
    PGPASSWORD="${DB_PASSWORD}" psql -v ON_ERROR_STOP=1 \
        -h "${DB_HOST}" -p "${DB_PORT}" -U "${DB_USER}" -d postgres \
        -c "DROP DATABASE IF EXISTS \"${DB_NAME}\" WITH (FORCE);"
    PGPASSWORD="${DB_PASSWORD}" psql -v ON_ERROR_STOP=1 \
        -h "${DB_HOST}" -p "${DB_PORT}" -U "${DB_USER}" -d postgres \
        -c "CREATE DATABASE \"${DB_NAME}\";"
    run_goose up
    exit 0
fi

run_goose "${CMD}"
