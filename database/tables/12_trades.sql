CREATE TABLE IF NOT EXISTS trades (
    id                  UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    room_id             UUID        NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
    initiator_char_id   UUID        NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
    partner_char_id     UUID        NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
    initiator_mon_id    UUID        REFERENCES pokemon_instances(id) ON DELETE SET NULL,
    partner_mon_id      UUID        REFERENCES pokemon_instances(id) ON DELETE SET NULL,
    initiator_confirmed BOOLEAN     NOT NULL DEFAULT FALSE,
    partner_confirmed   BOOLEAN     NOT NULL DEFAULT FALSE,
    status              TEXT        NOT NULL DEFAULT 'pending',
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_trades_distinct_chars CHECK (initiator_char_id <> partner_char_id),
    CONSTRAINT chk_trades_distinct_mons CHECK (
        initiator_mon_id IS NULL OR partner_mon_id IS NULL OR initiator_mon_id <> partner_mon_id
    ),
    CONSTRAINT chk_trades_status CHECK (status IN ('pending', 'open', 'completed', 'cancelled'))
);

CREATE INDEX IF NOT EXISTS idx_trades_room_status
    ON trades (room_id, status, updated_at DESC);

-- Prevent the same Pokemon from being offered simultaneously in two active trades.
CREATE UNIQUE INDEX IF NOT EXISTS uq_trades_active_initiator_mon
    ON trades (initiator_mon_id)
    WHERE status IN ('pending', 'open') AND initiator_mon_id IS NOT NULL;

CREATE UNIQUE INDEX IF NOT EXISTS uq_trades_active_partner_mon
    ON trades (partner_mon_id)
    WHERE status IN ('pending', 'open') AND partner_mon_id IS NOT NULL;
