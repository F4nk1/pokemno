package service

import (
	"context"
	"database/sql"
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
		INSERT INTO trades (room_id, initiator_char_id, partner_char_id, status)
		VALUES ($1, $2, $3, 'pending')
		RETURNING id, room_id, initiator_char_id, partner_char_id,
		          initiator_mon_id, partner_mon_id,
		          initiator_confirmed, partner_confirmed,
		          status, created_at, updated_at
	`, roomId, initiatorCharId, partnerCharId)
	tr, err := scanTradeRow(row)
	if err != nil {
		return nil, classifyError(err, false)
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
		return nil, classifyError(err, false)
	}
	return tr, nil
}

func (s *service) UpdateTradeStatus(ctx context.Context, tradeId, status string) error {
	_, err := s.conn.Db.ExecContext(ctx, `
		UPDATE trades SET status = $2, updated_at = NOW() WHERE id = $1
	`, tradeId, status)
	return classifyError(err, false)
}

func (s *service) SelectTradeMon(ctx context.Context, tradeId, charId, pokemonId string) (*model.Trade, error) {
	tx, err := s.conn.Db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var ownerID string
	if err := tx.QueryRowContext(ctx, `
		SELECT character_id FROM pokemon_instances WHERE id = $1 AND location = 'party' AND dead_at IS NULL
	`, pokemonId).Scan(&ownerID); err != nil {
		return nil, classifyError(err, false)
	}
	if ownerID != charId {
		return nil, &BusinessError{Message: "Ese Pokémon no pertenece a tu equipo."}
	}

	row := tx.QueryRowContext(ctx, `
		SELECT id, room_id, initiator_char_id, partner_char_id,
		       initiator_mon_id, partner_mon_id,
		       initiator_confirmed, partner_confirmed,
		       status, created_at, updated_at
		FROM trades WHERE id = $1 FOR UPDATE
	`, tradeId)
	tr, err := scanTradeRow(row)
	if err != nil {
		return nil, classifyError(err, false)
	}
	if tr.Status != "open" {
		return nil, &BusinessError{Message: "El intercambio ya no está abierto."}
	}

	var updRow *sql.Row
	switch charId {
	case tr.InitiatorCharID:
		updRow = tx.QueryRowContext(ctx, `
			UPDATE trades
			SET initiator_mon_id = $2, initiator_confirmed = FALSE, partner_confirmed = FALSE, updated_at = NOW()
			WHERE id = $1
			RETURNING id, room_id, initiator_char_id, partner_char_id,
			          initiator_mon_id, partner_mon_id,
			          initiator_confirmed, partner_confirmed,
			          status, created_at, updated_at
		`, tradeId, pokemonId)
	case tr.PartnerCharID:
		updRow = tx.QueryRowContext(ctx, `
			UPDATE trades
			SET partner_mon_id = $2, initiator_confirmed = FALSE, partner_confirmed = FALSE, updated_at = NOW()
			WHERE id = $1
			RETURNING id, room_id, initiator_char_id, partner_char_id,
			          initiator_mon_id, partner_mon_id,
			          initiator_confirmed, partner_confirmed,
			          status, created_at, updated_at
		`, tradeId, pokemonId)
	default:
		return nil, &BusinessError{Message: "No formas parte de este intercambio."}
	}

	updated, err := scanTradeRow(updRow)
	if err != nil {
		return nil, classifyError(err, false)
	}
	if err := tx.Commit(); err != nil {
		return nil, classifyError(err, false)
	}
	return updated, nil
}

func (s *service) ConfirmTrade(ctx context.Context, tradeId, charId string) (*model.Trade, bool, []string, error) {
	tx, err := s.conn.Db.BeginTx(ctx, nil)
	if err != nil {
		return nil, false, nil, err
	}
	defer tx.Rollback()

	row := tx.QueryRowContext(ctx, `
		SELECT id, room_id, initiator_char_id, partner_char_id,
		       initiator_mon_id, partner_mon_id,
		       initiator_confirmed, partner_confirmed,
		       status, created_at, updated_at
		FROM trades WHERE id = $1 FOR UPDATE
	`, tradeId)
	tr, err := scanTradeRow(row)
	if err != nil {
		return nil, false, nil, classifyError(err, false)
	}
	if tr.Status != "open" {
		return nil, false, nil, &BusinessError{Message: "El intercambio no está activo."}
	}
	if tr.InitiatorMonID == nil || tr.PartnerMonID == nil {
		return nil, false, nil, &BusinessError{Message: "Ambos jugadores deben elegir un Pokémon antes de confirmar."}
	}

	switch charId {
	case tr.InitiatorCharID:
		tr.InitiatorConfirmed = true
	case tr.PartnerCharID:
		tr.PartnerConfirmed = true
	default:
		return nil, false, nil, &BusinessError{Message: "No formas parte de este intercambio."}
	}

	completed := false
	var evolutions []string
	if tr.InitiatorConfirmed && tr.PartnerConfirmed {
		iMonRow := tx.QueryRowContext(ctx, `SELECT `+pokemonSelectCols+` FROM pokemon_instances WHERE id = $1 FOR UPDATE`, *tr.InitiatorMonID)
		iMon, err := scanPokemon(iMonRow)
		if err != nil {
			return nil, false, nil, classifyError(err, false)
		}
		pMonRow := tx.QueryRowContext(ctx, `SELECT `+pokemonSelectCols+` FROM pokemon_instances WHERE id = $1 FOR UPDATE`, *tr.PartnerMonID)
		pMon, err := scanPokemon(pMonRow)
		if err != nil {
			return nil, false, nil, classifyError(err, false)
		}
		if iMon.CharacterID != tr.InitiatorCharID || pMon.CharacterID != tr.PartnerCharID ||
			iMon.Location != "party" || pMon.Location != "party" {
			return nil, false, nil, &BusinessError{Message: "Uno de los Pokémon ya no está disponible en el equipo."}
		}

		// Park initiator's mon temporarily inside tx to avoid unique slot collisions.
		if _, err := tx.ExecContext(ctx, `
			UPDATE pokemon_instances SET location = 'daycare', box_index = 0, slot_index = 0, updated_at = NOW() WHERE id = $1
		`, iMon.ID); err != nil {
			return nil, false, nil, classifyError(err, false)
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE pokemon_instances SET character_id = $2, location = 'party', box_index = 0, slot_index = $3, updated_at = NOW() WHERE id = $1
		`, pMon.ID, tr.InitiatorCharID, iMon.SlotIndex); err != nil {
			return nil, false, nil, classifyError(err, false)
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE pokemon_instances SET character_id = $2, location = 'party', box_index = 0, slot_index = $3, updated_at = NOW() WHERE id = $1
		`, iMon.ID, tr.PartnerCharID, pMon.SlotIndex); err != nil {
			return nil, false, nil, classifyError(err, false)
		}

		// Evaluate authentic EVO_TRADE / EVO_TRADE_ITEM evolutions on both swapped Pokémon!
		applyTradeEvo := func(mon *model.PokemonInstance, newOwnerCharID string) error {
			sp := s.cat.SpeciesByID[mon.SpeciesID]
			held := ""
			if mon.HeldItemID != nil {
				held = *mon.HeldItemID
			}
			finalSpeciesID := mon.SpeciesID
			if target, consumeItem := battle.CheckTradeEvolution(s.cat, sp, held); target != nil {
				newAbility := battle.EvolvedAbility(sp, target, mon.AbilityID)
				st := battle.ComputeModelStats(s.cat, target, mon)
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
					return classifyError(err, false)
				}
				finalSpeciesID = target.SpeciesID
				evolutions = append(evolutions, fmt.Sprintf("¡%s evolucionó en %s tras el intercambio!", mon.Nickname, target.Name))
			}
			// Mark both received species (and evolved species) in Pokédex
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO character_pokedex (character_id, species_id, seen, caught, shiny_caught)
				VALUES ($1, $2, TRUE, TRUE, $3)
				ON CONFLICT (character_id, species_id)
				DO UPDATE SET seen = TRUE, caught = TRUE, shiny_caught = (character_pokedex.shiny_caught OR EXCLUDED.shiny_caught), updated_at = NOW()
			`, newOwnerCharID, mon.SpeciesID, mon.IsShiny); err != nil {
				return classifyError(err, false)
			}
			if finalSpeciesID != mon.SpeciesID {
				if _, err := tx.ExecContext(ctx, `
					INSERT INTO character_pokedex (character_id, species_id, seen, caught, shiny_caught)
					VALUES ($1, $2, TRUE, TRUE, $3)
					ON CONFLICT (character_id, species_id)
					DO UPDATE SET seen = TRUE, caught = TRUE, shiny_caught = (character_pokedex.shiny_caught OR EXCLUDED.shiny_caught), updated_at = NOW()
				`, newOwnerCharID, finalSpeciesID, mon.IsShiny); err != nil {
					return classifyError(err, false)
				}
			}
			return nil
		}

		if err := applyTradeEvo(&pMon, tr.InitiatorCharID); err != nil {
			return nil, false, nil, err
		}
		if err := applyTradeEvo(&iMon, tr.PartnerCharID); err != nil {
			return nil, false, nil, err
		}

		tr.Status = "completed"
		completed = true
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE trades
		SET initiator_confirmed = $2, partner_confirmed = $3, status = $4, updated_at = NOW()
		WHERE id = $1
	`, tr.ID, tr.InitiatorConfirmed, tr.PartnerConfirmed, tr.Status); err != nil {
		return nil, false, nil, classifyError(err, false)
	}

	if err := tx.Commit(); err != nil {
		return nil, false, nil, classifyError(err, false)
	}
	return tr, completed, evolutions, nil
}
