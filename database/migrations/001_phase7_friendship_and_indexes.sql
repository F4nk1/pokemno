-- ==============================================================================
-- Migration 001: Incremental schema updates (idempotent, preserves live data)
-- ==============================================================================
BEGIN;

CREATE TABLE IF NOT EXISTS schema_migrations (
    version    TEXT        PRIMARY KEY,
    applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

ALTER TABLE pokemon_instances
    ADD COLUMN IF NOT EXISTS friendship SMALLINT NOT NULL DEFAULT 70;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'chk_pokemon_friendship'
    ) THEN
        ALTER TABLE pokemon_instances
            ADD CONSTRAINT chk_pokemon_friendship CHECK (friendship BETWEEN 0 AND 255);
    END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_character_flags_prefix
    ON character_flags (character_id, flag_key);

INSERT INTO schema_migrations (version)
VALUES ('001_phase7_friendship_and_indexes')
ON CONFLICT (version) DO NOTHING;

COMMIT;
