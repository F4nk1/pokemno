package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/F4nk1/pokemno/backend/internal/model"
)

func (s *service) SaveCharacterPosition(ctx context.Context, ch *model.Character) error {
	_, err := s.conn.Db.ExecContext(ctx, `
		SELECT fn_personaje_guardar_estado($1, $2, $3::smallint, $4::smallint, $5, $6, $7)
	`, ch.ID, ch.MapID, ch.X, ch.Y, ch.Facing, ch.Surfing, ch.Biking)
	return classifyDBError(err)
}

func (s *service) SaveCharacterRepel(ctx context.Context, ch *model.Character) error {
	steps := ch.RepelSteps
	if steps < 0 {
		steps = 0
	}
	var itemID any
	if steps > 0 && ch.RepelItemID != nil && *ch.RepelItemID != "" {
		itemID = *ch.RepelItemID
	}
	_, err := s.conn.Db.ExecContext(ctx, `
		SELECT fn_personaje_guardar_repelente($1, $2::smallint, $3)
	`, ch.ID, steps, itemID)
	return classifyDBError(err)
}

func (s *service) SaveRespawnPoint(ctx context.Context, ch *model.Character, mapId string, x, y int) error {
	_, err := s.conn.Db.ExecContext(ctx, `
		UPDATE characters
		SET respawn_map_id = $2, respawn_x = $3, respawn_y = $4, updated_at = NOW()
		WHERE id = $1
	`, ch.ID, mapId, x, y)
	if err != nil {
		return classifyDBError(err)
	}
	ch.RespawnMapID, ch.RespawnX, ch.RespawnY = mapId, x, y
	return nil
}

func (s *service) UpdateAvatarStyle(ctx context.Context, ch *model.Character, style model.AvatarStyle) error {
	if style.Base != "brendan" && style.Base != "may" {
		style.Base = "brendan"
	}
	clamp := func(v int) int {
		if v < 0 {
			return 0
		}
		if v > 7 {
			return 7
		}
		return v
	}
	style.Skin = clamp(style.Skin)
	style.Hair = clamp(style.Hair)
	style.Outfit = clamp(style.Outfit)
	style.Accent = clamp(style.Accent)
	style.Pants = clamp(style.Pants)

	raw, err := json.Marshal(style)
	if err != nil {
		return err
	}
	_, err = s.conn.Db.ExecContext(ctx, `
		UPDATE characters SET avatar_style = $2::jsonb, updated_at = NOW() WHERE id = $1
	`, ch.ID, string(raw))
	if err != nil {
		return classifyDBError(err)
	}
	ch.AvatarStyle = style
	return nil
}

func (s *service) IsRouteLocked(ctx context.Context, characterId, mapId string) (bool, error) {
	zone := s.cat.EncounterZone(mapId)
	var outcome string
	err := s.conn.Db.QueryRowContext(ctx, `
		SELECT outcome FROM character_route_encounters WHERE character_id = $1 AND encounter_zone = $2
	`, characterId, zone).Scan(&outcome)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, classifyDBError(err)
	}
	return true, nil
}

func (s *service) LockRouteEncounter(ctx context.Context, characterId, mapId string, speciesId int, outcome string) error {
	zone := s.cat.EncounterZone(mapId)
	_, err := s.conn.Db.ExecContext(ctx, `
		SELECT fn_ruta_bloquear($1, $2, $3, $4, $5)
	`, characterId, zone, mapId, speciesId, outcome)
	return classifyDBError(err)
}

func (s *service) HasFlag(ctx context.Context, characterId, key string) (bool, error) {
	var val int
	err := s.conn.Db.QueryRowContext(ctx, `
		SELECT value FROM character_flags WHERE character_id = $1 AND flag_key = $2
	`, characterId, key).Scan(&val)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, classifyDBError(err)
	}
	return val > 0, nil
}

func (s *service) SetFlag(ctx context.Context, characterId, key string, value int) error {
	_, err := s.conn.Db.ExecContext(ctx, `
		INSERT INTO character_flags (character_id, flag_key, value, updated_at)
		VALUES ($1, $2, $3, NOW())
		ON CONFLICT (character_id, flag_key) DO UPDATE SET value = EXCLUDED.value, updated_at = NOW()
	`, characterId, key, value)
	return classifyDBError(err)
}

func (s *service) ListFlags(ctx context.Context, characterId string) (map[string]int, error) {
	rows, err := s.conn.Db.QueryContext(ctx, `
		SELECT flag_key, value FROM character_flags WHERE character_id = $1 AND value > 0
	`, characterId)
	if err != nil {
		return nil, classifyDBError(err)
	}
	defer rows.Close()
	out := make(map[string]int)
	for rows.Next() {
		var k string
		var v int
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		out[k] = v
	}
	return out, rows.Err()
}

func (s *service) AwardBadge(ctx context.Context, characterId, badgeId string) (bool, error) {
	var newly bool
	err := s.conn.Db.QueryRowContext(ctx, `SELECT fn_medalla_otorgar($1, $2)`, characterId, badgeId).Scan(&newly)
	if err != nil {
		return false, classifyDBError(err)
	}
	return newly, nil
}

func (s *service) ListBadges(ctx context.Context, characterId string) ([]string, error) {
	rows, err := s.conn.Db.QueryContext(ctx, `
		SELECT badge_id FROM character_badges WHERE character_id = $1 ORDER BY earned_at ASC
	`, characterId)
	if err != nil {
		return nil, classifyDBError(err)
	}
	defer rows.Close()
	out := make([]string, 0)
	for rows.Next() {
		var b string
		if err := rows.Scan(&b); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

func (s *service) GetPokedex(ctx context.Context, characterId string) ([]model.PokedexEntry, error) {
	rows, err := s.conn.Db.QueryContext(ctx, `
		SELECT species_id, seen, caught, shiny_caught
		FROM character_pokedex
		WHERE character_id = $1
		ORDER BY species_id ASC
	`, characterId)
	if err != nil {
		return nil, classifyDBError(err)
	}
	defer rows.Close()
	out := make([]model.PokedexEntry, 0)
	for rows.Next() {
		var e model.PokedexEntry
		if err := rows.Scan(&e.SpeciesID, &e.Seen, &e.Caught, &e.ShinyCaught); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (s *service) MarkPokedexSeen(ctx context.Context, characterId string, speciesId int) error {
	_, err := s.conn.Db.ExecContext(ctx, `
		INSERT INTO character_pokedex (character_id, species_id, seen, caught, shiny_caught)
		VALUES ($1, $2, TRUE, FALSE, FALSE)
		ON CONFLICT (character_id, species_id) DO NOTHING
	`, characterId, speciesId)
	return classifyDBError(err)
}

func (s *service) SaveChatMessage(ctx context.Context, roomId, characterId, channel, mapId, body string) error {
	_, err := s.conn.Db.ExecContext(ctx, `
		INSERT INTO chat_messages (room_id, character_id, channel, map_id, body)
		VALUES ($1, $2, $3, $4, $5)
	`, roomId, characterId, channel, mapId, body)
	return classifyDBError(err)
}

func (s *service) ListRecentChat(ctx context.Context, roomId string, limit int) ([]model.ChatMessage, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	rows, err := s.conn.Db.QueryContext(ctx, `
		SELECT COALESCE(u.user_id::text, ''), COALESCE(usr.username, 'Sistema'), m.body, m.created_at
		FROM chat_messages m
		LEFT JOIN characters u ON u.id = m.character_id
		LEFT JOIN users usr ON usr.id = u.user_id
		WHERE m.room_id = $1
		ORDER BY m.created_at DESC
		LIMIT $2
	`, roomId, limit)
	if err != nil {
		return nil, classifyDBError(err)
	}
	defer rows.Close()
	out := make([]model.ChatMessage, 0, limit)
	for rows.Next() {
		var cm model.ChatMessage
		if err := rows.Scan(&cm.UserID, &cm.Username, &cm.Text, &cm.TS); err != nil {
			return nil, err
		}
		out = append(out, cm)
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out, rows.Err()
}

func (s *service) SaveFeedEvent(ctx context.Context, roomId, characterId, kind, message string) error {
	_, err := s.conn.Db.ExecContext(ctx, `
		INSERT INTO feed_events (room_id, character_id, kind, message)
		VALUES ($1, $2, $3, $4)
	`, roomId, characterId, kind, message)
	return classifyDBError(err)
}

func (s *service) ListRecentFeed(ctx context.Context, roomId string, limit int) ([]model.FeedEvent, error) {
	if limit <= 0 || limit > 30 {
		limit = 15
	}
	rows, err := s.conn.Db.QueryContext(ctx, `
		SELECT kind, message, created_at
		FROM feed_events
		WHERE room_id = $1
		ORDER BY created_at DESC
		LIMIT $2
	`, roomId, limit)
	if err != nil {
		return nil, classifyDBError(err)
	}
	defer rows.Close()
	out := make([]model.FeedEvent, 0, limit)
	for rows.Next() {
		var fe model.FeedEvent
		if err := rows.Scan(&fe.EventType, &fe.Message, &fe.TS); err != nil {
			return nil, err
		}
		out = append(out, fe)
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out, rows.Err()
}

func (s *service) RecordPvpResult(ctx context.Context, roomId, playerACharId, playerBCharId, winnerCharId string, turns int, reason string) (string, error) {
	var winner any
	if winnerCharId != "" {
		winner = winnerCharId
	}
	var id string
	err := s.conn.Db.QueryRowContext(ctx, `
		SELECT fn_pvp_registrar_resultado($1, $2, $3, $4, $5, $6)
	`, roomId, playerACharId, playerBCharId, winner, turns, reason).Scan(&id)
	return id, classifyDBError(err)
}

func (s *service) RecordHallOfFame(ctx context.Context, roomId, characterId string, partySnapshotJSON string) (string, error) {
	var id string
	err := s.conn.Db.QueryRowContext(ctx, `
		SELECT fn_hall_of_fame_registrar($1, $2, $3::jsonb)
	`, roomId, characterId, partySnapshotJSON).Scan(&id)
	return id, classifyDBError(err)
}
