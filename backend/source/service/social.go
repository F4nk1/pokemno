package service

import (
	"context"
	"database/sql"
	"errors"

	"github.com/F4nk1/pokemno/backend/source/model"
)

func (s *service) HasFlag(ctx context.Context, characterId, key string) (bool, error) {
	var val int
	err := s.conn.Db.QueryRowContext(ctx, `
		SELECT value FROM character_flags WHERE character_id = $1 AND flag_key = $2
	`, characterId, key).Scan(&val)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, classifyError(err, false)
	}
	return val > 0, nil
}

func (s *service) SetFlag(ctx context.Context, characterId, key string, value int) error {
	_, err := s.conn.Db.ExecContext(ctx, `
		INSERT INTO character_flags (character_id, flag_key, value, updated_at)
		VALUES ($1, $2, $3, NOW())
		ON CONFLICT (character_id, flag_key) DO UPDATE SET value = EXCLUDED.value, updated_at = NOW()
	`, characterId, key, value)
	return classifyError(err, false)
}

func (s *service) ListFlags(ctx context.Context, characterId string) (map[string]int, error) {
	rows, err := s.conn.Db.QueryContext(ctx, `
		SELECT flag_key, value FROM character_flags WHERE character_id = $1 AND value > 0
	`, characterId)
	if err != nil {
		return nil, classifyError(err, false)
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
	res, err := s.conn.Db.ExecContext(ctx, `
		INSERT INTO character_badges (character_id, badge_id)
		VALUES ($1, $2)
		ON CONFLICT (character_id, badge_id) DO NOTHING
	`, characterId, badgeId)
	if err != nil {
		return false, classifyError(err, false)
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func (s *service) ListBadges(ctx context.Context, characterId string) ([]string, error) {
	rows, err := s.conn.Db.QueryContext(ctx, `
		SELECT badge_id FROM character_badges WHERE character_id = $1 ORDER BY earned_at ASC
	`, characterId)
	if err != nil {
		return nil, classifyError(err, false)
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

func (s *service) AddMoney(ctx context.Context, ch *model.Character, delta int) error {
	var newMoney int
	err := s.conn.Db.QueryRowContext(ctx, `
		UPDATE characters
		SET money = GREATEST(0, money + $2), updated_at = NOW()
		WHERE id = $1
		RETURNING money
	`, ch.ID, delta).Scan(&newMoney)
	if err != nil {
		return classifyError(err, false)
	}
	ch.Money = newMoney
	return nil
}

func (s *service) BuyShopItem(ctx context.Context, ch *model.Character, itemId string, qty, unitPrice int) (bool, error) {
	if qty <= 0 || unitPrice <= 0 {
		return false, ErrInvalidInput
	}
	total := qty * unitPrice
	tx, err := s.conn.Db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()

	var newMoney int
	err = tx.QueryRowContext(ctx, `
		UPDATE characters SET money = money - $2, updated_at = NOW()
		WHERE id = $1 AND money >= $2
		RETURNING money
	`, ch.ID, total).Scan(&newMoney)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, classifyError(err, false)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO character_items (character_id, item_id, quantity)
		VALUES ($1, $2, $3)
		ON CONFLICT (character_id, item_id) DO UPDATE SET quantity = character_items.quantity + EXCLUDED.quantity
	`, ch.ID, itemId, qty); err != nil {
		return false, classifyError(err, false)
	}
	if err := tx.Commit(); err != nil {
		return false, classifyError(err, false)
	}
	ch.Money = newMoney
	return true, nil
}

func (s *service) SaveRespawnPoint(ctx context.Context, ch *model.Character, mapId string, x, y int) error {
	_, err := s.conn.Db.ExecContext(ctx, `
		UPDATE characters
		SET respawn_map_id = $2, respawn_x = $3, respawn_y = $4, updated_at = NOW()
		WHERE id = $1
	`, ch.ID, mapId, x, y)
	if err != nil {
		return classifyError(err, false)
	}
	ch.RespawnMapID, ch.RespawnX, ch.RespawnY = mapId, x, y
	return nil
}

func (s *service) ListPC(ctx context.Context, characterId string) ([]model.PokemonInstance, error) {
	rows, err := s.conn.Db.QueryContext(ctx, `
		SELECT `+pokemonSelectCols+`
		FROM pokemon_instances
		WHERE character_id = $1 AND location = 'pc'
		ORDER BY box_index ASC, slot_index ASC
	`, characterId)
	if err != nil {
		return nil, classifyError(err, false)
	}
	defer rows.Close()
	out := make([]model.PokemonInstance, 0)
	for rows.Next() {
		m, err := scanPokemon(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := s.attachMovesBatch(ctx, out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *service) DepositToPC(ctx context.Context, characterId, pokemonId string) error {
	tx, err := s.conn.Db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var partyCount int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM pokemon_instances WHERE character_id = $1 AND location = 'party'`, characterId).Scan(&partyCount); err != nil {
		return classifyError(err, false)
	}
	if partyCount <= 1 {
		return &BusinessError{Message: "Necesitas llevar al menos 1 Pokémon en tu equipo."}
	}
	boxIdx, slotIdx, err := findFreePCSlot(ctx, tx, characterId)
	if err != nil {
		return err
	}
	res, err := tx.ExecContext(ctx, `
		UPDATE pokemon_instances
		SET location = 'pc', box_index = $3, slot_index = $4, updated_at = NOW()
		WHERE id = $1 AND character_id = $2 AND location = 'party'
	`, pokemonId, characterId, boxIdx, slotIdx)
	if err != nil {
		return classifyError(err, false)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	if err := compactPartySlotsTx(ctx, tx, characterId); err != nil {
		return err
	}
	return classifyError(tx.Commit(), false)
}

func (s *service) WithdrawFromPC(ctx context.Context, characterId, pokemonId string) error {
	tx, err := s.conn.Db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	slotIdx, err := findFreePartySlot(ctx, tx, characterId)
	if err != nil {
		return err
	}
	if slotIdx < 0 {
		return &BusinessError{Message: "Tu equipo ya tiene 6 Pokémon."}
	}
	res, err := tx.ExecContext(ctx, `
		UPDATE pokemon_instances
		SET location = 'party', box_index = 0, slot_index = $3, updated_at = NOW()
		WHERE id = $1 AND character_id = $2 AND location = 'pc'
	`, pokemonId, characterId, slotIdx)
	if err != nil {
		return classifyError(err, false)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return classifyError(tx.Commit(), false)
}

func (s *service) SwapPartySlots(ctx context.Context, characterId string, fromSlot, toSlot int) error {
	if fromSlot < 0 || fromSlot > 5 || toSlot < 0 || toSlot > 5 || fromSlot == toSlot {
		return ErrInvalidInput
	}
	tx, err := s.conn.Db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var idA, idB string
	if err := tx.QueryRowContext(ctx, `
		SELECT id FROM pokemon_instances WHERE character_id = $1 AND location = 'party' AND slot_index = $2 FOR UPDATE
	`, characterId, fromSlot).Scan(&idA); err != nil {
		return classifyError(err, false)
	}
	if err := tx.QueryRowContext(ctx, `
		SELECT id FROM pokemon_instances WHERE character_id = $1 AND location = 'party' AND slot_index = $2 FOR UPDATE
	`, characterId, toSlot).Scan(&idB); err != nil {
		return classifyError(err, false)
	}

	if _, err := tx.ExecContext(ctx, `UPDATE pokemon_instances SET location = 'daycare' WHERE id = $1`, idA); err != nil {
		return classifyError(err, false)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE pokemon_instances SET slot_index = $2, updated_at = NOW() WHERE id = $1`, idB, fromSlot); err != nil {
		return classifyError(err, false)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE pokemon_instances SET location = 'party', slot_index = $2, updated_at = NOW() WHERE id = $1`, idA, toSlot); err != nil {
		return classifyError(err, false)
	}
	return classifyError(tx.Commit(), false)
}

func (s *service) GetPokedex(ctx context.Context, characterId string) ([]model.PokedexEntry, error) {
	rows, err := s.conn.Db.QueryContext(ctx, `
		SELECT species_id, seen, caught, shiny_caught
		FROM character_pokedex
		WHERE character_id = $1
		ORDER BY species_id ASC
	`, characterId)
	if err != nil {
		return nil, classifyError(err, false)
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
	return classifyError(err, false)
}

func (s *service) EvolvePokemon(
	ctx context.Context,
	characterId, pokemonId string,
	oldSpeciesName string,
	newSpeciesId int,
	newName, newAbility string,
	isShiny bool,
	newMaxHP, newHP int,
) error {
	tx, err := s.conn.Db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if newAbility == "" {
		newAbility = "ABILITY_NONE"
	}
	// Preserve custom nickname if the trainer renamed their Pokémon; update only if it matched the old species name.
	if _, err := tx.ExecContext(ctx, `
		UPDATE pokemon_instances
		SET species_id = $2,
		    nickname = CASE WHEN nickname = $3 THEN $4 ELSE nickname END,
		    ability_id = $5,
		    max_hp = $6,
		    hp = LEAST($6, GREATEST(1, $7)),
		    updated_at = NOW()
		WHERE id = $1 AND character_id = $8
	`, pokemonId, newSpeciesId, oldSpeciesName, newName, newAbility, newMaxHP, newHP, characterId); err != nil {
		return classifyError(err, false)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO character_pokedex (character_id, species_id, seen, caught, shiny_caught)
		VALUES ($1, $2, TRUE, TRUE, $3)
		ON CONFLICT (character_id, species_id)
		DO UPDATE SET seen = TRUE, caught = TRUE, shiny_caught = (character_pokedex.shiny_caught OR EXCLUDED.shiny_caught), updated_at = NOW()
	`, characterId, newSpeciesId, isShiny); err != nil {
		return classifyError(err, false)
	}
	return classifyError(tx.Commit(), false)
}

func (s *service) LearnMove(ctx context.Context, pokemonId, moveId string, pp int) (bool, error) {
	rows, err := s.conn.Db.QueryContext(ctx, `SELECT slot, move_id FROM pokemon_moves WHERE pokemon_id = $1 ORDER BY slot ASC`, pokemonId)
	if err != nil {
		return false, classifyError(err, false)
	}
	defer rows.Close()
	count := 0
	for rows.Next() {
		var slot int
		var existing string
		if err := rows.Scan(&slot, &existing); err != nil {
			return false, err
		}
		if existing == moveId {
			return false, nil
		}
		count++
	}
	if count >= 4 {
		return false, nil
	}
	_, err = s.conn.Db.ExecContext(ctx, `
		INSERT INTO pokemon_moves (pokemon_id, slot, move_id, pp, max_pp)
		VALUES ($1, $2, $3, $4, $4)
		ON CONFLICT (pokemon_id, slot) DO NOTHING
	`, pokemonId, count, moveId, pp)
	return err == nil, classifyError(err, false)
}

func (s *service) ReplaceMove(ctx context.Context, characterId, pokemonId string, slot int, moveId string, pp int) error {
	if slot < 0 || slot > 3 {
		return ErrInvalidInput
	}
	// Strictly verify ownership of pokemonId by characterId
	var ownerID string
	if err := s.conn.Db.QueryRowContext(ctx, `SELECT character_id FROM pokemon_instances WHERE id = $1`, pokemonId).Scan(&ownerID); err != nil {
		return classifyError(err, false)
	}
	if ownerID != characterId {
		return ErrInvalidInput
	}
	_, err := s.conn.Db.ExecContext(ctx, `
		INSERT INTO pokemon_moves (pokemon_id, slot, move_id, pp, max_pp)
		VALUES ($1, $2, $3, $4, $4)
		ON CONFLICT (pokemon_id, slot) DO UPDATE SET move_id = EXCLUDED.move_id, pp = EXCLUDED.pp, max_pp = EXCLUDED.max_pp
	`, pokemonId, slot, moveId, pp)
	return classifyError(err, false)
}

func (s *service) SetHeldItem(ctx context.Context, characterId, pokemonId, itemId string) error {
	var ptr *string
	if itemId != "" {
		ptr = &itemId
	}
	res, err := s.conn.Db.ExecContext(ctx, `
		UPDATE pokemon_instances
		SET held_item_id = $3, updated_at = NOW()
		WHERE id = $1 AND character_id = $2
	`, pokemonId, characterId, ptr)
	if err != nil {
		return classifyError(err, false)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// EquipHeldItem atomically moves an equippable item between character_items and pokemon_instances.held_item_id,
// preventing item duplication and returning any previously held item back to the bag.
func (s *service) EquipHeldItem(ctx context.Context, characterId, pokemonId, itemId string) error {
	tx, err := s.conn.Db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var prevHeld sql.NullString
	err = tx.QueryRowContext(ctx, `
		SELECT held_item_id FROM pokemon_instances
		WHERE id = $1 AND character_id = $2 AND location IN ('party', 'pc')
		FOR UPDATE
	`, pokemonId, characterId).Scan(&prevHeld)
	if err != nil {
		return classifyError(err, false)
	}
	if prevHeld.Valid && prevHeld.String == itemId {
		return nil // no-op
	}
	if itemId != "" {
		ok, err := consumeItemTx(ctx, tx, characterId, itemId, 1)
		if err != nil {
			return err
		}
		if !ok {
			return &BusinessError{Message: "No tienes ese objeto disponible en tu mochila."}
		}
	}
	if prevHeld.Valid && prevHeld.String != "" {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO character_items (character_id, item_id, quantity)
			VALUES ($1, $2, 1)
			ON CONFLICT (character_id, item_id) DO UPDATE SET quantity = character_items.quantity + 1
		`, characterId, prevHeld.String); err != nil {
			return classifyError(err, false)
		}
	}
	var ptr *string
	if itemId != "" {
		ptr = &itemId
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE pokemon_instances SET held_item_id = $2, updated_at = NOW() WHERE id = $1
	`, pokemonId, ptr); err != nil {
		return classifyError(err, false)
	}
	return classifyError(tx.Commit(), false)
}

func (s *service) GrantItem(ctx context.Context, characterId, itemId string, qty int) error {
	if qty <= 0 {
		return ErrInvalidInput
	}
	_, err := s.conn.Db.ExecContext(ctx, `
		INSERT INTO character_items (character_id, item_id, quantity)
		VALUES ($1, $2, $3)
		ON CONFLICT (character_id, item_id) DO UPDATE SET quantity = character_items.quantity + EXCLUDED.quantity
	`, characterId, itemId, qty)
	return classifyError(err, false)
}

func (s *service) SaveChatMessage(ctx context.Context, roomId, characterId, channel, mapId, body string) error {
	_, err := s.conn.Db.ExecContext(ctx, `
		INSERT INTO chat_messages (room_id, character_id, channel, map_id, body)
		VALUES ($1, $2, $3, $4, $5)
	`, roomId, characterId, channel, mapId, body)
	return classifyError(err, false)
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
		return nil, classifyError(err, false)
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
	return classifyError(err, false)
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
		return nil, classifyError(err, false)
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
