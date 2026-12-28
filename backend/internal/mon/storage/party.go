// PBH Ref: include/party_menu.h, src/party_menu.c, src/pokemon.c (PokemonUseItemEffects, HealStatusConditions,
// GiveCapturedMonToPlayer, GiveScriptedMonToPlayer, GetMonsStateToDoubles), src/egg_hatch.c (CountPartyAliveNonEggMons)
// Nota de portado ([mixto-grafico]): la interfaz visual del menú de equipo (sprites de barras de PS, iconos,
// cursores, ventanas de confirmación y transiciones de pantalla GBA) pertenece al cliente y se descarta;
// aquí se porta la gestión autoritativa del equipo, dolencias, objetos de medicina/cápsulas/mentas y Quita-Movimientos.
package storage

import (
	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
	"github.com/F4nk1/pokemno/backend/internal/mon/growth"
)

// Party representa el equipo activo de hasta 6 Pokémon (PBH: gPlayerParty / gPlayerPartyCount).
type Party struct {
	Mons  [constants.PartySize]entity.Pokemon
	Count uint8
}

// Zero limpia todos los slots del equipo y pone Count = 0 (PBH: ZeroPlayerPartyMons).
func (p *Party) Zero() {
	if p == nil {
		return
	}
	for i := 0; i < constants.PartySize; i++ {
		entity.ZeroMonData(&p.Mons[i])
	}
	p.Count = 0
}

// CalculateCount recalcula y actualiza Count contando slots contiguos con especie != SpeciesNone (PBH: CalculatePartyCount).
func (p *Party) CalculateCount() uint8 {
	if p == nil {
		return 0
	}
	var count uint8
	for int(count) < constants.PartySize && p.Mons[count].Box.EffectiveSpecies() != constants.SpeciesNone {
		count++
	}
	p.Count = count
	return count
}

// CountMons cuenta todos los slots del equipo con especie != SpeciesNone (PBH: CountPartyMons).
func (p *Party) CountMons() uint8 {
	if p == nil {
		return 0
	}
	var count uint8
	for i := 0; i < constants.PartySize; i++ {
		if p.Mons[i].Box.EffectiveSpecies() != constants.SpeciesNone {
			count++
		}
	}
	return count
}

// CountNonEggMons cuenta los Pokémon del equipo que no son huevos (PBH: CountPartyNonEggMons).
func (p *Party) CountNonEggMons() uint32 {
	if p == nil {
		return 0
	}
	var count uint32
	for i := 0; i < constants.PartySize; i++ {
		if p.Mons[i].Box.EffectiveSpecies() != constants.SpeciesNone && !p.Mons[i].Box.IsEggOrBadEgg() {
			count++
		}
	}
	return count
}

// CountAliveNonEggMonsExcept cuenta los Pokémon vivos no-huevo excluyendo slotToIgnore (PBH: CountPartyAliveNonEggMonsExcept).
func (p *Party) CountAliveNonEggMonsExcept(slotToIgnore uint8) uint8 {
	if p == nil {
		return 0
	}
	var count uint8
	for i := uint8(0); i < constants.PartySize; i++ {
		if i != slotToIgnore &&
			p.Mons[i].Box.EffectiveSpecies() != constants.SpeciesNone &&
			!p.Mons[i].Box.IsEggOrBadEgg() &&
			p.Mons[i].HP != 0 {
			count++
		}
	}
	return count
}

// CountPartyAndStorageAliveNonEggMons devuelve el total de Pokémon vivos no-huevo en equipo + no-huevo en PC
// (PBH: CountPartyAliveNonEggMons en src/egg_hatch.c).
func CountPartyAndStorageAliveNonEggMons(party *Party, storage *PokemonStorage) uint32 {
	var total uint32
	if storage != nil {
		total += storage.CountStorageNonEggMons()
	}
	if party != nil {
		total += uint32(party.CountAliveNonEggMonsExcept(constants.PartySize))
	}
	return total
}

// CompactSlots compacta los slots no vacíos hacia el inicio del equipo, limpia el resto
// y devuelve el primer índice vacío encontrado antes de compactar, o -1 si no había huecos (PBH: CompactPartySlots).
func (p *Party) CompactSlots() int16 {
	if p == nil {
		return -1
	}
	retVal := int16(-1)
	last := 0
	for i := 0; i < constants.PartySize; i++ {
		if p.Mons[i].Box.EffectiveSpecies() != constants.SpeciesNone {
			if i != last {
				p.Mons[last] = p.Mons[i]
			}
			last++
		} else if retVal == -1 {
			retVal = int16(i)
		}
	}
	for i := last; i < constants.PartySize; i++ {
		entity.ZeroMonData(&p.Mons[i])
	}
	p.Count = uint8(last)
	return retVal
}

// SwapSlots intercambia dos slots válidos del equipo.
func (p *Party) SwapSlots(slotA, slotB uint8) bool {
	if p == nil || slotA >= constants.PartySize || slotB >= constants.PartySize {
		return false
	}
	p.Mons[slotA], p.Mons[slotB] = p.Mons[slotB], p.Mons[slotA]
	return true
}

// IsPartyAndStorageFull indica si tanto el equipo como todas las cajas del PC están llenos
// (PBH: IsPlayerPartyAndPokemonStorageFull).
func IsPartyAndStorageFull(party *Party, storage *PokemonStorage) bool {
	if party != nil {
		for i := 0; i < constants.PartySize; i++ {
			if party.Mons[i].Box.EffectiveSpecies() == constants.SpeciesNone {
				return false
			}
		}
	}
	return storage == nil || storage.IsFull()
}

// GiveCapturedMonToPlayer asigna OT del jugador y coloca el Pokémon en el equipo o en el PC si el equipo está lleno
// (PBH: GiveCapturedMonToPlayer).
func GiveCapturedMonToPlayer(
	party *Party,
	storage *PokemonStorage,
	mon *entity.Pokemon,
	playerOTID uint32,
	playerName string,
	playerGender constants.Gender,
	startBox uint8,
	snap *catalog.CatalogSnapshot,
) (constants.MonGiveResult, uint8, uint8) {
	if mon == nil {
		return constants.MonCantGive, 0, 0
	}
	mon.Box.OTName = playerName
	mon.Box.OTGender = playerGender
	mon.Box.OTID = playerOTID

	if party != nil {
		for i := uint8(0); i < constants.PartySize; i++ {
			if party.Mons[i].Box.EffectiveSpecies() == constants.SpeciesNone {
				party.Mons[i] = *mon
				party.Count = i + 1
				return constants.MonGivenToParty, 0, i
			}
		}
	}
	if storage != nil {
		return storage.CopyMonToPC(mon, startBox, snap)
	}
	return constants.MonCantGive, 0, 0
}

// GetMonsStateToDoubles evalúa si el jugador tiene al menos 2 Pokémon utilizables para combate doble (PBH: GetMonsStateToDoubles).
func (p *Party) GetMonsStateToDoubles(doubleApproachWithOneMon bool) constants.PlayerUsableMonsStatus {
	if p == nil {
		return constants.PlayerHasOneUsableMon
	}
	p.CalculateCount()
	if doubleApproachWithOneMon {
		return constants.PlayerHasTwoUsableMons
	}
	if p.Count == 1 {
		return constants.PlayerHasOneMon
	}
	alive := 0
	for i := uint8(0); i < p.Count; i++ {
		sp := p.Mons[i].Box.SpeciesOrEgg()
		if sp != constants.SpeciesEgg && sp != constants.SpeciesNone && p.Mons[i].HP != 0 {
			alive++
		}
	}
	if alive > 1 {
		return constants.PlayerHasTwoUsableMons
	}
	return constants.PlayerHasOneUsableMon
}

// GetMonsStateToDoubles2 evalúa los Pokémon vivos ignorando Count contiguo (PBH: GetMonsStateToDoubles_2).
func (p *Party) GetMonsStateToDoubles2(doubleApproachWithOneMon, hasFollowerPartner bool) constants.PlayerUsableMonsStatus {
	if p == nil {
		return constants.PlayerHasOneUsableMon
	}
	if doubleApproachWithOneMon || hasFollowerPartner {
		return constants.PlayerHasTwoUsableMons
	}
	alive := 0
	for i := 0; i < constants.PartySize; i++ {
		sp := p.Mons[i].Box.SpeciesOrEgg()
		if sp != constants.SpeciesEgg && sp != constants.SpeciesNone && p.Mons[i].HP != 0 {
			alive++
		}
	}
	if alive == 1 {
		return constants.PlayerHasOneMon
	}
	if alive > 1 {
		return constants.PlayerHasTwoUsableMons
	}
	return constants.PlayerHasOneUsableMon
}

// --- Dolencias (Ailments) ---

// GetAilmentFromStatus mapea un Status1 a su PartyAilment resumido (PBH: GetAilmentFromStatus).
func GetAilmentFromStatus(status constants.Status1) constants.PartyAilment {
	if status&constants.Status1PsnAny != 0 {
		return constants.AilmentPSN
	}
	if status&constants.Status1Paralysis != 0 {
		return constants.AilmentPRZ
	}
	if status&constants.Status1Sleep != 0 {
		return constants.AilmentSLP
	}
	if status&constants.Status1Freeze != 0 {
		return constants.AilmentFRZ
	}
	if status&constants.Status1Burn != 0 {
		return constants.AilmentBRN
	}
	if status&constants.Status1Frostbite != 0 {
		return constants.AilmentFRB
	}
	return constants.AilmentNone
}

// GetMonAilment determina la dolencia prioritaria mostrada para un Pokémon (PBH: GetMonAilment).
func GetMonAilment(mon *entity.Pokemon, pokerusCfg config.PokerusConfig, pokerusOverrides *config.GenChanges) constants.PartyAilment {
	if mon == nil {
		return constants.AilmentNone
	}
	if mon.HP == 0 {
		return constants.AilmentFNT
	}
	if ailment := GetAilmentFromStatus(mon.Status); ailment != constants.AilmentNone {
		return ailment
	}
	if entity.ShouldPokemonShowActivePokerus(mon, pokerusCfg, pokerusOverrides) {
		return constants.AilmentPKRS
	}
	return constants.AilmentNone
}

// --- Identificación y aplicación de objetos sobre Pokémon ---

// ItemIdToBattleMoveID devuelve el movimiento de MT/MO asociado a item, o MoveNone si no pertenece al bolsillo TM/HM
// (PBH: ItemIdToBattleMoveId).
func ItemIdToBattleMoveID(item constants.Item, snap *catalog.CatalogSnapshot) constants.Move {
	if snap != nil && snap.Items[item].Pocket != constants.PocketTMHM {
		return constants.MoveNone
	}
	if item >= constants.ItemTM01 && item < constants.ItemTM01+constants.Item(constants.NumTMs) {
		tms := constants.TMMoves()
		return tms[item-constants.ItemTM01]
	}
	if item >= constants.ItemHM01 && item < constants.ItemHM01+constants.Item(constants.NumHMs) {
		hms := constants.HMMoves()
		return hms[item-constants.ItemHM01]
	}
	return constants.MoveNone
}

// GetItemEffectType clasifica un vector de efecto de objeto de PBH (11 bytes) en su ItemEffectType (PBH: GetItemEffectType).
func GetItemEffectType(itemEffect []uint8) constants.ItemEffectType {
	if len(itemEffect) < constants.ItemEffectArgStart {
		return constants.ItemEffectNone
	}

	if (itemEffect[0]&uint8(constants.Item0DireHit)) != 0 || itemEffect[1] != 0 || (itemEffect[3]&uint8(constants.Item3GuardSpec)) != 0 {
		return constants.ItemEffectXItem
	}
	if (itemEffect[0] & uint8(constants.Item0SacredAsh)) != 0 {
		return constants.ItemEffectSacredAsh
	}
	if (itemEffect[3] & uint8(constants.Item3LevelUp)) != 0 {
		return constants.ItemEffectRaiseLevel
	}

	statusCure := constants.ItemEffectField3(itemEffect[3]) & constants.Item3StatusAll
	if statusCure != 0 || (itemEffect[0]>>7) != 0 {
		switch {
		case statusCure == constants.Item3Sleep:
			return constants.ItemEffectCureSleep
		case statusCure == constants.Item3Poison:
			return constants.ItemEffectCurePoison
		case statusCure == constants.Item3Burn:
			return constants.ItemEffectCureBurn
		case statusCure == constants.Item3Freeze:
			return constants.ItemEffectCureFreezeFrostbite
		case statusCure == constants.Item3Paralysis:
			return constants.ItemEffectCureParalysis
		case statusCure == constants.Item3Confusion:
			return constants.ItemEffectCureConfusion
		case (itemEffect[0]>>7) != 0 && statusCure == 0:
			return constants.ItemEffectCureInfatuation
		default:
			return constants.ItemEffectCureAllStatus
		}
	}

	f4 := constants.ItemEffectField4(itemEffect[4])
	f5 := constants.ItemEffectField5(itemEffect[5])
	switch {
	case f4&(constants.Item4Revive|constants.Item4HealHP) != 0:
		return constants.ItemEffectHealHP
	case f4&constants.Item4EVAtk != 0:
		return constants.ItemEffectAtkEV
	case f4&constants.Item4EVHP != 0:
		return constants.ItemEffectHPEV
	case f5&constants.Item5EVSpAtk != 0:
		return constants.ItemEffectSpAtkEV
	case f5&constants.Item5EVSpDef != 0:
		return constants.ItemEffectSpDefEV
	case f5&constants.Item5EVSpeed != 0:
		return constants.ItemEffectSpeedEV
	case f5&constants.Item5EVDef != 0:
		return constants.ItemEffectDefEV
	case f4&constants.Item4EvoStone != 0:
		return constants.ItemEffectEvoStone
	case f4&constants.Item4PPUp != 0:
		return constants.ItemEffectPPUp
	case f5&constants.Item5PPMax != 0:
		return constants.ItemEffectPPMax
	case f4&(constants.Item4HealPP|constants.Item4HealPPOne) != 0:
		return constants.ItemEffectHealPP
	default:
		return constants.ItemEffectNone
	}
}

// HealStatusConditions elimina los bits de estado indicados por healMask.
// Devuelve true si NO tuvo efecto (ningún bit coincidía) y false si curó algún estado,
// replicando la convención de retorno de src/pokemon.c:HealStatusConditions.
func HealStatusConditions(mon *entity.Pokemon, healMask constants.Status1) bool {
	if mon == nil {
		return true
	}
	if mon.Status&healMask != 0 {
		mon.SetStatus(mon.Status &^ healMask)
		return false
	}
	return true
}

// ItemUseContext agrupa configuración y contexto de aplicación de objetos de medicina/crecimiento.
type ItemUseContext struct {
	RNG                  *rng.RNG
	Snap                 *catalog.CatalogSnapshot
	PokeCfg              config.PokemonConfig
	ItemCfg              config.ItemConfig
	CapsCfg              config.CapsConfig
	BattleCfg            config.BattleConfig
	CurrentMapSec        uint8
	SkipFriendshipChange bool
	EnigmaHoldEffect     constants.HoldEffect
	FlagGet              func(constants.FlagID) bool
	VarGet               func(constants.VarID) uint16
	RemoveBagItem        func(item constants.Item, count uint16) bool
	EvoCtx               entity.EvolutionContext
	FormEnv              entity.FormChangeEnv
}

// ItemEffectResult describe el resultado de aplicar PokemonUseItemEffects.
type ItemEffectResult struct {
	NoEffect         bool // true si el objeto no tuvo efecto (equivale al retorno TRUE de PBH)
	DidLevelUp       bool
	LevelUpHP        int32
	EvoTargetSpecies constants.SpeciesID // distinto de SpeciesNone si se disparó piedra evolutiva
	CanStopEvo       bool
}

var itemEffectEVStats = [6]constants.Stat{
	constants.StatHP,
	constants.StatAtk,
	constants.StatDef,
	constants.StatSpeed,
	constants.StatSpDef,
	constants.StatSpAtk,
}

// PokemonUseItemEffects aplica un objeto basado en tabla de efectos (medicinas, vitaminas, bayas EV,
// Caramelos Raros/EXP, Más PP/PP Máx., curación de estado y piedras evolutivas; PBH: PokemonUseItemEffects).
func PokemonUseItemEffects(
	mon *entity.Pokemon,
	item constants.Item,
	itemEffect []uint8,
	moveIndex uint8,
	ctx ItemUseContext,
) ItemEffectResult {
	res := ItemEffectResult{NoEffect: true, CanStopEvo: true}
	if mon == nil || len(itemEffect) < constants.ItemEffectArgStart {
		return res
	}

	var maxAllowedEVs uint32 = constants.MaxTotalEVs
	if ctx.CapsCfg.EVItemsCap {
		maxAllowedEVs = growth.GetCurrentEVCap(ctx.CapsCfg, ctx.FlagGet, ctx.VarGet)
	}

	heldItem := mon.Box.HeldItem
	var holdEffect constants.HoldEffect
	if heldItem == constants.ItemEnigmaBerryEReader {
		holdEffect = ctx.EnigmaHoldEffect
	} else if ctx.Snap != nil {
		holdEffect = ctx.Snap.Items[heldItem].HoldEffect
	}

	isVitamin := len(itemEffect) > 10 && (itemEffect[10]&uint8(constants.Item10IsVitamin)) != 0
	isLevelUpItem := (itemEffect[3] & uint8(constants.Item3LevelUp)) != 0
	levelBefore := mon.Level
	paramIdx := constants.ItemEffectArgStart
	friendshipOnly := false
	var friendshipChange int8

	readParam := func() uint8 {
		if paramIdx < len(itemEffect) {
			v := itemEffect[paramIdx]
			paramIdx++
			return v
		}
		paramIdx++
		return 0
	}

	updateFriendship := func(delta int8) {
		if (!res.NoEffect || friendshipOnly) && !ctx.SkipFriendshipChange && friendshipChange == 0 {
			friendshipChange = delta
			f := int32(mon.Box.Friendship)
			f += entity.CalculateFriendshipBonuses(mon, int32(friendshipChange), holdEffect, ctx.CurrentMapSec)
			if f < 0 {
				f = 0
			}
			if f > constants.MaxFriendship {
				f = constants.MaxFriendship
			}
			mon.Box.Friendship = uint8(f)
			res.NoEffect = false
		}
	}

	applyEVDelta := func(stat constants.Stat) bool {
		evCount := uint32(entity.GetMonEVCount(mon))
		evChange := int8(readParam())
		cur := int32(mon.Box.EVs[stat])

		if evChange > 0 {
			if evCount >= maxAllowedEVs {
				return false
			}
			evCap := int32(constants.MaxPerStatEVs(ctx.PokeCfg.EVCap))
			if isVitamin {
				evCap = int32(constants.EVItemRaiseLimit(ctx.ItemCfg.VitaminEVCap, ctx.PokeCfg.EVCap))
			}
			if cur >= evCap {
				return false
			}
			gain := int32(evChange)
			if cur+gain > evCap {
				gain = evCap - cur
			}
			if evCount+uint32(gain) > maxAllowedEVs {
				gain = int32(maxAllowedEVs - evCount)
			}
			if gain <= 0 {
				return false
			}
			cur += gain
		} else if evChange < 0 {
			if cur == 0 {
				friendshipOnly = true
				return true
			}
			cur += int32(evChange)
			if ctx.ItemCfg.BerryEVJump == constants.Gen4 && cur > 100 {
				cur = 100
			}
			if cur < 0 {
				cur = 0
			}
		} else {
			if cur == 0 {
				return true
			}
			cur = 0
		}

		mon.Box.EVs[stat] = uint8(cur)
		res.LevelUpHP = entity.CalculateMonStats(mon, ctx.Snap, ctx.BattleCfg)
		res.NoEffect = false
		return true
	}

	// Byte 3: Rare Candy / EXP Candy + curación de estados
	if isLevelUpItem && mon.Level != constants.MaxLevel {
		var param uint8
		if ctx.Snap != nil {
			param = ctx.Snap.Items[item].HoldEffectParam
		}
		species := mon.Box.EffectiveSpecies()
		var newExp uint32
		if param == 0 {
			// Caramelo Raro
			nextLvl := mon.Level + 1
			if ctx.CapsCfg.RareCandyCap && ctx.CapsCfg.ExpCapType == config.ExpCapHard {
				lvlCap := growth.GetCurrentLevelCap(ctx.CapsCfg, ctx.FlagGet, ctx.VarGet)
				if uint32(mon.Level) >= lvlCap {
					nextLvl = mon.Level
				}
			}
			if nextLvl > mon.Level && ctx.Snap != nil {
				rate := ctx.Snap.Species[species].GrowthRate
				if tbl, ok := ctx.Snap.ExperienceTables[rate]; ok {
					newExp = tbl[nextLvl]
				}
			}
		} else if expTable := entity.ExpCandyExperienceTable(); int(param-1) < len(expTable) {
			newExp = expTable[param-1] + mon.Box.Experience
			if ctx.Snap != nil {
				rate := ctx.Snap.Species[species].GrowthRate
				if tbl, ok := ctx.Snap.ExperienceTables[rate]; ok {
					capLvl := uint32(constants.MaxLevel)
					if ctx.CapsCfg.RareCandyCap && ctx.CapsCfg.ExpCapType == config.ExpCapHard {
						capLvl = growth.GetCurrentLevelCap(ctx.CapsCfg, ctx.FlagGet, ctx.VarGet)
						if capLvl > constants.MaxLevel {
							capLvl = constants.MaxLevel
						}
					}
					if newExp > tbl[capLvl] {
						newExp = tbl[capLvl]
					}
				}
			}
		}

		if newExp != 0 {
			mon.Box.Experience = newExp
			res.LevelUpHP = entity.CalculateMonStats(mon, ctx.Snap, ctx.BattleCfg)
			if mon.Level > levelBefore {
				res.DidLevelUp = true
			}
			res.NoEffect = false
		}
	}

	f3 := constants.ItemEffectField3(itemEffect[3])
	if f3&constants.Item3Sleep != 0 && !HealStatusConditions(mon, constants.Status1Sleep) {
		res.NoEffect = false
	}
	if f3&constants.Item3Poison != 0 && !HealStatusConditions(mon, constants.Status1PsnAny|constants.Status1ToxicCounter) {
		res.NoEffect = false
	}
	if f3&constants.Item3Burn != 0 && !HealStatusConditions(mon, constants.Status1Burn) {
		res.NoEffect = false
	}
	if f3&constants.Item3Freeze != 0 && !HealStatusConditions(mon, constants.Status1IcyAny) {
		res.NoEffect = false
	}
	if f3&constants.Item3Paralysis != 0 && !HealStatusConditions(mon, constants.Status1Paralysis) {
		res.NoEffect = false
	}

	// Byte 4: PP Up, EV HP/Atk, Heal HP/Revive, Heal PP, Evo Stone
	effectFlags := itemEffect[4]
	if effectFlags&uint8(constants.Item4PPUp) != 0 {
		effectFlags &^= uint8(constants.Item4PPUp)
		if moveIndex < constants.MaxMonMoves {
			ppUpGetMask := entity.PPUpGetMask()
			ppUpAddValues := entity.PPUpAddValues()
			ppBonuses := mon.Box.PPBonuses
			ups := (ppBonuses & ppUpGetMask[moveIndex]) >> (moveIndex * 2)
			currMaxPP := entity.CalculatePPWithBonus(ctx.Snap, mon.Box.Moves[moveIndex], ppBonuses, moveIndex)
			if ups <= 2 && currMaxPP > 4 {
				newBonuses := ppBonuses + ppUpAddValues[moveIndex]
				mon.Box.PPBonuses = newBonuses
				diff := entity.CalculatePPWithBonus(ctx.Snap, mon.Box.Moves[moveIndex], newBonuses, moveIndex) - currMaxPP
				mon.Box.PP[moveIndex] += diff
				res.NoEffect = false
			}
		}
	}

	for bit := 0; effectFlags != 0; bit++ {
		if effectFlags&1 != 0 {
			switch bit {
			case 0, 1: // Item4EVHP, Item4EVAtk
				if !applyEVDelta(itemEffectEVStats[bit]) {
					res.NoEffect = true
					return res
				}

			case 2: // Item4HealHP
				isRevive := (effectFlags & uint8(constants.Item4Revive>>2)) != 0
				amountCode := readParam()
				if isLevelUpItem && !res.DidLevelUp && isRevive {
					break
				}
				if (isRevive && mon.HP != 0) || (!isRevive && mon.HP == 0) {
					break
				}
				var heal uint32
				switch amountCode {
				case constants.Item6HealHPFull:
					heal = uint32(mon.MaxHP - mon.HP)
				case constants.Item6HealHPHalf:
					heal = uint32(mon.MaxHP / 2)
					if heal == 0 {
						heal = 1
					}
				case constants.Item6HealHPLvlUp:
					if res.LevelUpHP > 0 {
						heal = uint32(res.LevelUpHP)
					}
				case constants.Item6HealHPQuarter:
					heal = uint32(mon.MaxHP / 4)
					if heal == 0 {
						heal = 1
					}
				default:
					heal = uint32(amountCode)
				}
				if mon.MaxHP != mon.HP {
					nextHP := uint32(mon.HP) + heal
					if nextHP > uint32(mon.MaxHP) {
						nextHP = uint32(mon.MaxHP)
					}
					mon.SetHP(uint16(nextHP))
					res.NoEffect = false
				}
				effectFlags &^= uint8(constants.Item4Revive >> 2)

			case 3: // Item4HealPP
				healOne := (effectFlags & uint8(constants.Item4HealPPOne>>3)) != 0
				amount := readParam()
				if !healOne {
					for m := uint8(0); m < constants.MaxMonMoves; m++ {
						maxPP := entity.CalculatePPWithBonus(ctx.Snap, mon.Box.Moves[m], mon.Box.PPBonuses, m)
						if mon.Box.PP[m] != maxPP {
							nextPP := uint32(mon.Box.PP[m]) + uint32(amount)
							if nextPP > uint32(maxPP) {
								nextPP = uint32(maxPP)
							}
							mon.Box.PP[m] = uint8(nextPP)
							res.NoEffect = false
						}
					}
				} else if moveIndex < constants.MaxMonMoves {
					maxPP := entity.CalculatePPWithBonus(ctx.Snap, mon.Box.Moves[moveIndex], mon.Box.PPBonuses, moveIndex)
					if mon.Box.PP[moveIndex] != maxPP {
						nextPP := uint32(mon.Box.PP[moveIndex]) + uint32(amount)
						if nextPP > uint32(maxPP) {
							nextPP = uint32(maxPP)
						}
						mon.Box.PP[moveIndex] = uint8(nextPP)
						res.NoEffect = false
					}
				}

			case 7: // Item4EvoStone
				canStop := true
				target := entity.GetEvolutionTargetSpecies(mon, constants.EvoModeItemUse, uint16(item), &canStop, constants.CheckEvo, ctx.EvoCtx)
				if target != constants.SpeciesNone {
					entity.GetEvolutionTargetSpecies(mon, constants.EvoModeItemUse, uint16(item), &canStop, constants.DoEvo, ctx.EvoCtx)
					res.EvoTargetSpecies = target
					res.CanStopEvo = canStop
					res.NoEffect = false
					return res
				}
			}
		}
		effectFlags >>= 1
	}

	// Byte 5: EV Def/Speed/SpDef/SpAtk, PP Max, Friendship low/mid/high
	effectFlags = itemEffect[5]
	for bit := 0; effectFlags != 0; bit++ {
		if effectFlags&1 != 0 {
			switch bit {
			case 0, 1, 2, 3: // EV Def, Speed, SpDef, SpAtk
				if !applyEVDelta(itemEffectEVStats[bit+2]) {
					res.NoEffect = true
					return res
				}

			case 4: // Item5PPMax
				if moveIndex < constants.MaxMonMoves {
					ppUpGetMask := entity.PPUpGetMask()
					ppUpClearMask := entity.PPUpClearMask()
					ppUpAddValues := entity.PPUpAddValues()
					ppBonuses := mon.Box.PPBonuses
					ups := (ppBonuses & ppUpGetMask[moveIndex]) >> (moveIndex * 2)
					currMaxPP := entity.CalculatePPWithBonus(ctx.Snap, mon.Box.Moves[moveIndex], ppBonuses, moveIndex)
					if ups < 3 && currMaxPP >= 5 {
						newBonuses := (ppBonuses & ppUpClearMask[moveIndex]) + ppUpAddValues[moveIndex]*3
						mon.Box.PPBonuses = newBonuses
						diff := entity.CalculatePPWithBonus(ctx.Snap, mon.Box.Moves[moveIndex], newBonuses, moveIndex) - currMaxPP
						mon.Box.PP[moveIndex] += diff
						res.NoEffect = false
					}
				}

			case 5: // Item5FriendshipLow
				delta := int8(readParam())
				if mon.Box.Friendship < 100 {
					updateFriendship(delta)
				}
			case 6: // Item5FriendshipMid
				delta := int8(readParam())
				if mon.Box.Friendship >= 100 && mon.Box.Friendship < 200 {
					updateFriendship(delta)
				}
			case 7: // Item5FriendshipHigh
				delta := int8(readParam())
				if mon.Box.Friendship >= 200 {
					updateFriendship(delta)
				}
			}
		}
		effectFlags >>= 1
	}

	return res
}

// UseSacredAsh aplica Ceniza Sagrada a todo el equipo debilitado y devuelve cuántos Pokémon revivieron (PBH: ItemUseCB_SacredAsh).
func UseSacredAsh(party *Party, item constants.Item, itemEffect []uint8, ctx ItemUseContext) int {
	if party == nil {
		return 0
	}
	revived := 0
	for i := 0; i < constants.PartySize; i++ {
		mon := &party.Mons[i]
		if mon.Box.EffectiveSpecies() == constants.SpeciesNone {
			continue
		}
		res := PokemonUseItemEffects(mon, item, itemEffect, 0, ctx)
		if !res.NoEffect {
			revived++
		}
	}
	return revived
}

// UseAbilityCapsule alterna entre la habilidad normal 0 y la habilidad normal 1 si la especie tiene 2 habilidades distintas
// (PBH: Task_AbilityCapsule / ItemUseCB_AbilityCapsule).
func UseAbilityCapsule(mon *entity.Pokemon, snap *catalog.CatalogSnapshot) bool {
	if mon == nil {
		return false
	}
	species := mon.Box.EffectiveSpecies()
	if species == constants.SpeciesNone {
		return false
	}
	newAbilityNum := mon.Box.AbilityNum ^ 1
	ab0 := entity.GetSpeciesAbility(snap, species, 0)
	ab1 := entity.GetSpeciesAbility(snap, species, 1)
	if ab0 == ab1 || ab1 == constants.AbilityNone || newAbilityNum > 1 {
		return false
	}
	mon.Box.AbilityNum = newAbilityNum
	return true
}

// UseAbilityPatch alterna entre habilidad normal y habilidad oculta (slot 2 <-> slot 0; PBH: Task_AbilityPatch).
func UseAbilityPatch(mon *entity.Pokemon, snap *catalog.CatalogSnapshot) bool {
	if mon == nil {
		return false
	}
	species := mon.Box.EffectiveSpecies()
	if species == constants.SpeciesNone {
		return false
	}
	var newAbilityNum uint8
	if mon.Box.AbilityNum == 2 {
		newAbilityNum = 0
	} else {
		newAbilityNum = 2
	}
	if entity.GetSpeciesAbility(snap, species, newAbilityNum) == constants.AbilityNone {
		return false
	}
	mon.Box.AbilityNum = newAbilityNum
	return true
}

// UseMint cambia la naturaleza efectiva (HiddenNature) de mon a newNature y recalcula sus estadísticas (PBH: Task_Mint).
func UseMint(mon *entity.Pokemon, newNature constants.Nature, snap *catalog.CatalogSnapshot, battleCfg config.BattleConfig) bool {
	if mon == nil || newNature >= constants.NumNatures {
		return false
	}
	if mon.Box.HiddenNature() == newNature {
		return false
	}
	mon.Box.SetHiddenNature(newNature)
	entity.CalculateMonStats(mon, snap, battleCfg)
	return true
}

// --- Quita-Movimientos y comprobación de último Surf ---

// GetNumMovesBoxMonHas devuelve cuántos movimientos distintos de MoveNone conoce boxMon (PBH: GetNumMovesSelectedMonHas).
func GetNumMovesBoxMonHas(boxMon *entity.BoxPokemon) uint8 {
	if boxMon == nil {
		return 0
	}
	var count uint8
	for i := 0; i < constants.MaxMonMoves; i++ {
		if boxMon.Moves[i] != constants.MoveNone {
			count++
		}
	}
	return count
}

// ShiftMoveSlot intercambia los slots slotTo y slotFrom conservando sus PP y sus 2 bits de PPBonus (PBH: ShiftMoveSlot).
func ShiftMoveSlot(boxMon *entity.BoxPokemon, slotTo, slotFrom uint8) {
	if boxMon == nil || slotTo >= constants.MaxMonMoves || slotFrom >= constants.MaxMonMoves {
		return
	}
	moveTo := boxMon.Moves[slotTo]
	moveFrom := boxMon.Moves[slotFrom]
	ppTo := boxMon.PP[slotTo]
	ppFrom := boxMon.PP[slotFrom]

	ppUpGetMask := entity.PPUpGetMask()
	ppBonuses := boxMon.PPBonuses
	maskTo := ppUpGetMask[slotTo]
	maskFrom := ppUpGetMask[slotFrom]
	bonusTo := (ppBonuses & maskTo) >> (slotTo * 2)
	bonusFrom := (ppBonuses & maskFrom) >> (slotFrom * 2)

	ppBonuses &^= maskTo
	ppBonuses &^= maskFrom
	ppBonuses |= (bonusTo << (slotFrom * 2)) | (bonusFrom << (slotTo * 2))

	boxMon.Moves[slotTo] = moveFrom
	boxMon.Moves[slotFrom] = moveTo
	boxMon.PP[slotTo] = ppFrom
	boxMon.PP[slotFrom] = ppTo
	boxMon.PPBonuses = ppBonuses
}

// MoveDeleterForgetMove elimina el movimiento en moveSlot y desplaza los siguientes hacia la izquierda (PBH: MoveDeleterForgetMove).
func MoveDeleterForgetMove(boxMon *entity.BoxPokemon, moveSlot uint8) bool {
	if boxMon == nil || moveSlot >= constants.MaxMonMoves || boxMon.Moves[moveSlot] == constants.MoveNone {
		return false
	}
	boxMon.Moves[moveSlot] = constants.MoveNone
	boxMon.PP[moveSlot] = 0
	boxMon.PPBonuses &= entity.PPUpClearMask()[moveSlot]
	for i := moveSlot; i < constants.MaxMonMoves-1; i++ {
		ShiftMoveSlot(boxMon, i, i+1)
	}
	return true
}

// SetMonMarkings actualiza la máscara de 4 marcas de party.Mons[slot].
func (p *Party) SetMonMarkings(slot, markings uint8) bool {
	if p == nil || slot >= constants.PartySize || p.Mons[slot].Box.EffectiveSpecies() == constants.SpeciesNone {
		return false
	}
	p.Mons[slot].Box.Markings = markings & entity.MarkingsMask
	return true
}

// GetSelectedBoxMonFromPcOrParty devuelve el puntero al BoxPokemon seleccionado ya sea del equipo o del PC
// (PBH: GetSelectedBoxMonFromPcOrParty en src/pokemon.c:7287-7295).
func GetSelectedBoxMonFromPcOrParty(party *Party, storage *PokemonStorage, partySlot, boxID, boxPos uint8) *entity.BoxPokemon {
	if partySlot == constants.PCMonChosen {
		if storage == nil {
			return nil
		}
		return storage.GetBoxedMonPtr(boxID, boxPos)
	}
	if party == nil || partySlot >= constants.PartySize {
		return nil
	}
	return &party.Mons[partySlot].Box
}

// GiveScriptedMonToPlayer entrega mon al slot indicado (< PartySize) o al primer hueco libre del equipo/PC,
// registrando visto y capturado en Pokédex (PBH: GiveScriptedMonToPlayer en src/pokemon.c:7297-7330).
func GiveScriptedMonToPlayer(
	party *Party,
	storage *PokemonStorage,
	mon *entity.Pokemon,
	slot uint8,
	snap *catalog.CatalogSnapshot,
	onPokedexUpdate func(constants.NationalDexOrder),
) constants.MonGiveResult {
	if party == nil || mon == nil {
		return constants.MonCantGive
	}
	var result constants.MonGiveResult
	if slot < constants.PartySize {
		party.Mons[slot] = *mon
		party.CalculateCount()
		result = constants.MonGivenToParty
	} else {
		freeSlot := -1
		for i := 0; i < constants.PartySize; i++ {
			if party.Mons[i].Box.EffectiveSpecies() == constants.SpeciesNone {
				freeSlot = i
				break
			}
		}
		if freeSlot < 0 {
			if storage != nil {
				result, _, _ = storage.CopyMonToPCFromCurrentBox(mon, snap)
			} else {
				result = constants.MonCantGive
			}
		} else {
			party.Mons[freeSlot] = *mon
			party.Count = uint8(freeSlot + 1)
			result = constants.MonGivenToParty
		}
	}
	if result != constants.MonCantGive && onPokedexUpdate != nil {
		onPokedexUpdate(entity.SpeciesToNationalPokedexNum(snap, mon.Box.EffectiveSpecies()))
	}
	return result
}

// IsLastMonThatKnowsSurf comprueba si partySlot es el único Pokémon (en equipo y PC) que conoce Surf
// cuando P_CAN_FORGET_HIDDEN_MOVE es false (PBH: IsLastMonThatKnowsSurf).
func IsLastMonThatKnowsSurf(party *Party, storage *PokemonStorage, partySlot, moveSlot uint8, pokeCfg config.PokemonConfig) bool {
	if party == nil || partySlot == constants.PCMonChosen || partySlot >= constants.PartySize || moveSlot >= constants.MaxMonMoves {
		return false
	}
	if party.Mons[partySlot].Box.Moves[moveSlot] != constants.MoveSurf {
		return false
	}
	count := party.CalculateCount()
	for i := uint8(0); i < count; i++ {
		if i == partySlot {
			continue
		}
		if entity.MonKnowsMove(&party.Mons[i], constants.MoveSurf) {
			return false
		}
	}
	if storage != nil && storage.AnyStorageMonWithMove(constants.MoveSurf) {
		return false
	}
	return !pokeCfg.CanForgetHiddenMove
}
