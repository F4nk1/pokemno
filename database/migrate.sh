#!/usr/bin/env bash
# ==============================================================================
# migrate.sh — Applies idempotent SQL migrations in database/migrations/*.sql
# without wiping existing PostgreSQL data.
# ==============================================================================
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ENV_FILE="${SCRIPT_DIR}/../backend/.env"
if [[ -f "${ENV_FILE}" ]]; then
    set -a
    # shellcheck disable=SC1090
    source "${ENV_FILE}"
    set +a
fi

DB_HOST="${DB_HOST:-localhost}"
DB_PORT="${DB_PORT:-5432}"
DB_USER="${DB_USER:-postgres}"
DB_NAME="${DB_NAME:-pokemno}"

for mig in $(ls -1 "${SCRIPT_DIR}/migrations/"*.sql 2>/dev/null | sort); do
    echo "Applying migration: $(basename "${mig}")"
    PGPASSWORD="${DB_PASSWORD:-pokemno_dev_pass}" psql -v ON_ERROR_STOP=1 \
        -h "${DB_HOST}" -p "${DB_PORT}" -U "${DB_USER}" -d "${DB_NAME}" \
        -f "${mig}"
done
echo "All migrations applied cleanly."
