// PBH Ref: src/party_menu.c (ItemUseCB_*, CanTeachMove, NotUsingHPEVItemOnShedinja, IsItemFlute,
// MoveHeldItem, BattlePartyOrder, DoesSelectedMonKnowHM), src/pokemon.c (GetItemEffectParamOffset),
// src/data/party_menu.h (sRotomFormChangeMoves), src/fldeff_softboiled.c (rescate de lógica MaxHP/5)
package storage

import (
	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/model"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
	"github.com/F4nk1/pokemno/backend/internal/mon/growth"
)

// Constantes de movimientos de cambio de forma de Rotom rescatadas de src/data/party_menu.h:1046-1060.
const (
	RotomBaseMove  = constants.MoveThunderShock
	RotomHeatMove  = constants.MoveOverheat
	RotomWashMove  = constants.MoveHydroPump
	RotomFrostMove = constants.MoveBlizzard
	RotomFanMove   = constants.MoveAirSlash
	RotomMowMove   = constants.MoveLeafStorm
)

var rotomFormChangeMoves = [5]constants.Move{
	RotomHeatMove,
	RotomWashMove,
	RotomFrostMove,
	RotomFanMove,
	RotomMowMove,
}

// RotomFormChangeMoves devuelve una copia de los 5 movimientos de electrodoméstico de Rotom
// (PBH: sRotomFormChangeMoves en src/data/party_menu.h:1053-1060).
func RotomFormChangeMoves() [5]constants.Move {
	return rotomFormChangeMoves
}

// NotUsingHPEVItemOnShedinja impide usar objetos de EV de PS sobre Shedinja
// (PBH: NotUsingHPEVItemOnShedinja en src/party_menu.c:4724-4729).
func NotUsingHPEVItemOnShedinja(mon *entity.Pokemon, itemEffect []uint8) bool {
	if mon == nil {
		return false
	}
	if GetItemEffectType(itemEffect) == constants.ItemEffectHPEV && mon.Box.EffectiveSpecies() == constants.SpeciesShedinja {
		return false
	}
	return true
}

// IsItemFlute indica si item es Flauta Azul, Roja o Amarilla (PBH: IsItemFlute en src/party_menu.c:4731-4736).
func IsItemFlute(item constants.Item) bool {
	return item == constants.ItemBlueFlute || item == constants.ItemRedFlute || item == constants.ItemYellowFlute
}

// GetItemEffectParamOffset calcula el desplazamiento dentro de itemEffect del argumento asociado a (effectByte, effectBit)
// (PBH: GetItemEffectParamOffset en src/pokemon.c:4405-4510).
func GetItemEffectParamOffset(itemEffect []uint8, effectByte, effectBit uint8) uint8 {
	if len(itemEffect) < constants.ItemEffectArgStart {
		return 0
	}
	offset := uint8(constants.ItemEffectArgStart)
	for i := uint8(0); i < constants.ItemEffectArgStart; i++ {
		switch i {
		case 0, 1, 2, 3:
			if i == effectByte {
				return 0
			}
		case 4:
			effectFlags := itemEffect[4]
			if effectFlags&uint8(constants.Item4PPUp) != 0 {
				effectFlags &^= uint8(constants.Item4PPUp)
			}
			bit := effectBit
			for j := 0; effectFlags != 0; j++ {
				if effectFlags&1 != 0 {
					switch j {
					case 2: // Item4HealHP
						if effectFlags&uint8(constants.Item4Revive>>2) != 0 {
							effectFlags &^= uint8(constants.Item4Revive >> 2)
						}
						fallthrough
					case 0, 1, 3: // Item4EVHP, Item4EVAtk, Item4HealPP
						if i == effectByte && (effectFlags&bit) != 0 {
							return offset
						}
						offset++
					case 7: // Item4EvoStone
						if i == effectByte {
							return 0
						}
					}
				}
				effectFlags >>= 1
				if i == effectByte {
					bit >>= 1
				}
			}
		case 5:
			effectFlags := itemEffect[5]
			bit := effectBit
			for j := 0; effectFlags != 0; j++ {
				if effectFlags&1 != 0 {
					switch j {
					case 0, 1, 2, 3, 4, 5, 6: // EV Def/Speed/SpDef/SpAtk, PPMax, FriendshipLow/Mid
						if i == effectByte && (effectFlags&bit) != 0 {
							return offset
						}
						offset++
					case 7: // FriendshipHigh
						if i == effectByte {
							return 0
						}
					}
				}
				effectFlags >>= 1
				if i == effectByte {
					bit >>= 1
				}
			}
		}
	}
	return offset
}

// RareCandyResult resume el resultado autoritativo de usar Caramelo Raro o Caramelo Experiencia.
type RareCandyResult struct {
	Used                bool
	InitialLevel        uint8
	FinalLevel          uint8
	AutoLearnedMoves    []constants.Move
	PendingReplaceMoves []constants.Move
	EvoTargetSpecies    constants.SpeciesID
	CanStopEvo          bool
}

// UseRareOrExpCandy implementa ItemUseCB_RareCandy (src/party_menu.c:5691-5775):
// - Bloquea la subida de nivel si B_RARE_CANDY_CAP && level >= GetCurrentLevelCap().
// - Si no pudo subir pero holdEffectParam == 0 (Caramelo Raro), intenta igualmente evolucionar (Nv. 100 / tope de nivel).
// - Si subió de nivel, recorre el aprendizaje de movimientos de todos los niveles ganados y comprueba evolución.
func UseRareOrExpCandy(
	mon *entity.Pokemon,
	item constants.Item,
	itemEffect []uint8,
	ctx ItemUseContext,
) RareCandyResult {
	res := RareCandyResult{CanStopEvo: true}
	if mon == nil || ctx.Snap == nil {
		return res
	}
	holdEffectParam := ctx.Snap.Items[item].HoldEffectParam
	res.InitialLevel = mon.Level
	res.FinalLevel = mon.Level

	levelCap := growth.GetCurrentLevelCap(ctx.CapsCfg, ctx.FlagGet, ctx.VarGet)
	cannotUseEffect := true
	if !(ctx.CapsCfg.RareCandyCap && uint32(res.InitialLevel) >= levelCap) {
		eff := PokemonUseItemEffects(mon, item, itemEffect, 0, ctx)
		cannotUseEffect = eff.NoEffect
	}

	if cannotUseEffect {
		if holdEffectParam == 0 { // Caramelo Raro puede disparar evolución en Nv. 100 / tope de nivel
			canStop := true
			target := entity.GetEvolutionTargetSpecies(mon, constants.EvoModeNormal, uint16(constants.ItemNone), &canStop, constants.CheckEvo, ctx.EvoCtx)
			if target != constants.SpeciesNone {
				entity.GetEvolutionTargetSpecies(mon, constants.EvoModeNormal, uint16(constants.ItemNone), &canStop, constants.DoEvo, ctx.EvoCtx)
				if ctx.RemoveBagItem != nil {
					ctx.RemoveBagItem(item, 1)
				}
				res.Used = true
				res.EvoTargetSpecies = target
				res.CanStopEvo = canStop
			}
		}
		return res
	}

	res.Used = true
	res.FinalLevel = mon.Level
	if ctx.RemoveBagItem != nil {
		ctx.RemoveBagItem(item, 1)
	}

	if res.FinalLevel > res.InitialLevel {
		var iter entity.MoveLearnIterator
		for lvl := res.InitialLevel + 1; lvl <= res.FinalLevel; lvl++ {
			first := true
			for {
				savedLevel := mon.Level
				mon.Level = lvl
				status, mv := iter.TryLearningNewMove(mon, ctx.Snap, first)
				mon.Level = savedLevel
				first = false
				if status == 0 {
					break
				}
				if status == constants.MonAlreadyKnowsMove {
					continue
				}
				if status == constants.MonHasMaxMoves {
					res.PendingReplaceMoves = append(res.PendingReplaceMoves, mv)
				} else {
					res.AutoLearnedMoves = append(res.AutoLearnedMoves, mv)
				}
			}
		}
		canStop := true
		target := entity.GetEvolutionTargetSpecies(mon, constants.EvoModeNormal, uint16(constants.ItemNone), &canStop, constants.CheckEvo, ctx.EvoCtx)
		if target != constants.SpeciesNone {
			entity.GetEvolutionTargetSpecies(mon, constants.EvoModeNormal, uint16(constants.ItemNone), &canStop, constants.DoEvo, ctx.EvoCtx)
			res.EvoTargetSpecies = target
			res.CanStopEvo = canStop
		}
	}

	return res
}

// UseDynamaxCandy incrementa DynamaxLevel en 1 si aún es menor a MaxDynamaxLevel (10)
// (PBH: Task_DynamaxCandy / ItemUseCB_DynamaxCandy en src/party_menu.c:5970-6025).
func UseDynamaxCandy(mon *entity.Pokemon, item constants.Item, ctx ItemUseContext) bool {
	if mon == nil || mon.Box.DynamaxLevel >= constants.MaxDynamaxLevel {
		return false
	}
	mon.Box.DynamaxLevel++
	if ctx.RemoveBagItem != nil {
		ctx.RemoveBagItem(item, 1)
	}
	return true
}

func itemEffectToMonEV(mon *entity.Pokemon, effectType constants.ItemEffectType) uint8 {
	if mon == nil {
		return 0
	}
	switch effectType {
	case constants.ItemEffectHPEV:
		if mon.Box.EffectiveSpecies() != constants.SpeciesShedinja {
			return mon.Box.EVs[constants.StatHP]
		}
	case constants.ItemEffectAtkEV:
		return mon.Box.EVs[constants.StatAtk]
	case constants.ItemEffectDefEV:
		return mon.Box.EVs[constants.StatDef]
	case constants.ItemEffectSpeedEV:
		return mon.Box.EVs[constants.StatSpeed]
	case constants.ItemEffectSpAtkEV:
		return mon.Box.EVs[constants.StatSpAtk]
	case constants.ItemEffectSpDefEV:
		return mon.Box.EVs[constants.StatSpDef]
	}
	return 0
}

// ReduceEVResult resume el efecto de una baya reductora de EVs / amistad (PBH: ItemUseCB_ReduceEV).
type ReduceEVResult struct {
	Used              bool
	FriendshipChanged bool
	EVChanged         bool
}

// UseReduceEVBerry aplica una baya reductora de EVs verificando la guarda de Shedinja y
// que al menos la amistad o el EV hayan cambiado (PBH: ItemUseCB_ReduceEV en src/party_menu.c:5177-5240).
func UseReduceEVBerry(mon *entity.Pokemon, item constants.Item, itemEffect []uint8, ctx ItemUseContext) ReduceEVResult {
	if mon == nil {
		return ReduceEVResult{}
	}
	effectType := GetItemEffectType(itemEffect)
	oldFriendship := mon.Box.Friendship
	oldEV := itemEffectToMonEV(mon, effectType)

	eff := PokemonUseItemEffects(mon, item, itemEffect, 0, ctx)
	newFriendship := mon.Box.Friendship
	newEV := itemEffectToMonEV(mon, effectType)

	if eff.NoEffect || (oldFriendship == newFriendship && oldEV == newEV) {
		return ReduceEVResult{}
	}
	if ctx.RemoveBagItem != nil {
		ctx.RemoveBagItem(item, 1)
	}
	return ReduceEVResult{
		Used:              true,
		FriendshipChanged: oldFriendship != newFriendship,
		EVChanged:         oldEV != newEV,
	}
}

// UseResetEVs aplica un objeto de reinicio completo de EVs (PBH: ItemUseCB_ResetEVs en src/party_menu.c:5150-5175).
func UseResetEVs(mon *entity.Pokemon, item constants.Item, itemEffect []uint8, ctx ItemUseContext) bool {
	if mon == nil {
		return false
	}
	eff := PokemonUseItemEffects(mon, item, itemEffect, 0, ctx)
	if eff.NoEffect {
		return false
	}
	if ctx.RemoveBagItem != nil {
		ctx.RemoveBagItem(item, 1)
	}
	return true
}

// UsePPRecoveryOrPPUp aplica un Éter/Elixir/Más PP/PP Máx. al slot indicado y consume el objeto si tuvo efecto.
func UsePPRecoveryOrPPUp(mon *entity.Pokemon, item constants.Item, itemEffect []uint8, moveIndex uint8, ctx ItemUseContext) bool {
	if mon == nil {
		return false
	}
	eff := PokemonUseItemEffects(mon, item, itemEffect, moveIndex, ctx)
	if eff.NoEffect {
		return false
	}
	if ctx.RemoveBagItem != nil {
		ctx.RemoveBagItem(item, 1)
	}
	return true
}

// CanTeachMove comprueba si mon puede aprender move por MT/MO/Tutor (PBH: CanTeachMove en src/party_menu.c:2261-2271).
func CanTeachMove(mon *entity.Pokemon, move constants.Move, snap *catalog.CatalogSnapshot) constants.CanMoveBeLearned {
	if mon == nil {
		return constants.CannotLearnMove
	}
	if mon.Box.IsEgg {
		return constants.CannotLearnMoveIsEgg
	}
	if !entity.CanLearnTeachableMove(snap, mon.Box.SpeciesOrEgg(), move) {
		return constants.CannotLearnMove
	}
	if entity.MonKnowsMove(mon, move) {
		return constants.AlreadyKnowsMove
	}
	return constants.CanLearnMove
}

// TeachTMHMResult resume el resultado de enseñar una MT/MO a un Pokémon del equipo.
type TeachTMHMResult struct {
	Eligibility   constants.CanMoveBeLearned
	Learned       bool
	NeedsReplace  bool
	ForgottenMove constants.Move
}

// TeachTMHM enseña la MT/MO item a mon (en hueco libre si replaceSlot < 0 o reemplazando replaceSlot 0..3),
// aplicando AdjustFriendship(FriendshipEventLearnTMHM) y consumiendo el objeto si !Importance
// (PBH: ItemUseCB_TMHM + Task_LearnedMove en src/party_menu.c:5445-5505).
func TeachTMHM(mon *entity.Pokemon, item constants.Item, replaceSlot int, ctx ItemUseContext) TeachTMHMResult {
	move := ItemIdToBattleMoveID(item, ctx.Snap)
	elig := CanTeachMove(mon, move, ctx.Snap)
	if elig != constants.CanLearnMove {
		return TeachTMHMResult{Eligibility: elig}
	}

	var forgotten constants.Move
	if replaceSlot < 0 {
		res := entity.GiveMoveToMon(mon, ctx.Snap, move)
		if res == constants.MonHasMaxMoves {
			return TeachTMHMResult{Eligibility: elig, NeedsReplace: true}
		}
		if res == constants.MonAlreadyKnowsMove {
			return TeachTMHMResult{Eligibility: constants.AlreadyKnowsMove}
		}
	} else {
		if replaceSlot >= constants.MaxMonMoves {
			return TeachTMHMResult{Eligibility: elig}
		}
		slot := uint8(replaceSlot)
		forgotten = mon.Box.Moves[slot]
		if entity.CannotForgetMove(forgotten, ctx.PokeCfg) {
			return TeachTMHMResult{Eligibility: elig}
		}
		entity.RemoveMonPPBonus(mon, slot)
		entity.SetMonMoveSlot(mon, ctx.Snap, move, slot)
	}

	entity.AdjustFriendship(ctx.RNG, mon, constants.FriendshipEventLearnTMHM, ctx.Snap, entity.FriendshipContext{
		CurrentMapSec:        ctx.CurrentMapSec,
		SkipFriendshipChange: ctx.SkipFriendshipChange,
		EnigmaHoldEffect:     ctx.EnigmaHoldEffect,
	})
	importance := uint8(0)
	if ctx.Snap != nil {
		importance = ctx.Snap.Items[item].Importance
	}
	if importance == 0 && !ctx.ItemCfg.ReusableTMs && ctx.RemoveBagItem != nil {
		ctx.RemoveBagItem(item, 1)
	}
	return TeachTMHMResult{
		Eligibility:   elig,
		Learned:       true,
		ForgottenMove: forgotten,
	}
}

// deleteMonMove elimina el movimiento move de mon desplazando los slots restantes a la izquierda (PBH: DeleteMove en src/party_menu.c).
func deleteMonMove(mon *entity.Pokemon, move constants.Move) {
	if mon == nil || move == constants.MoveNone {
		return
	}
	for i := uint8(0); i < constants.MaxMonMoves; i++ {
		if mon.Box.Moves[i] == move {
			MoveDeleterForgetMove(&mon.Box, i)
			return
		}
	}
}

// DoesMonHaveAnyMoves indica si mon conoce al menos un movimiento distinto de MoveNone (PBH: DoesMonHaveAnyMoves).
func DoesMonHaveAnyMoves(mon *entity.Pokemon) bool {
	if mon == nil {
		return false
	}
	return GetNumMovesBoxMonHas(&mon.Box) > 0
}

// UseFormChange ejecuta FORM_CHANGE_ITEM_USE y consume el objeto si consumed es true
// (PBH: ItemUseCB_FormChange / ItemUseCB_FormChange_ConsumedOnUse en src/party_menu.c:6695-6729).
func UseFormChange(mon *entity.Pokemon, item constants.Item, consumed bool, ctx ItemUseContext) bool {
	if mon == nil {
		return false
	}
	if !entity.TryFormChange(mon, ctx.Snap, ctx.BattleCfg, constants.FormChangeItemUse, item, 0, constants.SpeciesNone, ctx.FormEnv) {
		return false
	}
	if consumed && ctx.RemoveBagItem != nil {
		ctx.RemoveBagItem(item, 1)
	}
	return true
}

// UseRotomCatalog transforma a Rotom al electrodoméstico applianceChoice (0=Base, 1=Calor, 2=Lavado, 3=Frío, 4=Ventilador, 5=Corte),
// elimina los movimientos exclusivos de formas anteriores y devuelve el movimiento a aprender si procede
// (PBH: ItemUseCB_RotomCatalog + Task_TryItemUseFormChange en src/party_menu.c:6670-6810).
func UseRotomCatalog(mon *entity.Pokemon, applianceChoice uint16, ctx ItemUseContext) (transformed bool, moveToLearn constants.Move) {
	if mon == nil || applianceChoice > 5 {
		return false, constants.MoveNone
	}
	if !entity.TryFormChange(mon, ctx.Snap, ctx.BattleCfg, constants.FormChangeItemUseMultichoice, constants.ItemRotomCatalog, applianceChoice, constants.SpeciesNone, ctx.FormEnv) {
		return false, constants.MoveNone
	}

	for _, mv := range rotomFormChangeMoves {
		deleteMonMove(mon, mv)
	}

	desired := RotomBaseMove
	if applianceChoice > 0 {
		desired = rotomFormChangeMoves[applianceChoice-1]
	}
	if ctx.ItemCfg.RotomCatalogThunderShock < constants.Gen9 && desired == RotomBaseMove {
		if !DoesMonHaveAnyMoves(mon) {
			return true, desired
		}
		return true, constants.MoveNone
	}
	return true, desired
}

// UseZygardeCube ejecuta el cambio de forma (choice=0) o de habilidad (choice=1) del Cubo de Zygarde
// (PBH: ItemUseCB_ZygardeCube en src/party_menu.c:6812-6832).
func UseZygardeCube(mon *entity.Pokemon, choice uint16, ctx ItemUseContext) bool {
	if mon == nil || choice > 1 {
		return false
	}
	return entity.TryFormChange(mon, ctx.Snap, ctx.BattleCfg, constants.FormChangeItemUseMultichoice, constants.ItemZygardeCube, choice, constants.SpeciesNone, ctx.FormEnv)
}

// DeleteInvalidFusionMoves elimina los movimientos que mon no puede conocer en su especie desfusionada
// (PBH: DeleteInvalidFusionMoves en src/party_menu.c:6288-6328).
func DeleteInvalidFusionMoves(mon *entity.Pokemon, species constants.SpeciesID, snap *catalog.CatalogSnapshot) {
	if mon == nil || snap == nil {
		return
	}
	levelUp := entity.GetSpeciesLevelUpLearnset(snap, species)
	teachable := entity.GetSpeciesTeachableLearnset(snap, species)
	eggMoves := entity.GetSpeciesEggMoves(snap, species)

	for i := 0; i < constants.MaxMonMoves; i++ {
		move := mon.Box.Moves[i]
		if move == constants.MoveNone {
			continue
		}
		toDelete := true
		for _, entry := range levelUp {
			if entry.Move == constants.Move(constants.LevelUpMoveEnd) {
				break
			}
			if entry.Move == move {
				toDelete = false
				break
			}
		}
		if !toDelete {
			continue
		}
		for _, m := range teachable {
			if m == constants.MoveUnavailable {
				break
			}
			if m == move {
				toDelete = false
				break
			}
		}
		if !toDelete {
			continue
		}
		for _, m := range eggMoves {
			if m == constants.MoveUnavailable {
				break
			}
			if m == move {
				toDelete = false
				break
			}
		}
		if toDelete {
			deleteMonMove(mon, move)
		}
	}
}

// SwapFusionMonMoves intercambia los movimientos exclusivos de Kyurem al fusionar (fusing=true) o desfusionar (fusing=false)
// (PBH: SwapFusionMonMoves en src/party_menu.c:6331-6359).
func SwapFusionMonMoves(mon *entity.Pokemon, table []model.MoveSwapPair, fusing bool, snap *catalog.CatalogSnapshot) {
	if mon == nil || len(table) == 0 {
		return
	}
	oldIdx, newIdx := 1, 0
	if fusing {
		oldIdx, newIdx = 0, 1
	}
	for i := 0; i < constants.MaxMonMoves; i++ {
		mv := mon.Box.Moves[i]
		for _, pair := range table {
			if mv == pair[oldIdx] {
				newMove := pair[newIdx]
				mon.Box.Moves[i] = newMove
				if snap != nil {
					mon.Box.PP[i] = snap.GetMovePP(newMove)
				}
			}
		}
	}
}

// FusionResult describe el resultado autoritativo de fusionar o desfusionar Pokémon (Kyurem/Necrozma/Calyrex).
type FusionResult struct {
	Success       bool
	ResultSpecies constants.SpeciesID
	ResultSlot    uint8
	MoveToLearn   constants.Move // movimiento de fusión (o MoveConfusion si quedó sin movimientos)
	RestoredSlot  int            // índice del segundo Pokémon restaurado al desfusionar (-1 si no aplica)
	PartyWasFull  bool
}

// FuseMons fusiona party.Mons[firstSlot] y party.Mons[secondSlot] usando item, guardando el segundo en storage.Fusions
// (PBH: ItemUseCB_Fusion + Task_TryItemUseFusionChange FUSE_MON en src/party_menu.c:6361-6585).
func FuseMons(party *Party, storage *PokemonStorage, firstSlot, secondSlot uint8, item constants.Item, ctx ItemUseContext) FusionResult {
	if party == nil || storage == nil || ctx.Snap == nil ||
		firstSlot >= constants.PartySize || secondSlot >= constants.PartySize || firstSlot == secondSlot {
		return FusionResult{}
	}
	sp1 := party.Mons[firstSlot].Box.EffectiveSpecies()
	sp2 := party.Mons[secondSlot].Box.EffectiveSpecies()
	fusions := ctx.Snap.Fusions[sp1]
	for _, f := range fusions {
		if uint8(f.FusionStorageIndex) == constants.FusionTerminator {
			break
		}
		if int(f.FusionStorageIndex) >= MaxFusionStorage {
			continue
		}
		if storage.Fusions[f.FusionStorageIndex].Level != 0 {
			continue
		}
		if f.ItemID == item && f.TargetSpecies1 == sp1 && f.TargetSpecies2 == sp2 {
			storage.Fusions[f.FusionStorageIndex] = party.Mons[secondSlot]
			entity.ZeroMonData(&party.Mons[secondSlot])

			mon := &party.Mons[firstSlot]
			mon.Box.SetSpecies(f.FusingIntoMon)
			entity.CalculateMonStats(mon, ctx.Snap, ctx.BattleCfg)
			party.CompactSlots()
			party.CalculateCount()

			newSlot := firstSlot
			if firstSlot > secondSlot {
				newSlot--
			}
			mon = &party.Mons[newSlot]

			switch f.ExtraMoveHandling {
			case model.SwapExtraMovesKyuremWhite:
				SwapFusionMonMoves(mon, ctx.Snap.KyuremWhiteSwapMoveTable, true, ctx.Snap)
			case model.SwapExtraMovesKyuremBlack:
				SwapFusionMonMoves(mon, ctx.Snap.KyuremBlackSwapMoveTable, true, ctx.Snap)
			}

			return FusionResult{
				Success:       true,
				ResultSpecies: f.FusingIntoMon,
				ResultSlot:    newSlot,
				MoveToLearn:   f.FusionMove,
				RestoredSlot:  -1,
			}
		}
	}
	return FusionResult{}
}

// UnfuseMon desfusiona party.Mons[fusedSlot] usando item, restaurando el segundo Pokémon desde storage.Fusions
// (PBH: ItemUseCB_Fusion + Task_TryItemUseFusionChange UNFUSE_MON en src/party_menu.c:6361-6545).
func UnfuseMon(party *Party, storage *PokemonStorage, fusedSlot uint8, item constants.Item, ctx ItemUseContext) FusionResult {
	if party == nil || storage == nil || ctx.Snap == nil || fusedSlot >= constants.PartySize {
		return FusionResult{}
	}
	if party.CalculateCount() >= constants.PartySize {
		return FusionResult{PartyWasFull: true, RestoredSlot: -1}
	}
	species := party.Mons[fusedSlot].Box.EffectiveSpecies()
	fusions := ctx.Snap.Fusions[species]
	for _, f := range fusions {
		if uint8(f.FusionStorageIndex) == constants.FusionTerminator {
			break
		}
		if int(f.FusionStorageIndex) >= MaxFusionStorage {
			continue
		}
		stored := &storage.Fusions[f.FusionStorageIndex]
		if stored.Level == 0 {
			continue
		}
		if f.ItemID == item && stored.Box.EffectiveSpecies() == f.TargetSpecies2 {
			freeSlot := party.CalculateCount()
			party.Mons[freeSlot] = *stored
			entity.ZeroMonData(stored)

			mon := &party.Mons[fusedSlot]
			mon.Box.SetSpecies(f.TargetSpecies1)
			entity.CalculateMonStats(mon, ctx.Snap, ctx.BattleCfg)
			party.CompactSlots()
			party.CalculateCount()

			moveToLearn := constants.MoveNone
			switch f.ExtraMoveHandling {
			case model.SwapExtraMovesKyuremWhite:
				SwapFusionMonMoves(mon, ctx.Snap.KyuremWhiteSwapMoveTable, false, ctx.Snap)
			case model.SwapExtraMovesKyuremBlack:
				SwapFusionMonMoves(mon, ctx.Snap.KyuremBlackSwapMoveTable, false, ctx.Snap)
			case model.ForgetExtraMoves:
				DeleteInvalidFusionMoves(mon, f.TargetSpecies1, ctx.Snap)
				if !DoesMonHaveAnyMoves(mon) {
					moveToLearn = constants.MoveConfusion
				}
			}

			return FusionResult{
				Success:       true,
				ResultSpecies: f.TargetSpecies1,
				ResultSlot:    fusedSlot,
				MoveToLearn:   moveToLearn,
				RestoredSlot:  int(freeSlot),
			}
		}
	}
	return FusionResult{RestoredSlot: -1}
}

// --- Amortiguador / Batido fuera de combate (PBH: src/fldeff_softboiled.c:18-75) ---

// CanUseSoftboiled indica si mon tiene estrictamente más de MaxHP / 5 PS para compartir salud
// (PBH: SetUpFieldMove_SoftBoiled en src/fldeff_softboiled.c:18-30).
func CanUseSoftboiled(mon *entity.Pokemon) bool {
	if mon == nil {
		return false
	}
	return mon.HP > (mon.MaxHP / 5)
}

// UseSoftboiledOrMilkDrink transfiere MaxHP(user) / 5 PS del usuario al receptor dentro del equipo
// (PBH: Task_TryUseSoftboiledOnPartyMon + Task_SoftboiledRestoreHealth en src/fldeff_softboiled.c:42-75).
func UseSoftboiledOrMilkDrink(party *Party, userSlot, recipientSlot uint8) (bool, uint16) {
	if party == nil || userSlot >= constants.PartySize || recipientSlot >= constants.PartySize || userSlot == recipientSlot {
		return false, 0
	}
	user := &party.Mons[userSlot]
	recipient := &party.Mons[recipientSlot]
	if !CanUseSoftboiled(user) {
		return false, 0
	}
	if recipient.HP == 0 || recipient.HP >= recipient.MaxHP {
		return false, 0
	}
	transfer := user.MaxHP / 5
	if transfer == 0 {
		return false, 0
	}
	user.SetHP(user.HP - transfer)
	restored := transfer
	if recipient.HP+transfer > recipient.MaxHP {
		restored = recipient.MaxHP - recipient.HP
		recipient.SetHP(recipient.MaxHP)
	} else {
		recipient.SetHP(recipient.HP + transfer)
	}
	return true, restored
}

// --- Objetos equipados en equipo y cambio de forma ---

// TryItemHoldFormChange aplica FORM_CHANGE_ITEM_HOLD sobre mon (PBH: TryItemHoldFormChange en src/party_menu.c:6834-6844).
func TryItemHoldFormChange(mon *entity.Pokemon, snap *catalog.CatalogSnapshot, battleCfg config.BattleConfig, env entity.FormChangeEnv) bool {
	if mon == nil {
		return false
	}
	return entity.TryFormChange(mon, snap, battleCfg, constants.FormChangeItemHold, constants.ItemNone, 0, constants.SpeciesNone, env)
}

// MoveHeldItemBetweenPartyMons intercambia los objetos equipados de dos Pokémon del equipo,
// rechazando huevos, autoswap y Cartas, y aplicando TryItemHoldFormChange a ambos
// (PBH: Task_MoveItem en src/party_menu.c:8083-8105).
func MoveHeldItemBetweenPartyMons(
	party *Party,
	slot1, slot2 uint8,
	snap *catalog.CatalogSnapshot,
	battleCfg config.BattleConfig,
	env entity.FormChangeEnv,
) bool {
	if party == nil || slot1 >= constants.PartySize || slot2 >= constants.PartySize || slot1 == slot2 {
		return false
	}
	m1 := &party.Mons[slot1]
	m2 := &party.Mons[slot2]
	if m1.Box.IsEggOrBadEgg() || m2.Box.IsEggOrBadEgg() {
		return false
	}
	if entity.MonHasMail(m1) || entity.MonHasMail(m2) {
		return false
	}
	m1.Box.HeldItem, m2.Box.HeldItem = m2.Box.HeldItem, m1.Box.HeldItem
	TryItemHoldFormChange(m1, snap, battleCfg, env)
	TryItemHoldFormChange(m2, snap, battleCfg, env)
	return true
}

// DoesSelectedMonKnowHM indica si party.Mons[slot] conoce alguna MO cuando B_CATCH_SWAP_CHECK_HMS está activo
// (PBH: DoesSelectedMonKnowHM en src/party_menu.c:1580-1591).
func DoesSelectedMonKnowHM(party *Party, slot uint8, battleCfg config.BattleConfig) bool {
	if !battleCfg.CatchSwapCheckHMs || party == nil || slot >= constants.PartySize {
		return false
	}
	for i := 0; i < constants.MaxMonMoves; i++ {
		if entity.IsMoveHM(party.Mons[slot].Box.Moves[i]) {
			return true
		}
	}
	return false
}

// --- Orden compacto por nibbles del equipo en combate (PBH: gBattlePartyCurrentOrder en src/party_menu.c:7619-7690) ---

// BattlePartyOrder codifica los 6 índices del equipo en 3 bytes (2 nibbles por byte; PBH: gBattlePartyCurrentOrder[PARTY_SIZE / 2]).
type BattlePartyOrder [constants.PartySize / 2]uint8

// DefaultBattlePartyOrder devuelve el orden identidad {0x01, 0x23, 0x45}.
func DefaultBattlePartyOrder() BattlePartyOrder {
	return BattlePartyOrder{0x01, 0x23, 0x45}
}

// GetPartyIDFromBattleSlot devuelve el índice de equipo en el slot de combate (PBH: GetPartyIdFromBattleSlot).
func (o *BattlePartyOrder) GetPartyIDFromBattleSlot(slot uint8) uint8 {
	if o == nil || slot >= constants.PartySize {
		return 0
	}
	if slot&1 != 0 {
		return o[slot/2] & 0xF
	}
	return o[slot/2] >> 4
}

// SetPartyIDAtBattleSlot escribe setVal en el nibble del slot de combate (PBH: SetPartyIdAtBattleSlot).
func (o *BattlePartyOrder) SetPartyIDAtBattleSlot(slot, setVal uint8) {
	if o == nil || slot >= constants.PartySize {
		return
	}
	if slot&1 != 0 {
		o[slot/2] = (o[slot/2] & 0xF0) | (setVal & 0xF)
	} else {
		o[slot/2] = (o[slot/2] & 0x0F) | ((setVal & 0xF) << 4)
	}
}

// SwitchPartyMonSlots intercambia los dos slots de combate (PBH: SwitchPartyMonSlots).
func (o *BattlePartyOrder) SwitchPartyMonSlots(slot1, slot2 uint8) {
	if o == nil || slot1 >= constants.PartySize || slot2 >= constants.PartySize {
		return
	}
	id1 := o.GetPartyIDFromBattleSlot(slot1)
	o.SetPartyIDAtBattleSlot(slot1, o.GetPartyIDFromBattleSlot(slot2))
	o.SetPartyIDAtBattleSlot(slot2, id1)
}

// GetPartyIDFromBattlePartyID busca la posición de battlePartyID dentro del orden comprimido (PBH: GetPartyIdFromBattlePartyId).
func (o *BattlePartyOrder) GetPartyIDFromBattlePartyID(battlePartyID uint8) uint8 {
	if o == nil {
		return 0
	}
	for i, j := uint8(0), uint8(0); int(i) < len(o); i, j = i+1, j+1 {
		if (o[i] >> 4) != battlePartyID {
			j++
			if (o[i] & 0xF) == battlePartyID {
				return j
			}
		} else {
			return j
		}
	}
	return 0
}

// UpdatePartyToBattleOrder reordena party del orden de campo al orden de combate (PBH: UpdatePartyToBattleOrder).
func (o *BattlePartyOrder) UpdatePartyToBattleOrder(party *Party) {
	if o == nil || party == nil {
		return
	}
	orig := party.Mons
	for i := uint8(0); i < constants.PartySize; i++ {
		dst := o.GetPartyIDFromBattlePartyID(i)
		if dst < constants.PartySize {
			party.Mons[dst] = orig[i]
		}
	}
}

// UpdatePartyToFieldOrder restaura party del orden de combate al orden de campo (PBH: UpdatePartyToFieldOrder).
func (o *BattlePartyOrder) UpdatePartyToFieldOrder(party *Party) {
	if o == nil || party == nil {
		return
	}
	orig := party.Mons
	for i := uint8(0); i < constants.PartySize; i++ {
		dst := o.GetPartyIDFromBattleSlot(i)
		if dst < constants.PartySize {
			party.Mons[dst] = orig[i]
		}
	}
}
