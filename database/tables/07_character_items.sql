CREATE TABLE IF NOT EXISTS character_items (
    character_id UUID    NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
    item_id      TEXT    NOT NULL,
    quantity     INTEGER NOT NULL,

    PRIMARY KEY (character_id, item_id),
    CONSTRAINT chk_character_items_qty CHECK (quantity > 0)
);
