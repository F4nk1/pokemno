package service

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"

	"github.com/F4nk1/pokemno/backend/internal/model"
)

func scanRoom(rows *sql.Rows) (model.Room, error) {
	var r model.Room
	var rawRules []byte
	err := rows.Scan(
		&r.ID, &r.Code, &r.Name, &r.Seed, &rawRules,
		&r.MaxPlayers, &r.Status, &r.CreatedBy, &r.CreatedAt, &r.UpdatedAt,
	)
	if err != nil {
		return r, err
	}
	if err := json.Unmarshal(rawRules, &r.Rules); err != nil {
		return r, err
	}
	return r, nil
}

func (s *service) ListOpenRooms(ctx context.Context) ([]model.Room, error) {
	return queryRows(ctx, s.conn.Db, `
		SELECT id, code, name, seed, rules_jsonb, max_players, status, created_by, created_at, updated_at
		FROM rooms
		WHERE status IN ('open', 'active')
		ORDER BY created_at DESC
		LIMIT 50
	`, scanRoom)
}

func (s *service) CreateRoom(ctx context.Context, room *model.Room) (*model.Room, error) {
	if room.Seed == "" {
		room.Seed = randomHex(6)
	}
	if room.Code == "" {
		room.Code = strings.ToUpper(randomHex(4))
	}
	rulesBytes, err := json.Marshal(room.Rules)
	if err != nil {
		return nil, err
	}
	created := &model.Room{}
	var rawRules []byte
	err = s.conn.Db.QueryRowContext(ctx, `
		INSERT INTO rooms (code, name, seed, rules_jsonb, max_players, created_by)
		VALUES ($1, $2, $3, $4::jsonb, $5, $6)
		RETURNING id, code, name, seed, rules_jsonb, max_players, status, created_by, created_at, updated_at
	`, room.Code, room.Name, room.Seed, string(rulesBytes), room.MaxPlayers, room.CreatedBy).Scan(
		&created.ID, &created.Code, &created.Name, &created.Seed, &rawRules,
		&created.MaxPlayers, &created.Status, &created.CreatedBy, &created.CreatedAt, &created.UpdatedAt,
	)
	if err != nil {
		return nil, classifyError(err, false)
	}
	if err := json.Unmarshal(rawRules, &created.Rules); err != nil {
		return nil, err
	}
	return created, nil
}

func (s *service) JoinRoom(ctx context.Context, userId, roomId string) (*model.Room, *model.Character, error) {
	room := &model.Room{}
	var rawRules []byte
	err := s.conn.Db.QueryRowContext(ctx, `
		SELECT id, code, name, seed, rules_jsonb, max_players, status, created_by, created_at, updated_at
		FROM rooms
		WHERE id = $1
	`, roomId).Scan(
		&room.ID, &room.Code, &room.Name, &room.Seed, &rawRules,
		&room.MaxPlayers, &room.Status, &room.CreatedBy, &room.CreatedAt, &room.UpdatedAt,
	)
	if err != nil {
		return nil, nil, classifyError(err, false)
	}
	if err := json.Unmarshal(rawRules, &room.Rules); err != nil {
		return nil, nil, err
	}
	if room.Status != "open" && room.Status != "active" {
		return nil, nil, &BusinessError{Message: "La sala no acepta nuevos jugadores"}
	}

	var exists bool
	if err := s.conn.Db.QueryRowContext(ctx, `
		SELECT EXISTS(SELECT 1 FROM characters WHERE user_id = $1 AND room_id = $2)
	`, userId, roomId).Scan(&exists); err != nil {
		return nil, nil, classifyError(err, false)
	}
	if !exists {
		var count int
		if err := s.conn.Db.QueryRowContext(ctx, `SELECT COUNT(*) FROM characters WHERE room_id = $1`, roomId).Scan(&count); err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, nil, classifyError(err, false)
		}
		if count >= room.MaxPlayers {
			return nil, nil, &BusinessError{Message: "La sala está llena"}
		}
	}

	ch := &model.Character{}
	var rawAvatar []byte
	err = s.conn.Db.QueryRowContext(ctx, `
		INSERT INTO characters (user_id, room_id)
		VALUES ($1, $2)
		ON CONFLICT (user_id, room_id) DO UPDATE SET updated_at = NOW()
		RETURNING id, user_id, room_id, avatar_style, map_id, x, y, facing,
		          surfing, biking, repel_steps, repel_item_id,
		          escape_map_id, escape_x, escape_y, registered_item_id, play_time_seconds,
		          money, has_starter, respawn_map_id, respawn_x, respawn_y, updated_at
	`, userId, roomId).Scan(
		&ch.ID, &ch.UserID, &ch.RoomID, &rawAvatar, &ch.MapID, &ch.X, &ch.Y, &ch.Facing,
		&ch.Surfing, &ch.Biking, &ch.RepelSteps, &ch.RepelItemID,
		&ch.EscapeMapID, &ch.EscapeX, &ch.EscapeY, &ch.RegisteredItemID, &ch.PlayTimeSeconds,
		&ch.Money, &ch.HasStarter, &ch.RespawnMapID, &ch.RespawnX, &ch.RespawnY, &ch.UpdatedAt,
	)
	if err != nil {
		return nil, nil, classifyDBError(err)
	}
	ch.AvatarStyle = model.DefaultAvatarStyle()
	if len(rawAvatar) > 0 {
		_ = json.Unmarshal(rawAvatar, &ch.AvatarStyle)
	}
	if ch.AvatarStyle.Base != "brendan" && ch.AvatarStyle.Base != "may" {
		ch.AvatarStyle.Base = "brendan"
	}
	// Seed starter supplies once for new characters via fn_item_otorgar.
	if !exists {
		if _, err := s.conn.Db.ExecContext(ctx, `SELECT fn_item_otorgar($1, 'ITEM_POKE_BALL', 10)`, ch.ID); err != nil {
			return nil, nil, classifyDBError(err)
		}
		if _, err := s.conn.Db.ExecContext(ctx, `SELECT fn_item_otorgar($1, 'ITEM_POTION', 5)`, ch.ID); err != nil {
			return nil, nil, classifyDBError(err)
		}
	}
	return room, ch, nil
}

func (s *service) JoinRoomByCode(ctx context.Context, userId, code string) (*model.Room, *model.Character, error) {
	var roomID string
	err := s.conn.Db.QueryRowContext(ctx, `
		SELECT id FROM rooms WHERE UPPER(code) = UPPER($1)
	`, strings.TrimSpace(code)).Scan(&roomID)
	if err != nil {
		return nil, nil, classifyError(err, false)
	}
	return s.JoinRoom(ctx, userId, roomID)
}

func randomHex(nBytes int) string {
	b := make([]byte, nBytes)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
