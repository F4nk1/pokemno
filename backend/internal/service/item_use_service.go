package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/F4nk1/pokemno/backend/internal/battle"
	"github.com/F4nk1/pokemno/backend/internal/common"
	"github.com/F4nk1/pokemno/backend/internal/gamedata"
	"github.com/F4nk1/pokemno/backend/internal/model"
	"github.com/F4nk1/pokemno/backend/internal/tracer"
	"github.com/F4nk1/pokemno/backend/internal/world"
)

func repelStepsForItem(itemID string) (int, bool) {
	switch itemID {
	case "ITEM_REPEL":
		return 100, true
	case "ITEM_SUPER_REPEL":
		return 200, true
	case "ITEM_MAX_REPEL":
		return 250, true
	default:
		return 0, false
	}
}

// MoveLearnOffer carries data for prompting the player to replace a 4th move.
type MoveLearnOffer struct {
	PokemonID    string
	PokemonName  string
	MoveID       string
	CurrentMoves []model.PokemonMove
}

// ItemActionResult captures outcomes of overworld item/TM/stone/equip/shop/rename operations.
type ItemActionResult struct {
	DelegateFieldAction string
	InventoryUpdated    bool
	ShopNPC             *gamedata.MapNPC
	Dialog              *DialogNotice
	MovePrompt          *MoveLearnOffer
	Feed                *FeedNotice
	Err                 *ServiceError
}

func (s *SocialService) UseOverworldItem(ctx context.Context, sess PlayerSession, room *model.Room, ch *model.Character, itemID, pokemonID string) ItemActionResult {
	if s.battles.InAnyBattle(ch.ID) {
		return ItemActionResult{Err: &ServiceError{Code: common.CONFLICT_ERROR, Message: "No puedes usar objetos de mochila fuera de combate ahora."}}
	}
	it, exists := s.cat.Items[itemID]
	if !exists || !it.UsableOverworld {
		return ItemActionResult{Err: &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: "Este objeto no se puede usar aquí."}}
	}
	switch itemID {
	case "ITEM_OLD_ROD":
		return ItemActionResult{DelegateFieldAction: "fish_old"}
	case "ITEM_GOOD_ROD":
		return ItemActionResult{DelegateFieldAction: "fish_good"}
	case "ITEM_SUPER_ROD":
		return ItemActionResult{DelegateFieldAction: "fish_super"}
	}
	if itemID == "ITEM_MACH_BIKE" || itemID == "ITEM_ACRO_BIKE" {
		return ItemActionResult{DelegateFieldAction: "bike"}
	}
	if steps, isRepel := repelStepsForItem(itemID); isRepel {
		if ch.RepelSteps > 0 {
			return ItemActionResult{Err: &ServiceError{Code: common.CONFLICT_ERROR, Message: "Ya tienes un repelente activo."}}
		}
		ok, err := s.repo.ConsumeItem(ctx, ch.ID, itemID, 1)
		if err != nil || !ok {
			return ItemActionResult{Err: &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: "No te quedan unidades de ese objeto."}}
		}
		ch.RepelSteps = steps
		itemCopy := itemID
		ch.RepelItemID = &itemCopy
		if err := s.repo.SaveCharacterRepel(ctx, ch); err != nil {
			tracer.Errorf(ctx, "SaveCharacterRepel failed (char=%s): %v", ch.ID, err)
		}
		return ItemActionResult{
			InventoryUpdated: true,
			Dialog: &DialogNotice{
				Speaker: "Mochila",
				Text:    fmt.Sprintf("¡Usaste %s! Alejará a los Pokémon salvajes débiles durante %d pasos.", it.Name, steps),
			},
		}
	}

	party, err := s.repo.ListParty(ctx, ch.ID)
	if err != nil {
		return ItemActionResult{}
	}
	var target *model.PokemonInstance
	for i := range party {
		if party[i].ID == pokemonID {
			target = &party[i]
			break
		}
	}
	if target == nil {
		return ItemActionResult{Err: &ServiceError{Code: common.NOT_FOUND_ERROR, Message: "Pokémon no encontrado"}}
	}
	if it.Category == "tm" {
		return s.useTMItem(ctx, sess, ch, target, itemID, it)
	}
	if it.IsEvoStone {
		return s.useEvolutionStone(ctx, sess, room, ch, target, itemID)
	}

	newHP, newStatus, msgVerb, canApply := battle.ApplyMedicineEffect(it, target.HP, target.MaxHP, target.Status)
	if !canApply {
		return ItemActionResult{Dialog: &DialogNotice{Speaker: "Mochila", Text: msgVerb}}
	}
	ok, err := s.repo.ConsumeItem(ctx, ch.ID, itemID, 1)
	if err != nil || !ok {
		return ItemActionResult{Err: &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: "No te quedan unidades de ese objeto."}}
	}
	_ = s.repo.SavePokemonBattleState(ctx, target.ID, newHP, newStatus, target.Moves)
	return ItemActionResult{
		InventoryUpdated: true,
		Dialog:           &DialogNotice{Speaker: "Mochila", Text: "¡" + target.Nickname + " " + msgVerb + "!"},
	}
}

func (s *SocialService) useTMItem(ctx context.Context, sess PlayerSession, ch *model.Character, target *model.PokemonInstance, itemID string, it gamedata.Item) ItemActionResult {
	mvID, canLearn := s.cat.CanLearnTM(target.SpeciesID, itemID)
	if mvID == "" {
		return ItemActionResult{Err: &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: "MT/MO no reconocida."}}
	}
	if !canLearn {
		return ItemActionResult{Err: &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: target.Nickname + " no es compatible con " + it.Name + "."}}
	}
	for _, cur := range target.Moves {
		if cur.MoveID == mvID {
			return ItemActionResult{Err: &ServiceError{Code: common.CONFLICT_ERROR, Message: target.Nickname + " ya conoce ese movimiento."}}
		}
	}
	mvDef := s.cat.Moves[mvID]
	isHM := strings.HasPrefix(itemID, "ITEM_HM")
	if len(target.Moves) < 4 {
		if !isHM {
			if ok, err := s.repo.ConsumeItem(ctx, ch.ID, itemID, 1); err != nil || !ok {
				return ItemActionResult{Err: &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: "No te queda esa MT."}}
			}
		}
		_, _ = s.repo.LearnMove(ctx, target.ID, mvID, mvDef.PP)
		return ItemActionResult{
			InventoryUpdated: true,
			Dialog:           &DialogNotice{Speaker: "MT/MO", Text: fmt.Sprintf("¡%s aprendió %s!", target.Nickname, mvDef.Name)},
		}
	}
	sess.AppendPendingMove(target.ID, mvID)
	return ItemActionResult{
		MovePrompt: &MoveLearnOffer{
			PokemonID: target.ID, PokemonName: target.Nickname, MoveID: mvID, CurrentMoves: target.Moves,
		},
	}
}

func (s *SocialService) useEvolutionStone(ctx context.Context, sess PlayerSession, room *model.Room, ch *model.Character, target *model.PokemonInstance, itemID string) ItemActionResult {
	return s.useEvolutionStoneAt(ctx, sess, room, ch, target, itemID, time.Now())
}

func (s *SocialService) useEvolutionStoneAt(ctx context.Context, sess PlayerSession, room *model.Room, ch *model.Character, target *model.PokemonInstance, itemID string, now time.Time) ItemActionResult {
	sp := s.cat.SpeciesByID[target.SpeciesID]
	if sp != nil {
		isNight := world.DayPhase(now) == "night"
		for _, ev := range sp.Evolutions {
			if ev.Method != "EVO_ITEM" || ev.Item != itemID {
				continue
			}
			if ev.Gender != "" && target.Gender != ev.Gender {
				continue
			}
			if ev.TimeOfDay == "day" && isNight {
				continue
			}
			if ev.TimeOfDay == "night" && !isNight {
				continue
			}
			evolved := s.cat.SpeciesByID[ev.TargetID]
			if evolved == nil {
				continue
			}
			ok, err := s.repo.ConsumeItem(ctx, ch.ID, itemID, 1)
			if err != nil || !ok {
				return ItemActionResult{Err: &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: "No te quedan unidades de esa piedra."}}
			}
			oldName := target.Nickname
			newAbility := battle.EvolvedAbilityWithSlot(sp, evolved, target.AbilityID, target.AbilitySlot)
			st := battle.ComputeModelStats(s.cat, evolved, target)
			newHP := min(st.MaxHP, max(1, target.HP+(st.MaxHP-target.MaxHP)))
			_ = s.repo.EvolvePokemon(ctx, ch.ID, target.ID, sp.Name, evolved.SpeciesID, evolved.Name, newAbility, target.IsShiny, st.MaxHP, newHP)
			return ItemActionResult{
				InventoryUpdated: true,
				Feed:             &FeedNotice{RoomID: room.ID, CharacterID: ch.ID, Kind: "evolve", Message: "¡El " + oldName + " de " + sess.SessionUsername() + " evolucionó en " + evolved.Name + "!"},
				Dialog:           &DialogNotice{Speaker: "Evolución", Text: "¡" + oldName + " ha evolucionado en " + evolved.Name + "!"},
			}
		}
	}
	return ItemActionResult{Err: &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: "Esa piedra no tiene efecto sobre " + target.Nickname + "."}}
}

func (s *SocialService) EquipItem(ctx context.Context, ch *model.Character, pokemonID, itemID string) ItemActionResult {
	if s.battles.InAnyBattle(ch.ID) {
		return ItemActionResult{Err: &ServiceError{Code: common.CONFLICT_ERROR, Message: "No puedes cambiar objetos equipados en combate."}}
	}
	if itemID != "" {
		def, ok := s.cat.Items[itemID]
		if !ok || !def.Equippable {
			return ItemActionResult{Err: &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: "Ese objeto no se puede equipar."}}
		}
	}
	if err := s.repo.EquipHeldItem(ctx, ch.ID, pokemonID, itemID); err != nil {
		return ItemActionResult{Err: &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: err.Error()}}
	}
	label := "devuelto a la mochila"
	if itemID != "" {
		name := itemID
		if def, ok := s.cat.Items[itemID]; ok && def.Name != "" {
			name = def.Name
		}
		label = "equipado: " + name
	}
	return ItemActionResult{
		InventoryUpdated: true,
		Dialog:           &DialogNotice{Speaker: "Mochila", Text: "Objeto " + label + "."},
	}
}

func (s *SocialService) LearnMoveChoice(ctx context.Context, sess PlayerSession, ch *model.Character, pokemonID, moveID string, replaceSlot int) ItemActionResult {
	if !sess.ConsumePendingMove(pokemonID, moveID) {
		return ItemActionResult{Err: &ServiceError{Code: common.CONFLICT_ERROR, Message: "No hay ninguna solicitud pendiente para aprender ese movimiento."}}
	}

	if replaceSlot < 0 || replaceSlot > 3 {
		return ItemActionResult{Dialog: &DialogNotice{Speaker: "Movimiento", Text: "Se conservó el repertorio actual."}}
	}
	def, ok := s.cat.Moves[moveID]
	if !ok {
		return ItemActionResult{}
	}
	if err := s.repo.ReplaceMove(ctx, ch.ID, pokemonID, replaceSlot, moveID, def.PP); err != nil {
		return ItemActionResult{Err: &ServiceError{Code: common.DATABASE_ERROR, Message: "No se pudo aprender el movimiento."}}
	}
	if b := s.battles.GetBattle(ch.ID); b != nil {
		for _, cm := range b.PlayerParty {
			if cm != nil && cm.ID == pokemonID && replaceSlot < len(cm.Moves) {
				cm.Moves[replaceSlot].MoveID = moveID
				cm.Moves[replaceSlot].PP = def.PP
				cm.Moves[replaceSlot].MaxPP = def.PP
			}
		}
	}
	return ItemActionResult{
		InventoryUpdated: true,
		Dialog:           &DialogNotice{Speaker: "Movimiento", Text: "¡Aprendió " + def.Name + "!"},
	}
}

func (s *SocialService) ReorderParty(ctx context.Context, ch *model.Character, fromSlot, toSlot int) *ServiceError {
	if s.battles.InAnyBattle(ch.ID) {
		return &ServiceError{Code: common.CONFLICT_ERROR, Message: "No puedes reordenar el equipo durante un combate."}
	}
	if err := s.repo.SwapPartySlots(ctx, ch.ID, fromSlot, toSlot); err != nil {
		return &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: "No se pudo cambiar el orden del equipo."}
	}
	return nil
}

func (s *SocialService) BuyItem(ctx context.Context, ch *model.Character, itemID string, qty int) ItemActionResult {
	if s.battles.InAnyBattle(ch.ID) {
		return ItemActionResult{Err: &ServiceError{Code: common.CONFLICT_ERROR, Message: "No puedes comprar durante un combate."}}
	}
	shopNPC := s.cat.NearbyShopNPC(ch.MapID, ch.X, ch.Y)
	if shopNPC == nil {
		return ItemActionResult{Err: &ServiceError{Code: common.CONFLICT_ERROR, Message: "Debes estar junto al mostrador de una Tienda Pokémon."}}
	}
	inStock := false
	for _, iid := range shopNPC.ShopItems {
		if iid == itemID {
			inStock = true
			break
		}
	}
	def, exists := s.cat.Items[itemID]
	if !inStock || !exists || def.Price <= 0 || qty <= 0 || qty > 50 {
		return ItemActionResult{Err: &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: "Objeto o cantidad inválida en esta tienda."}}
	}
	ok, err := s.repo.BuyShopItem(ctx, ch, itemID, qty, def.Price)
	if err != nil {
		return ItemActionResult{Err: &ServiceError{Code: common.DATABASE_ERROR, Message: "No se pudo completar la compra"}}
	}
	if !ok {
		return ItemActionResult{Err: &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: "No tienes suficiente dinero"}}
	}
	return ItemActionResult{InventoryUpdated: true, ShopNPC: shopNPC}
}

func (s *SocialService) SellItem(ctx context.Context, ch *model.Character, itemID string, qty int) ItemActionResult {
	if s.battles.InAnyBattle(ch.ID) {
		return ItemActionResult{Err: &ServiceError{Code: common.CONFLICT_ERROR, Message: "No puedes vender durante un combate."}}
	}
	shopNPC := s.cat.NearbyShopNPC(ch.MapID, ch.X, ch.Y)
	if shopNPC == nil {
		return ItemActionResult{Err: &ServiceError{Code: common.CONFLICT_ERROR, Message: "Debes estar junto al mostrador de una Tienda Pokémon."}}
	}
	def, exists := s.cat.Items[itemID]
	sellPrice := def.Price / 2
	if !exists || sellPrice <= 0 || def.Category == "key" || qty <= 0 || qty > 99 {
		return ItemActionResult{Err: &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: "Ese objeto no se puede vender."}}
	}
	ok, err := s.repo.SellShopItem(ctx, ch, itemID, qty, sellPrice)
	if err != nil {
		return ItemActionResult{Err: &ServiceError{Code: common.DATABASE_ERROR, Message: "No se pudo completar la venta."}}
	}
	if !ok {
		return ItemActionResult{Err: &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: "No tienes suficientes unidades."}}
	}
	return ItemActionResult{InventoryUpdated: true, ShopNPC: shopNPC}
}

func (s *SocialService) RenamePokemon(ctx context.Context, ch *model.Character, pokemonID, rawNick string) ItemActionResult {
	nick := strings.TrimSpace(rawNick)
	if err := s.repo.RenamePokemon(ctx, ch.ID, pokemonID, nick); err != nil {
		return ItemActionResult{Err: &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: err.Error()}}
	}
	return ItemActionResult{
		InventoryUpdated: true,
		Dialog:           &DialogNotice{Speaker: "Apodo", Text: "¡Apodo actualizado a " + nick + "!"},
	}
}
