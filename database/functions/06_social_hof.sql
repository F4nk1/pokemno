-- Atomic PvP match result logging and Champion Hall of Fame induction functions.

CREATE OR REPLACE FUNCTION fn_pvp_registrar_resultado(
    p_room_id          UUID,
    p_player_a_char_id UUID,
    p_player_b_char_id UUID,
    p_winner_char_id   UUID,
    p_turns            INTEGER,
    p_ended_reason     TEXT DEFAULT 'knockout'
) RETURNS UUID
LANGUAGE plpgsql
AS $$
DECLARE
    v_id UUID;
BEGIN
    IF p_player_a_char_id = p_player_b_char_id THEN
        RAISE EXCEPTION 'Los jugadores de un duelo PvP deben ser distintos.' USING ERRCODE = 'P0001';
    END IF;

    INSERT INTO pvp_matches (room_id, player_a_char_id, player_b_char_id, winner_char_id, turns, ended_reason)
    VALUES (p_room_id, p_player_a_char_id, p_player_b_char_id, p_winner_char_id, GREATEST(0, p_turns), p_ended_reason)
    RETURNING id INTO v_id;

    RETURN v_id;
END;
$$;

CREATE OR REPLACE FUNCTION fn_hall_of_fame_registrar(
    p_room_id        UUID,
    p_character_id   UUID,
    p_party_snapshot JSONB
) RETURNS UUID
LANGUAGE plpgsql
AS $$
DECLARE
    v_play_time INTEGER;
    v_deaths    INTEGER;
    v_id        UUID;
BEGIN
    SELECT play_time_seconds INTO v_play_time
    FROM characters
    WHERE id = p_character_id
    FOR UPDATE;

    IF NOT FOUND THEN
        RAISE EXCEPTION 'Personaje no encontrado.' USING ERRCODE = 'P0002';
    END IF;

    SELECT COUNT(*) INTO v_deaths
    FROM pokemon_instances
    WHERE character_id = p_character_id AND location = 'graveyard';

    INSERT INTO hall_of_fame (room_id, character_id, party_snapshot, play_time_seconds, total_deaths)
    VALUES (p_room_id, p_character_id, COALESCE(p_party_snapshot, '[]'::jsonb), v_play_time, v_deaths)
    RETURNING id INTO v_id;

    RETURN v_id;
END;
$$;
