package service

import (
	"context"
	"database/sql"
	"errors"

	"github.com/F4nk1/pokemno/backend/internal/model"
)

func (s *service) ListItems(ctx context.Context, characterId string) ([]model.InventoryItem, error) {
	rows, err := s.conn.Db.QueryContext(ctx, `
		SELECT item_id, quantity FROM character_items
		WHERE character_id = $1 AND quantity > 0
		ORDER BY item_id ASC
	`, characterId)
	if err != nil {
		return nil, classifyDBError(err)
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
	var ok bool
	err := s.conn.Db.QueryRowContext(ctx, `SELECT fn_item_consumir($1, $2, $3)`, characterId, itemId, qty).Scan(&ok)
	if err != nil {
		return false, classifyDBError(err)
	}
	return ok, nil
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
		return false, classifyDBError(err)
	}
	return qty > 0, nil
}

func (s *service) GrantItem(ctx context.Context, characterId, itemId string, qty int) error {
	_, err := s.conn.Db.ExecContext(ctx, `SELECT fn_item_otorgar($1, $2, $3)`, characterId, itemId, qty)
	return classifyDBError(err)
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
		return classifyDBError(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// EquipHeldItem atomically moves an equippable item between character_items and pokemon_instances.held_item_id.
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
		return classifyDBError(err)
	}
	if prevHeld.Valid && prevHeld.String == itemId {
		return nil
	}
	if itemId != "" {
		var ok bool
		if err := tx.QueryRowContext(ctx, `SELECT fn_item_consumir($1, $2, 1)`, characterId, itemId).Scan(&ok); err != nil {
			return classifyDBError(err)
		}
		if !ok {
			return &BusinessError{Message: "No tienes ese objeto disponible en tu mochila."}
		}
	}
	if prevHeld.Valid && prevHeld.String != "" {
		if _, err := tx.ExecContext(ctx, `SELECT fn_item_otorgar($1, $2, 1)`, characterId, prevHeld.String); err != nil {
			return classifyDBError(err)
		}
	}
	var ptr *string
	if itemId != "" {
		ptr = &itemId
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE pokemon_instances SET held_item_id = $2, updated_at = NOW() WHERE id = $1
	`, pokemonId, ptr); err != nil {
		return classifyDBError(err)
	}
	return classifyDBError(tx.Commit())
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
		return classifyDBError(err)
	}
	ch.Money = newMoney
	return nil
}

func (s *service) BuyShopItem(ctx context.Context, ch *model.Character, itemId string, qty, unitPrice int) (bool, error) {
	var ok bool
	var newMoney int
	err := s.conn.Db.QueryRowContext(ctx, `
		SELECT ok, new_money FROM fn_shop_comprar($1, $2, $3, $4)
	`, ch.ID, itemId, qty, unitPrice).Scan(&ok, &newMoney)
	if err != nil {
		return false, classifyDBError(err)
	}
	if ok {
		ch.Money = newMoney
	}
	return ok, nil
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

	var ok bool
	if err := tx.QueryRowContext(ctx, `SELECT fn_item_consumir($1, $2, $3)`, ch.ID, itemId, qty).Scan(&ok); err != nil {
		return false, classifyDBError(err)
	}
	if !ok {
		return false, nil
	}
	total := qty * sellPrice
	var newMoney int
	if err := tx.QueryRowContext(ctx, `
		UPDATE characters SET money = money + $2, updated_at = NOW()
		WHERE id = $1
		RETURNING money
	`, ch.ID, total).Scan(&newMoney); err != nil {
		return false, classifyDBError(err)
	}
	if err := tx.Commit(); err != nil {
		return false, classifyDBError(err)
	}
	ch.Money = newMoney
	return true, nil
}
