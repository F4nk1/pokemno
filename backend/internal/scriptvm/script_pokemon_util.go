// PBH Ref: src/script_pokemon_util.c, include/script_pokemon_util.h
// --- cuidado revisar por ser implementacion de IA
package scriptvm

import (
	"strconv"

	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/mon/breeding"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
	"github.com/F4nk1/pokemno/backend/internal/mon/storage"
	"github.com/F4nk1/pokemno/backend/internal/world/encounter"
	"github.com/F4nk1/pokemno/backend/internal/world/farming"
)

// HealPlayerParty cura todo el equipo del jugador, cura las cajas del PC si OW_PC_HEAL >= GEN_8
// y recarga el Orbe Teracristal si el jugador lo lleva (PBH: HealPlayerParty).
func (ctx *ScriptContext) HealPlayerParty() {
	if ctx.Env == nil {
		return
	}
	if ctx.Env.Party != nil {
		count := int(ctx.Env.Party.Count)
		if count > constants.PartySize {
			count = constants.PartySize
		}
		for i := 0; i < count; i++ {
			entity.HealPokemon(&ctx.Env.Party.Mons[i], ctx.Env.Snapshot)
		}
	}
	if ctx.Env.OwCfg.PCHeal >= constants.Gen8 && ctx.Env.Storage != nil {
		for boxID := 0; boxID < storage.TotalBoxesCount; boxID++ {
			for pos := 0; pos < storage.InBoxCount; pos++ {
				bm := &ctx.Env.Storage.Boxes[boxID][pos]
				if bm.HasSpecies {
					entity.HealBoxPokemon(bm, ctx.Env.Snapshot)
				}
			}
		}
	}
	if ctx.Env.BattleCfg.FlagTeraOrbCharged != 0 &&
		ctx.Env.World != nil &&
		ctx.Env.Bag != nil &&
		ctx.Env.Bag.CheckHasItem(constants.ItemTeraOrb, 1, ctx.Env.BagCtx) {
		ctx.Env.World.FlagSet(ctx.Env.BattleCfg.FlagTeraOrbCharged)
	}
}

// ScriptGiveEgg crea un Huevo de species y lo entrega al equipo o PC del jugador (PBH: ScriptGiveEgg).
func (ctx *ScriptContext) ScriptGiveEgg(species constants.SpeciesID) constants.MonGiveResult {
	if ctx.Env == nil || ctx.Env.Party == nil {
		return constants.MonCantGive
	}
	var mon entity.Pokemon
	createCtx := ctx.Env.CreateContext()
	dcCtx := breeding.DaycareContext{
		Snap:      ctx.Env.Snapshot,
		CreateCtx: createCtx,
		CapsCfg:   ctx.Env.CapsCfg,
	}
	breeding.CreateEgg(ctx.Env.RNG, &mon, species, true, dcCtx)
	mon.Box.IsEgg = true

	var startBox uint8
	if ctx.Env.Storage != nil {
		startBox = ctx.Env.Storage.CurrentBox
	}
	res, _, _ := storage.GiveCapturedMonToPlayer(
		ctx.Env.Party,
		ctx.Env.Storage,
		&mon,
		createCtx.PlayerOTID,
		createCtx.PlayerName,
		createCtx.PlayerGender,
		startBox,
		ctx.Env.Snapshot,
	)
	return res
}

// HasEnoughMonsForDoubleBattle escribe el resultado de GetMonsStateToDoubles en SpecialVarResult
// (PBH: HasEnoughMonsForDoubleBattle).
func (ctx *ScriptContext) HasEnoughMonsForDoubleBattle() {
	if ctx.Env == nil || ctx.Env.Party == nil {
		return
	}
	ctx.setResult(uint16(ctx.Env.Party.GetMonsStateToDoubles(false)))
}

// DoesPartyHaveEnigmaBerry comprueba si algún Pokémon del equipo lleva una Baya Enigma e-Reader
// y copia su nombre en StringVars[0] (PBH: DoesPartyHaveEnigmaBerry).
func (ctx *ScriptContext) DoesPartyHaveEnigmaBerry() bool {
	if ctx.Env == nil || ctx.Env.Party == nil {
		return false
	}
	for i := 0; i < constants.PartySize; i++ {
		mon := &ctx.Env.Party.Mons[i]
		sp := mon.Box.SpeciesOrEgg()
		if sp != constants.SpeciesNone && sp != constants.SpeciesEgg && mon.Box.HeldItem == constants.ItemEnigmaBerryEReader {
			if ctx.Env.Farming != nil {
				ctx.Env.StringVars[0] = ctx.Env.Farming.GetBerryInfo(ctx.Env.Snapshot, farming.ItemIDToBerryType(constants.ItemEnigmaBerryEReader)).Name
			}
			return true
		}
	}
	return false
}

// CreateScriptedWildMon genera un encuentro estático salvaje en EnemyParty[0] aplicando Synchronize y Cute Charm
// (PBH: CreateScriptedWildMon).
func (ctx *ScriptContext) CreateScriptedWildMon(species constants.SpeciesID, level uint8, item constants.Item) {
	if ctx.Env == nil {
		return
	}
	ctx.Env.EnemyParty = [constants.PartySize]entity.Pokemon{}
	var partySlice []entity.Pokemon
	if ctx.Env.Party != nil {
		partySlice = ctx.Env.Party.Mons[:]
	}
	gender := encounter.GetSynchronizedGender(encounter.StaticWildMonOrigin, partySlice, ctx.Env.Snapshot, ctx.Env.RNG)
	nature := encounter.GetSynchronizedNature(encounter.StaticWildMonOrigin, species, partySlice, ctx.Env.Snapshot, ctx.Env.OwCfg, ctx.Env.RNG)
	personality := entity.GetMonPersonality(ctx.Env.RNG, ctx.Env.Snapshot, species, gender, nature, 0)
	entity.CreateMonWithIVs(ctx.Env.RNG, ctx.Env.Snapshot, ctx.Env.CreateContext(), &ctx.Env.EnemyParty[0], species, level, personality, entity.OTIDPlayerID(), constants.UseRandomIVs)
	entity.GiveMonInitialMoveset(&ctx.Env.EnemyParty[0], ctx.Env.Snapshot)
	if item != constants.ItemNone {
		ctx.Env.EnemyParty[0].Box.HeldItem = item
	}
}

// CreateScriptedDoubleWildMon genera un encuentro estático doble en EnemyParty[0..1] (PBH: CreateScriptedDoubleWildMon).
func (ctx *ScriptContext) CreateScriptedDoubleWildMon(
	species1 constants.SpeciesID, level1 uint8, item1 constants.Item,
	species2 constants.SpeciesID, level2 uint8, item2 constants.Item,
) {
	if ctx.Env == nil {
		return
	}
	ctx.CreateScriptedWildMon(species1, level1, item1)
	var partySlice []entity.Pokemon
	if ctx.Env.Party != nil {
		partySlice = ctx.Env.Party.Mons[:]
	}
	gender := encounter.GetSynchronizedGender(encounter.StaticWildMonOrigin, partySlice, ctx.Env.Snapshot, ctx.Env.RNG)
	nature := encounter.GetSynchronizedNature(encounter.StaticWildMonOrigin, species2, partySlice, ctx.Env.Snapshot, ctx.Env.OwCfg, ctx.Env.RNG)
	personality := entity.GetMonPersonality(ctx.Env.RNG, ctx.Env.Snapshot, species2, gender, nature, 0)
	entity.CreateMonWithIVs(ctx.Env.RNG, ctx.Env.Snapshot, ctx.Env.CreateContext(), &ctx.Env.EnemyParty[1], species2, level2, personality, entity.OTIDPlayerID(), constants.UseRandomIVs)
	entity.GiveMonInitialMoveset(&ctx.Env.EnemyParty[1], ctx.Env.Snapshot)
	if item2 != constants.ItemNone {
		ctx.Env.EnemyParty[1].Box.HeldItem = item2
	}
}

// ScriptSetMonMoveSlot asigna un movimiento a un slot del Pokémon del equipo (PBH: ScriptSetMonMoveSlot).
func (ctx *ScriptContext) ScriptSetMonMoveSlot(monIndex uint8, move constants.Move, slot uint8) {
	if ctx.Env == nil || ctx.Env.Party == nil {
		return
	}
	if int(monIndex) >= constants.PartySize {
		if ctx.Env.Party.Count == 0 {
			return
		}
		monIndex = ctx.Env.Party.Count - 1
	}
	entity.SetMonMoveSlot(&ctx.Env.Party.Mons[monIndex], ctx.Env.Snapshot, move, slot)
}

// ReducePlayerPartyToSelectedMons compacta el equipo a los Pokémon elegidos en SelectedOrderFromParty
// (PBH: ReducePlayerPartyToSelectedMons).
func (ctx *ScriptContext) ReducePlayerPartyToSelectedMons() {
	if ctx.Env == nil || ctx.Env.Party == nil {
		return
	}
	var filtered [constants.PartySize]entity.Pokemon
	for i := 0; i < 4 && i < len(ctx.Env.SelectedOrderFromParty); i++ {
		ord := ctx.Env.SelectedOrderFromParty[i]
		if ord > 0 && int(ord-1) < constants.PartySize {
			filtered[i] = ctx.Env.Party.Mons[ord-1]
		}
	}
	ctx.Env.Party.Mons = filtered
	ctx.Env.Party.CalculateCount()
}

// NativeCanHyperTrain implementa CanHyperTrain (PBH: src/script_pokemon_util.c:236-263).
func (ctx *ScriptContext) NativeCanHyperTrain() {
	stat := ctx.ScriptReadByte()
	partyIndex := ctx.varGet(ctx.ScriptReadHalfword())
	if ctx.RequestEffects(ScreffV1) {
		return
	}
	if int(stat) >= int(constants.NumStats) || ctx.Env == nil || ctx.Env.Party == nil {
		ctx.setResult(0)
		return
	}
	ctx.Env.Party.CalculateCount()
	if uint8(partyIndex) >= ctx.Env.Party.Count {
		ctx.setResult(0)
		return
	}
	mon := &ctx.Env.Party.Mons[partyIndex]
	if !mon.Box.HyperTrained[stat] && mon.Box.IVs[stat] < constants.MaxPerStatIVs {
		ctx.setResult(1)
	} else {
		ctx.setResult(0)
	}
}

// NativeHyperTrain implementa HyperTrain (PBH: src/script_pokemon_util.c:265-289).
func (ctx *ScriptContext) NativeHyperTrain() {
	stat := ctx.ScriptReadByte()
	partyIndex := ctx.varGet(ctx.ScriptReadHalfword())
	if ctx.RequestEffects(ScreffV1 | ScreffSave) {
		return
	}
	if int(stat) >= int(constants.NumStats) || ctx.Env == nil || ctx.Env.Party == nil {
		return
	}
	ctx.Env.Party.CalculateCount()
	if uint8(partyIndex) >= ctx.Env.Party.Count {
		return
	}
	mon := &ctx.Env.Party.Mons[partyIndex]
	mon.Box.HyperTrained[stat] = true
	entity.CalculateMonStats(mon, ctx.Env.Snapshot, ctx.Env.BattleCfg)
}

// NativeHasGigantamaxFactor implementa HasGigantamaxFactor (PBH: src/script_pokemon_util.c:291-300).
func (ctx *ScriptContext) NativeHasGigantamaxFactor() {
	partyIndex := ctx.varGet(ctx.ScriptReadHalfword())
	if ctx.RequestEffects(ScreffV1) {
		return
	}
	if ctx.Env == nil || ctx.Env.Party == nil || int(partyIndex) >= constants.PartySize {
		ctx.setResult(0)
		return
	}
	if ctx.Env.Party.Mons[partyIndex].Box.GigantamaxFactor {
		ctx.setResult(1)
	} else {
		ctx.setResult(0)
	}
}

// NativeToggleGigantamaxFactor implementa ToggleGigantamaxFactor (PBH: src/script_pokemon_util.c:302-322).
func (ctx *ScriptContext) NativeToggleGigantamaxFactor() {
	partyIndex := ctx.varGet(ctx.ScriptReadHalfword())
	if ctx.RequestEffects(ScreffV1 | ScreffSave) {
		return
	}
	ctx.setResult(0)
	if ctx.Env == nil || ctx.Env.Party == nil || int(partyIndex) >= constants.PartySize {
		return
	}
	mon := &ctx.Env.Party.Mons[partyIndex]
	sp := entity.SanitizeSpeciesID(ctx.Env.Snapshot, mon.Box.Species)
	if ctx.Env.Snapshot != nil && ctx.Env.Snapshot.Species[sp].IsMythical {
		return
	}
	mon.Box.GigantamaxFactor = !mon.Box.GigantamaxFactor
	ctx.setResult(1)
}

// NativeCheckTeraType implementa CheckTeraType (PBH: src/script_pokemon_util.c:324-334).
func (ctx *ScriptContext) NativeCheckTeraType() {
	partyIndex := ctx.varGet(ctx.ScriptReadHalfword())
	if ctx.RequestEffects(ScreffV1) {
		return
	}
	if ctx.Env == nil || ctx.Env.Party == nil || int(partyIndex) >= constants.PartySize {
		ctx.setResult(uint16(constants.TypeNone))
		return
	}
	ctx.setResult(uint16(ctx.Env.Party.Mons[partyIndex].Box.TeraType))
}

// NativeSetTeraType implementa SetTeraType (PBH: src/script_pokemon_util.c:336-345).
func (ctx *ScriptContext) NativeSetTeraType() {
	teraType := constants.Type(ctx.ScriptReadByte())
	partyIndex := ctx.varGet(ctx.ScriptReadHalfword())
	if ctx.RequestEffects(ScreffV1 | ScreffSave) {
		return
	}
	if ctx.Env == nil || ctx.Env.Party == nil || teraType >= constants.NumberOfMonTypes || int(partyIndex) >= constants.PartySize {
		return
	}
	ctx.Env.Party.Mons[partyIndex].Box.TeraType = teraType
}

// ScriptGiveMon entrega un Pokémon aleatorio sencillo al jugador (PBH: ScriptGiveMon).
func (ctx *ScriptContext) ScriptGiveMon(species constants.SpeciesID, level uint8, item constants.Item) constants.MonGiveResult {
	if ctx.Env == nil || ctx.Env.Party == nil {
		return constants.MonCantGive
	}
	var mon entity.Pokemon
	entity.CreateRandomMon(ctx.Env.RNG, ctx.Env.Snapshot, ctx.Env.CreateContext(), &mon, species, level)
	if item != constants.ItemNone {
		mon.Box.HeldItem = item
	}
	return storage.GiveScriptedMonToPlayer(ctx.Env.Party, ctx.Env.Storage, &mon, constants.PartySize, ctx.Env.Snapshot, ctx.onPokedexUpdate)
}

func (ctx *ScriptContext) onPokedexUpdate(natDex constants.NationalDexOrder) {
	if ctx.Env != nil && ctx.Env.Pokedex != nil {
		ctx.Env.Pokedex.GetSetFlag(natDex, constants.FlagSetSeen)
		ctx.Env.Pokedex.GetSetFlag(natDex, constants.FlagSetCaught)
	}
}

// ScriptGiveMonParameterized crea un Pokémon con todos los parámetros de givemon/createmon
// (PBH: ScriptGiveMonParameterized en src/script_pokemon_util.c:351-471).
func (ctx *ScriptContext) ScriptGiveMonParameterized(
	side, slot uint8,
	species constants.SpeciesID,
	level uint8,
	item constants.Item,
	ball constants.PokeBall,
	nature constants.Nature,
	abilityNum uint8,
	gender uint8,
	evs [6]uint16,
	ivs [6]uint16,
	moves [constants.MaxMonMoves]constants.Move,
	shinyMode constants.ShinyMode,
	gmaxFactor bool,
	teraType constants.Type,
	dmaxLevel uint8,
) constants.MonGiveResult {
	if ctx.Env == nil {
		return constants.MonCantGive
	}
	var mon entity.Pokemon
	personality := entity.GetMonPersonality(ctx.Env.RNG, ctx.Env.Snapshot, species, gender, nature, 0)
	entity.CreateMon(ctx.Env.RNG, ctx.Env.Snapshot, ctx.Env.CreateContext(), &mon, species, level, personality, entity.OTIDPlayerID())

	// Shininess
	ws := ctx.world()
	if shinyMode == constants.ShinyModeAlways || (ctx.Env.PokemonCfg.FlagForceShiny != 0 && ws != nil && ws.FlagGet(ctx.Env.PokemonCfg.FlagForceShiny)) {
		mon.Box.SetShiny(true)
	} else if shinyMode == constants.ShinyModeNever || (ctx.Env.PokemonCfg.FlagForceNoShiny != 0 && ws != nil && ws.FlagGet(ctx.Env.PokemonCfg.FlagForceNoShiny)) {
		mon.Box.SetShiny(false)
	}

	mon.Box.GigantamaxFactor = gmaxFactor
	mon.Box.DynamaxLevel = dmaxLevel

	if teraType == constants.TypeNone || teraType == constants.TypeMystery || teraType >= constants.NumberOfMonTypes {
		teraType = entity.GetTeraTypeFromPersonality(&mon, ctx.Env.Snapshot)
	}
	mon.Box.TeraType = teraType

	maxEV := uint16(constants.MaxPerStatEVs(ctx.Env.PokemonCfg.EVCap))
	for i := 0; i < int(constants.NumStats); i++ {
		if evs[i] <= maxEV {
			mon.Box.EVs[i] = uint8(evs[i])
		}
		if ivs[i] <= constants.MaxPerStatIVs {
			mon.Box.IVs[i] = uint8(ivs[i])
		}
	}
	entity.CalculateMonStats(&mon, ctx.Env.Snapshot, ctx.Env.BattleCfg)

	allDefault := true
	for i := 0; i < constants.MaxMonMoves; i++ {
		if moves[i] != constants.MoveDefault {
			allDefault = false
			break
		}
	}
	if allDefault {
		entity.GiveMonInitialMoveset(&mon, ctx.Env.Snapshot)
	} else {
		for i := 0; i < constants.MaxMonMoves; i++ {
			if moves[i] == constants.MoveNone {
				break
			}
			if moves[i] < constants.MovesCount {
				entity.SetMonMoveSlot(&mon, ctx.Env.Snapshot, moves[i], uint8(i))
			} else if moves[i] == constants.MoveDefault {
				entity.GiveMonDefaultMove(&mon, ctx.Env.Snapshot, uint8(i))
			}
		}
	}

	if abilityNum != constants.NumAbilityPersonality {
		if abilityNum >= constants.NumAbilitySlots || entity.GetAbilityBySpecies(ctx.Env.Snapshot, species, abilityNum) == constants.AbilityNone {
			if ctx.Env.RNG != nil {
				for tries := 0; tries < 16; tries++ {
					cand := uint8(ctx.Env.RNG.Random() % uint16(constants.NumAbilitySlots))
					if entity.GetAbilityBySpecies(ctx.Env.Snapshot, species, cand) != constants.AbilityNone {
						abilityNum = cand
						break
					}
				}
			} else {
				abilityNum = 0
			}
		}
		mon.Box.AbilityNum = abilityNum
	}

	if ball > constants.PokeBallCount {
		ball = constants.BallPoke
	}
	mon.Box.Pokeball = ball
	mon.Box.HeldItem = item

	entity.TryFormChange(&mon, ctx.Env.Snapshot, ctx.Env.BattleCfg, constants.FormChangeItemHold, constants.ItemNone, 0, constants.SpeciesNone, entity.FormChangeEnv{})

	if side == 0 { // B_SIDE_PLAYER
		return storage.GiveScriptedMonToPlayer(ctx.Env.Party, ctx.Env.Storage, &mon, slot, ctx.Env.Snapshot, ctx.onPokedexUpdate)
	}
	if int(slot) >= constants.PartySize {
		return constants.MonCantGive
	}
	ctx.Env.EnemyParty[slot] = mon
	return constants.MonGivenToParty
}

// NativeScrCmdCreatemon implementa ScrCmd_createmon leyendo los 25 bits de flags inline
// (PBH: ScrCmd_createmon en src/script_pokemon_util.c:503-610).
func (ctx *ScriptContext) NativeScrCmdCreatemon() {
	side := ctx.ScriptReadByte()
	slot := ctx.ScriptReadByte()
	species := constants.SpeciesID(ctx.varGet(ctx.ScriptReadHalfword()))
	level := uint8(ctx.varGet(ctx.ScriptReadHalfword()))
	flags := ctx.ScriptReadWord()

	parseFlag := func(bit uint, def uint16) uint16 {
		if (flags & (1 << bit)) != 0 {
			return ctx.varGet(ctx.ScriptReadHalfword())
		}
		return def
	}

	item := constants.Item(parseFlag(0, uint16(constants.ItemNone)))
	ball := constants.PokeBall(parseFlag(1, uint16(constants.BallPoke)))
	nature := constants.Nature(parseFlag(2, uint16(constants.NatureRandom)))
	abilityNum := uint8(parseFlag(3, uint16(constants.NumAbilityPersonality)))
	gender := uint8(parseFlag(4, uint16(constants.MonGenderRandom)))

	var evs [6]uint16
	maxEV := uint16(constants.MaxPerStatEVs(constants.GenLatest))
	if ctx.Env != nil {
		maxEV = uint16(constants.MaxPerStatEVs(ctx.Env.PokemonCfg.EVCap))
	}
	for i := uint(0); i < 6; i++ {
		evs[i] = parseFlag(5+i, 0)
		if evs[i] > maxEV {
			evs[i] = maxEV
		}
	}

	var ivs [6]uint16
	var avail [6]int
	nonFixed := 0
	for i := uint(0); i < 6; i++ {
		ivs[i] = parseFlag(11+i, uint16(constants.UseRandomIVs))
		if ivs[i] > constants.UseRandomIVs {
			ivs[i] = constants.MaxPerStatIVs
		}
		if ivs[i] == constants.UseRandomIVs {
			avail[nonFixed] = int(i)
			if ctx.Env != nil && ctx.Env.RNG != nil {
				ivs[i] = ctx.Env.RNG.Random() % uint16(constants.MaxPerStatIVs+1)
			} else {
				ivs[i] = 0
			}
			nonFixed++
		}
	}

	if ctx.Env != nil && ctx.Env.Snapshot != nil {
		perf := int(ctx.Env.Snapshot.Species[species].PerfectIVCount)
		if perf > 0 && nonFixed > 0 {
			selected := make([]int, 0, perf)
			rem := avail[:nonFixed]
			for i := 0; i < perf && len(rem) > 0; i++ {
				pick := 0
				if ctx.Env.RNG != nil {
					pick = int(ctx.Env.RNG.Random()) % len(rem)
				}
				selected = append(selected, rem[pick])
				rem = append(rem[:pick], rem[pick+1:]...)
			}
			for _, statIdx := range selected {
				ivs[statIdx] = constants.MaxPerStatIVs
			}
		}
	}

	rawMoves := [4]constants.Move{
		constants.Move(parseFlag(17, uint16(constants.MoveDefault))),
		constants.Move(parseFlag(18, uint16(constants.MoveDefault))),
		constants.Move(parseFlag(19, uint16(constants.MoveDefault))),
		constants.Move(parseFlag(20, uint16(constants.MoveDefault))),
	}
	shinyMode := constants.ShinyMode(parseFlag(21, uint16(constants.ShinyModeRandom)))
	gmaxFactor := parseFlag(22, 0) != 0
	teraType := constants.Type(parseFlag(23, uint16(constants.NumberOfMonTypes)))
	dmaxLevel := uint8(parseFlag(24, 0))

	var moves [constants.MaxMonMoves]constants.Move
	mi := 0
	for _, m := range rawMoves {
		if m != constants.MoveNone && m != constants.MoveDefault && mi < constants.MaxMonMoves {
			moves[mi] = m
			mi++
		}
	}
	for _, m := range rawMoves {
		if m == constants.MoveDefault && mi < constants.MaxMonMoves {
			moves[mi] = constants.MoveDefault
			mi++
		}
	}

	var origin encounter.GeneratedMonOrigin
	if side == 0 {
		if ctx.RequestEffects(ScreffV1 | ScreffSave) {
			return
		}
		origin = encounter.GiftMonOrigin
	} else {
		if ctx.RequestEffects(ScreffV1) {
			return
		}
		origin = encounter.StaticWildMonOrigin
	}

	if ctx.Env != nil {
		var partySlice []entity.Pokemon
		if ctx.Env.Party != nil {
			partySlice = ctx.Env.Party.Mons[:]
		}
		if gender == uint8(constants.MonGenderMayCuteCharm) {
			gender = encounter.GetSynchronizedGender(origin, partySlice, ctx.Env.Snapshot, ctx.Env.RNG)
		}
		if nature == constants.NatureMaySynchronize {
			nature = encounter.GetSynchronizedNature(origin, species, partySlice, ctx.Env.Snapshot, ctx.Env.OwCfg, ctx.Env.RNG)
		}
	}

	res := ctx.ScriptGiveMonParameterized(
		side, slot, species, level, item, ball, nature, abilityNum, gender,
		evs, ivs, moves, shinyMode, gmaxFactor, teraType, dmaxLevel,
	)
	ctx.setResult(uint16(res))
}

// NativeGetChosenMonStats formatea EVs/IVs ofensivos o defensivos en StringVars[0..2]
// (PBH: Script_GetChosenMon{Offensive,Defensive}{EVs,IVs}).
func (ctx *ScriptContext) NativeGetChosenMonStats(isIV, isDefensive bool) {
	if ctx.Env == nil || ctx.Env.Party == nil || ctx.Env.World == nil {
		return
	}
	idx := int(ctx.Env.World.SpecialVar0x8004)
	if idx >= constants.PartySize {
		return
	}
	mon := &ctx.Env.Party.Mons[idx]
	arr := mon.Box.EVs
	if isIV {
		arr = mon.Box.IVs
	}
	if isDefensive {
		ctx.Env.StringVars[0] = strconv.Itoa(int(arr[constants.StatHP]))
		ctx.Env.StringVars[1] = strconv.Itoa(int(arr[constants.StatDef]))
		ctx.Env.StringVars[2] = strconv.Itoa(int(arr[constants.StatSpDef]))
	} else {
		ctx.Env.StringVars[0] = strconv.Itoa(int(arr[constants.StatAtk]))
		ctx.Env.StringVars[1] = strconv.Itoa(int(arr[constants.StatSpAtk]))
		ctx.Env.StringVars[2] = strconv.Itoa(int(arr[constants.StatSpeed]))
	}
}

// NativeSetStatus1 aplica un estado no volátil a un slot o a todo el equipo vivo (PBH: Script_SetStatus1).
func (ctx *ScriptContext) NativeSetStatus1() {
	status1 := constants.Status1(ctx.varGet(ctx.ScriptReadHalfword()))
	slot := ctx.varGet(ctx.ScriptReadHalfword())
	if ctx.RequestEffects(ScreffV1 | ScreffSave) {
		return
	}
	if ctx.Env == nil || ctx.Env.Party == nil {
		return
	}
	if int(slot) >= constants.PartySize {
		for i := 0; i < constants.PartySize; i++ {
			mon := &ctx.Env.Party.Mons[i]
			if mon.Box.Species != constants.SpeciesNone && !mon.Box.IsEgg && mon.HP != 0 {
				mon.Status = status1
			}
		}
		return
	}
	ctx.Env.Party.Mons[slot].Status = status1
}

// NativeSetKO deja a 0 PS el slot indicado del equipo (PBH: Script_SetKO).
func (ctx *ScriptContext) NativeSetKO() {
	slot := ctx.varGet(ctx.ScriptReadHalfword())
	if ctx.RequestEffects(ScreffV1 | ScreffSave) {
		return
	}
	if ctx.Env == nil || ctx.Env.Party == nil || int(slot) >= constants.PartySize {
		return
	}
	ctx.Env.Party.Mons[slot].HP = 0
}
