package service

import (
	"context"
	"fmt"

	"github.com/F4nk1/pokemno/backend/internal/battle"
	"github.com/F4nk1/pokemno/backend/internal/model"
)

func scanTradeRow(row interface{ Scan(...any) error }) (*model.Trade, error) {
	var t model.Trade
	err := row.Scan(
		&t.ID, &t.RoomID, &t.InitiatorCharID, &t.PartnerCharID,
		&t.InitiatorMonID, &t.PartnerMonID,
		&t.InitiatorConfirmed, &t.PartnerConfirmed,
		&t.Status, &t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (s *service) CreateTrade(ctx context.Context, roomId, initiatorCharId, partnerCharId string) (*model.Trade, error) {
	row := s.conn.Db.QueryRowContext(ctx, `
		SELECT id, room_id, initiator_char_id, partner_char_id,
		       initiator_mon_id, partner_mon_id,
		       initiator_confirmed, partner_confirmed,
		       status, created_at, updated_at
		FROM fn_trade_abrir($1, $2, $3)
	`, roomId, initiatorCharId, partnerCharId)
	tr, err := scanTradeRow(row)
	if err != nil {
		return nil, classifyDBError(err)
	}
	return tr, nil
}

func (s *service) GetTrade(ctx context.Context, tradeId string) (*model.Trade, error) {
	row := s.conn.Db.QueryRowContext(ctx, `
		SELECT id, room_id, initiator_char_id, partner_char_id,
		       initiator_mon_id, partner_mon_id,
		       initiator_confirmed, partner_confirmed,
		       status, created_at, updated_at
		FROM trades WHERE id = $1
	`, tradeId)
	tr, err := scanTradeRow(row)
	if err != nil {
		return nil, classifyDBError(err)
	}
	return tr, nil
}

func (s *service) UpdateTradeStatus(ctx context.Context, tradeId, status string) error {
	_, err := s.conn.Db.ExecContext(ctx, `
		UPDATE trades SET status = $2, updated_at = NOW() WHERE id = $1
	`, tradeId, status)
	return classifyDBError(err)
}

func (s *service) SelectTradeMon(ctx context.Context, tradeId, charId, pokemonId string) (*model.Trade, error) {
	row := s.conn.Db.QueryRowContext(ctx, `
		SELECT id, room_id, initiator_char_id, partner_char_id,
		       initiator_mon_id, partner_mon_id,
		       initiator_confirmed, partner_confirmed,
		       status, created_at, updated_at
		FROM fn_trade_ofrecer($1, $2, $3)
	`, tradeId, charId, pokemonId)
	tr, err := scanTradeRow(row)
	if err != nil {
		return nil, classifyDBError(err)
	}
	return tr, nil
}

func (s *service) ConfirmTrade(ctx context.Context, tradeId, charId string) (*model.Trade, bool, []string, error) {
	tx, err := s.conn.Db.BeginTx(ctx, nil)
	if err != nil {
		return nil, false, nil, err
	}
	defer tx.Rollback()

	var tr model.Trade
	var completed bool
	err = tx.QueryRowContext(ctx, `
		SELECT id, room_id, initiator_char_id, partner_char_id,
		       initiator_mon_id, partner_mon_id,
		       initiator_confirmed, partner_confirmed,
		       status, created_at, updated_at, completed
		FROM fn_trade_completar($1, $2)
	`, tradeId, charId).Scan(
		&tr.ID, &tr.RoomID, &tr.InitiatorCharID, &tr.PartnerCharID,
		&tr.InitiatorMonID, &tr.PartnerMonID,
		&tr.InitiatorConfirmed, &tr.PartnerConfirmed,
		&tr.Status, &tr.CreatedAt, &tr.UpdatedAt, &completed,
	)
	if err != nil {
		return nil, false, nil, classifyDBError(err)
	}

	var evolutions []string
	if completed && tr.InitiatorMonID != nil && tr.PartnerMonID != nil {
		applyTradeEvo := func(monID, newOwnerCharID string) error {
			row := tx.QueryRowContext(ctx, `SELECT `+pokemonSelectCols+` FROM pokemon_instances WHERE id = $1 FOR UPDATE`, monID)
			mon, err := scanPokemon(row)
			if err != nil {
				return classifyDBError(err)
			}
			sp := s.cat.SpeciesByID[mon.SpeciesID]
			held := ""
			if mon.HeldItemID != nil {
				held = *mon.HeldItemID
			}
			target, consumeItem := battle.CheckTradeEvolution(s.cat, sp, held)
			if target == nil {
				return nil
			}
			newAbility := battle.EvolvedAbilityWithSlot(sp, target, mon.AbilityID, mon.AbilitySlot)
			st := battle.ComputeModelStats(s.cat, target, &mon)
			newHP := min(st.MaxHP, max(1, mon.HP+(st.MaxHP-mon.MaxHP)))
			var newHeld any = mon.HeldItemID
			if consumeItem {
				newHeld = nil
			}
			if _, err := tx.ExecContext(ctx, `
				UPDATE pokemon_instances
				SET species_id = $2,
				    nickname = CASE WHEN nickname = $3 THEN $4 ELSE nickname END,
				    ability_id = $5,
				    held_item_id = $6,
				    max_hp = $7,
				    hp = $8,
				    updated_at = NOW()
				WHERE id = $1
			`, mon.ID, target.SpeciesID, sp.Name, target.Name, newAbility, newHeld, st.MaxHP, newHP); err != nil {
				return classifyDBError(err)
			}
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO character_pokedex (character_id, species_id, seen, caught, shiny_caught)
				VALUES ($1, $2, TRUE, TRUE, $3)
				ON CONFLICT (character_id, species_id)
				DO UPDATE SET seen = TRUE, caught = TRUE, shiny_caught = (character_pokedex.shiny_caught OR EXCLUDED.shiny_caught), updated_at = NOW()
			`, newOwnerCharID, target.SpeciesID, mon.IsShiny); err != nil {
				return classifyDBError(err)
			}
			evolutions = append(evolutions, fmt.Sprintf("¡%s evolucionó en %s tras el intercambio!", mon.Nickname, target.Name))
			return nil
		}

		if err := applyTradeEvo(*tr.PartnerMonID, tr.InitiatorCharID); err != nil {
			return nil, false, nil, err
		}
		if err := applyTradeEvo(*tr.InitiatorMonID, tr.PartnerCharID); err != nil {
			return nil, false, nil, err
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, false, nil, classifyDBError(err)
	}
	return &tr, completed, evolutions, nil
}
