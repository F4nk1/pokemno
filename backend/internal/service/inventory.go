package service

import (
	"context"
	"database/sql"
	"errors"

	"github.com/F4nk1/pokemno/backend/internal/model"
)

// consumeItemTx atomically decrements or deletes a character_items row without violating CHECK (quantity > 0).
func consumeItemTx(ctx context.Context, tx *sql.Tx, characterId, itemId string, qty int) (bool, error) {
	if qty <= 0 {
		return false, ErrInvalidInput
	}
	var current int
	err := tx.QueryRowContext(ctx, `
		SELECT quantity FROM character_items
		WHERE character_id = $1 AND item_id = $2
		FOR UPDATE
	`, characterId, itemId).Scan(&current)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, classifyError(err, false)
	}
	if current < qty {
		return false, nil
	}
	if current == qty {
		if _, err := tx.ExecContext(ctx, `
			DELETE FROM character_items WHERE character_id = $1 AND item_id = $2
		`, characterId, itemId); err != nil {
			return false, classifyError(err, false)
		}
	} else {
		if _, err := tx.ExecContext(ctx, `
			UPDATE character_items SET quantity = quantity - $3
			WHERE character_id = $1 AND item_id = $2
		`, characterId, itemId, qty); err != nil {
			return false, classifyError(err, false)
		}
	}
	return true, nil
}

func (s *service) ListItems(ctx context.Context, characterId string) ([]model.InventoryItem, error) {
	rows, err := s.conn.Db.QueryContext(ctx, `
		SELECT item_id, quantity FROM character_items
		WHERE character_id = $1 AND quantity > 0
		ORDER BY item_id ASC
	`, characterId)
	if err != nil {
		return nil, classifyError(err, false)
	}
	defer rows.Close()
	out := make([]model.InventoryItem, 0)
	for rows.Next() {
		var it model.InventoryItem
		if err := rows.Scan(&it.ItemID, &it.Quantity); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

func (s *service) ConsumeItem(ctx context.Context, characterId, itemId string, qty int) (bool, error) {
	tx, err := s.conn.Db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	ok, err := consumeItemTx(ctx, tx, characterId, itemId, qty)
	if err != nil || !ok {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, classifyError(err, false)
	}
	return true, nil
}

func (s *service) HasItem(ctx context.Context, characterId, itemId string) (bool, error) {
	var qty int
	err := s.conn.Db.QueryRowContext(ctx, `
		SELECT quantity FROM character_items WHERE character_id = $1 AND item_id = $2
	`, characterId, itemId).Scan(&qty)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, classifyError(err, false)
	}
	return qty > 0, nil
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
		return nil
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

func (s *service) SellShopItem(ctx context.Context, ch *model.Character, itemId string, qty, sellPrice int) (bool, error) {
	if qty <= 0 || sellPrice <= 0 {
		return false, ErrInvalidInput
	}
	tx, err := s.conn.Db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	ok, err := consumeItemTx(ctx, tx, ch.ID, itemId, qty)
	if err != nil || !ok {
		return false, err
	}
	total := qty * sellPrice
	var newMoney int
	if err := tx.QueryRowContext(ctx, `
		UPDATE characters SET money = money + $2, updated_at = NOW()
		WHERE id = $1
		RETURNING money
	`, ch.ID, total).Scan(&newMoney); err != nil {
		return false, classifyError(err, false)
	}
	if err := tx.Commit(); err != nil {
		return false, classifyError(err, false)
	}
	ch.Money = newMoney
	return true, nil
}
