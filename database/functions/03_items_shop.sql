-- Atomic inventory consumption, granting, and shop purchase functions.

CREATE OR REPLACE FUNCTION fn_item_consumir(
    p_character_id UUID,
    p_item_id      TEXT,
    p_qty          INTEGER
) RETURNS BOOLEAN
LANGUAGE plpgsql
AS $$
DECLARE
    v_current INTEGER;
BEGIN
    IF p_qty <= 0 THEN
        RAISE EXCEPTION 'La cantidad a consumir debe ser positiva.' USING ERRCODE = 'P0001';
    END IF;

    SELECT quantity INTO v_current
    FROM character_items
    WHERE character_id = p_character_id AND item_id = p_item_id
    FOR UPDATE;

    IF NOT FOUND OR v_current < p_qty THEN
        RETURN FALSE;
    END IF;

    IF v_current = p_qty THEN
        DELETE FROM character_items
        WHERE character_id = p_character_id AND item_id = p_item_id;
    ELSE
        UPDATE character_items
        SET quantity = quantity - p_qty
        WHERE character_id = p_character_id AND item_id = p_item_id;
    END IF;

    RETURN TRUE;
END;
$$;

CREATE OR REPLACE FUNCTION fn_item_otorgar(
    p_character_id UUID,
    p_item_id      TEXT,
    p_qty          INTEGER
) RETURNS INTEGER
LANGUAGE plpgsql
AS $$
DECLARE
    v_new_qty INTEGER;
BEGIN
    IF p_qty <= 0 THEN
        RAISE EXCEPTION 'La cantidad a otorgar debe ser positiva.' USING ERRCODE = 'P0001';
    END IF;

    INSERT INTO character_items (character_id, item_id, quantity)
    VALUES (p_character_id, p_item_id, p_qty)
    ON CONFLICT (character_id, item_id)
    DO UPDATE SET quantity = character_items.quantity + EXCLUDED.quantity
    RETURNING quantity INTO v_new_qty;

    RETURN v_new_qty;
END;
$$;

CREATE OR REPLACE FUNCTION fn_shop_comprar(
    p_character_id UUID,
    p_item_id      TEXT,
    p_qty          INTEGER,
    p_unit_price   INTEGER
) RETURNS TABLE(ok BOOLEAN, new_money INTEGER)
LANGUAGE plpgsql
AS $$
DECLARE
    v_total BIGINT;
    v_money INTEGER;
BEGIN
    IF p_qty <= 0 OR p_unit_price <= 0 THEN
        RAISE EXCEPTION 'Cantidad o precio inválido.' USING ERRCODE = 'P0001';
    END IF;

    v_total := p_qty::BIGINT * p_unit_price::BIGINT;

    SELECT money INTO v_money
    FROM characters
    WHERE id = p_character_id
    FOR UPDATE;

    IF NOT FOUND THEN
        RAISE EXCEPTION 'Personaje no encontrado.' USING ERRCODE = 'P0002';
    END IF;

    IF v_money < v_total THEN
        RETURN QUERY SELECT FALSE, v_money;
        RETURN;
    END IF;

    UPDATE characters
    SET money = money - v_total, updated_at = NOW()
    WHERE id = p_character_id
    RETURNING money INTO v_money;

    PERFORM fn_item_otorgar(p_character_id, p_item_id, p_qty);

    RETURN QUERY SELECT TRUE, v_money;
END;
$$;
