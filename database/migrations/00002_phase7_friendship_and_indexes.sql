-- +goose Up
-- ==============================================================================
-- Migration 00002: Pokemon friendship column and character_flags prefix index
-- ==============================================================================

ALTER TABLE pokemon_instances
    ADD COLUMN IF NOT EXISTS friendship SMALLINT NOT NULL DEFAULT 70;

-- +goose StatementBegin
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'chk_pokemon_friendship'
    ) THEN
        ALTER TABLE pokemon_instances
            ADD CONSTRAINT chk_pokemon_friendship CHECK (friendship BETWEEN 0 AND 255);
    END IF;
END $$;
-- +goose StatementEnd

CREATE INDEX IF NOT EXISTS idx_character_flags_prefix
    ON character_flags (character_id, flag_key);

-- +goose Down
DROP INDEX IF EXISTS idx_character_flags_prefix;
ALTER TABLE pokemon_instances DROP CONSTRAINT IF EXISTS chk_pokemon_friendship;
ALTER TABLE pokemon_instances DROP COLUMN IF EXISTS friendship;
