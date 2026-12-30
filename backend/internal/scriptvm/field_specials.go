// PBH Ref: src/field_specials.c, include/field_specials.h (specials núcleo de overworld Emerald)
// --- cuidado revisar por ser implementacion de IA
package scriptvm

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
	"github.com/F4nk1/pokemno/backend/internal/mon/storage"
	"github.com/F4nk1/pokemno/backend/internal/world/mapgrid"
	"github.com/F4nk1/pokemno/backend/internal/world/movement"
)

func registerFieldSpecials(reg *HandlerRegistry) {
	reg.RegisterSpecial(SpecialSavePlayerParty, func(ctx *ScriptContext) uint16 { ctx.SpecialSavePlayerParty(); return 0 })
	reg.RegisterSpecial(SpecialLoadPlayerParty, func(ctx *ScriptContext) uint16 { ctx.SpecialLoadPlayerParty(); return 0 })
	reg.RegisterSpecial(SpecialLoadWallyZigzagoon, func(ctx *ScriptContext) uint16 { ctx.SpecialLoadWallyZigzagoon(); return 0 })

	reg.RegisterSpecial(SpecialSpecialBeginCyclingRoadChallenge, func(ctx *ScriptContext) uint16 { ctx.SpecialBeginCyclingRoadChallenge(); return 0 })
	reg.RegisterSpecial(SpecialGetPlayerAvatarBike, func(ctx *ScriptContext) uint16 { return ctx.SpecialGetPlayerAvatarBike() })
	reg.RegisterSpecial(SpecialFinishCyclingRoadChallenge, func(ctx *ScriptContext) uint16 { ctx.SpecialFinishCyclingRoadChallenge(); return 0 })
	reg.RegisterSpecial(SpecialGetRecordedCyclingRoadResults, func(ctx *ScriptContext) uint16 { return ctx.SpecialGetRecordedCyclingRoadResults() })

	reg.RegisterSpecial(SpecialSetSSTidalFlag, func(ctx *ScriptContext) uint16 {
		if ws := ctx.world(); ws != nil {
			ws.FlagSet(constants.FlagSysCruiseMode)
		}
		return 0
	})
	reg.RegisterSpecial(SpecialResetSSTidalFlag, func(ctx *ScriptContext) uint16 {
		if ws := ctx.world(); ws != nil {
			ws.FlagClear(constants.FlagSysCruiseMode)
		}
		return 0
	})

	reg.RegisterSpecial(SpecialMauvilleGymSetDefaultBarriers, func(ctx *ScriptContext) uint16 { ctx.SpecialMauvilleGymSetDefaultBarriers(); return 0 })
	reg.RegisterSpecial(SpecialMauvilleGymPressSwitch, func(ctx *ScriptContext) uint16 { ctx.SpecialMauvilleGymPressSwitch(); return 0 })
	reg.RegisterSpecial(SpecialMauvilleGymDeactivatePuzzle, func(ctx *ScriptContext) uint16 { ctx.SpecialMauvilleGymDeactivatePuzzle(); return 0 })
	reg.RegisterSpecial(SpecialPetalburgGymSlideOpenRoomDoors, func(ctx *ScriptContext) uint16 { ctx.SpecialPetalburgGymUnlockRoomDoors(); return 0 })
	reg.RegisterSpecial(SpecialPetalburgGymUnlockRoomDoors, func(ctx *ScriptContext) uint16 { ctx.SpecialPetalburgGymUnlockRoomDoors(); return 0 })

	reg.RegisterSpecial(SpecialStorePlayerCoordsInVars, func(ctx *ScriptContext) uint16 { ctx.SpecialStorePlayerCoordsInVars(); return 0 })
	reg.RegisterSpecial(SpecialGetPlayerTrainerIdOnesDigit, func(ctx *ScriptContext) uint16 { return ctx.SpecialGetPlayerTrainerIDOnesDigit() })
	reg.RegisterSpecial(SpecialGetPlayerBigGuyGirlString, func(ctx *ScriptContext) uint16 { ctx.SpecialGetPlayerBigGuyGirlString(); return 0 })
	reg.RegisterSpecial(SpecialGetRivalSonDaughterString, func(ctx *ScriptContext) uint16 { ctx.SpecialGetRivalSonDaughterString(); return 0 })
	reg.RegisterSpecial(SpecialGetBattleOutcome, func(ctx *ScriptContext) uint16 {
		if ws := ctx.world(); ws != nil {
			return ws.SpecialVarResult
		}
		return 0
	})
	reg.RegisterSpecial(SpecialSetHiddenItemFlag, func(ctx *ScriptContext) uint16 {
		if ws := ctx.world(); ws != nil {
			ws.FlagSet(constants.FlagID(ws.SpecialVar0x8004))
		}
		return 0
	})
	reg.RegisterSpecial(SpecialGetWeekCount, func(ctx *ScriptContext) uint16 { return ctx.SpecialGetWeekCount() })
	reg.RegisterSpecial(SpecialGetLeadMonFriendshipScore, func(ctx *ScriptContext) uint16 { return ctx.SpecialGetLeadMonFriendshipScore() })
	reg.RegisterSpecial(SpecialSetTrickHouseNuggetFlag, func(ctx *ScriptContext) uint16 {
		if ws := ctx.world(); ws != nil {
			ws.FlagSet(constants.FlagHiddenItemTrickHouseNugget)
		}
		return 0
	})
	reg.RegisterSpecial(SpecialResetTrickHouseNuggetFlag, func(ctx *ScriptContext) uint16 {
		if ws := ctx.world(); ws != nil {
			ws.FlagClear(constants.FlagHiddenItemTrickHouseNugget)
		}
		return 0
	})

	reg.RegisterSpecial(SpecialCheckLeadMonCool, func(ctx *ScriptContext) uint16 { return ctx.checkLeadMonContestStat(0) })
	reg.RegisterSpecial(SpecialCheckLeadMonBeauty, func(ctx *ScriptContext) uint16 { return ctx.checkLeadMonContestStat(1) })
	reg.RegisterSpecial(SpecialCheckLeadMonCute, func(ctx *ScriptContext) uint16 { return ctx.checkLeadMonContestStat(2) })
	reg.RegisterSpecial(SpecialCheckLeadMonSmart, func(ctx *ScriptContext) uint16 { return ctx.checkLeadMonContestStat(3) })
	reg.RegisterSpecial(SpecialCheckLeadMonTough, func(ctx *ScriptContext) uint16 { return ctx.checkLeadMonContestStat(4) })

	reg.RegisterSpecial(SpecialIsGrassTypeInParty, func(ctx *ScriptContext) uint16 { ctx.SpecialIsGrassTypeInParty(); return 0 })
	reg.RegisterSpecial(SpecialFoundAbandonedShipRoom1Key, func(ctx *ScriptContext) uint16 {
		return ctx.foundAbandonedShipKey(constants.ItemRm1Key, constants.FlagHiddenItemAbandonedShipRm1Key)
	})
	reg.RegisterSpecial(SpecialFoundAbandonedShipRoom2Key, func(ctx *ScriptContext) uint16 {
		return ctx.foundAbandonedShipKey(constants.ItemRm2Key, constants.FlagHiddenItemAbandonedShipRm2Key)
	})
	reg.RegisterSpecial(SpecialFoundAbandonedShipRoom4Key, func(ctx *ScriptContext) uint16 {
		return ctx.foundAbandonedShipKey(constants.ItemRm4Key, constants.FlagHiddenItemAbandonedShipRm4Key)
	})
	reg.RegisterSpecial(SpecialFoundAbandonedShipRoom6Key, func(ctx *ScriptContext) uint16 {
		return ctx.foundAbandonedShipKey(constants.ItemRm6Key, constants.FlagHiddenItemAbandonedShipRm6Key)
	})
	reg.RegisterSpecial(SpecialFoundBlackGlasses, func(ctx *ScriptContext) uint16 {
		if ws := ctx.world(); ws != nil {
			return boolToU16(ws.FlagGet(constants.FlagHiddenItemRoute116BlackGlasses))
		}
		return 0
	})

	reg.RegisterSpecial(SpecialLeadMonHasEffortRibbon, func(ctx *ScriptContext) uint16 { return ctx.SpecialLeadMonHasEffortRibbon() })
	reg.RegisterSpecial(SpecialGiveLeadMonEffortRibbon, func(ctx *ScriptContext) uint16 { ctx.SpecialGiveLeadMonEffortRibbon(); return 0 })
	reg.RegisterSpecial(SpecialSpecialAreLeadMonEVsMaxedOut, func(ctx *ScriptContext) uint16 { return ctx.SpecialAreLeadMonEVsMaxedOut() })
	reg.RegisterSpecial(SpecialTryUpdateRusturfTunnelState, func(ctx *ScriptContext) uint16 { return ctx.SpecialTryUpdateRusturfTunnelState() })
	reg.RegisterSpecial(SpecialIsStarterInParty, func(ctx *ScriptContext) uint16 { return ctx.SpecialIsStarterInParty() })
	reg.RegisterSpecial(SpecialScriptCheckFreePokemonStorageSpace, func(ctx *ScriptContext) uint16 { return ctx.SpecialCheckFreePokemonStorageSpace() })
	reg.RegisterSpecial(SpecialSetRoute119Weather, func(ctx *ScriptContext) uint16 {
		if ws := ctx.world(); ws != nil {
			ws.SetSavedWeatherFromMapWeather(constants.WeatherRoute119Cycle)
		}
		return 0
	})
	reg.RegisterSpecial(SpecialSetRoute123Weather, func(ctx *ScriptContext) uint16 {
		if ws := ctx.world(); ws != nil {
			ws.SetSavedWeatherFromMapWeather(constants.WeatherRoute123Cycle)
		}
		return 0
	})
	reg.RegisterSpecial(SpecialScriptGetPartyMonSpecies, func(ctx *ScriptContext) uint16 { return ctx.SpecialGetPartyMonSpecies() })
	reg.RegisterSpecial(SpecialSetPacifidlogTMReceivedDay, func(ctx *ScriptContext) uint16 { return ctx.SpecialSetPacifidlogTMReceivedDay() })
	reg.RegisterSpecial(SpecialGetDaysUntilPacifidlogTMAvailable, func(ctx *ScriptContext) uint16 { return ctx.SpecialGetDaysUntilPacifidlogTMAvailable() })
	reg.RegisterSpecial(SpecialMonOTNameNotPlayer, func(ctx *ScriptContext) uint16 { return ctx.SpecialMonOTNameNotPlayer() })
	reg.RegisterSpecial(SpecialIsBadEggInParty, func(ctx *ScriptContext) uint16 { return ctx.SpecialIsBadEggInParty() })
	reg.RegisterSpecial(SpecialBufferVarsForIVRater, func(ctx *ScriptContext) uint16 { ctx.SpecialBufferVarsForIVRater(); return 0 })
	reg.RegisterSpecial(SpecialDoDeoxysRockInteraction, func(ctx *ScriptContext) uint16 { ctx.SpecialDoDeoxysRockInteraction(); return 0 })
	reg.RegisterSpecial(SpecialSetDeoxysRockPalette, func(ctx *ScriptContext) uint16 { return 0 })
	reg.RegisterSpecial(SpecialCreateAbnormalWeatherEvent, func(ctx *ScriptContext) uint16 {
		if ws := ctx.world(); ws != nil && ctx.Env != nil && ctx.Env.RNG != nil {
			loc := uint16(1 + ctx.Env.RNG.Random()%8)
			ws.VarSet(constants.VarAbnormalWeatherLocation, loc)
		}
		return 0
	})
	reg.RegisterSpecial(SpecialGetAbnormalWeatherMapNameAndType, func(ctx *ScriptContext) uint16 {
		if ws := ctx.world(); ws != nil {
			loc := ws.VarGet(constants.VarAbnormalWeatherLocation)
			return boolToU16(loc != 0)
		}
		return 0
	})

	// Club de Fans de Calagua
	reg.RegisterSpecial(SpecialSetPlayerGotFirstFans, func(ctx *ScriptContext) uint16 { ctx.SpecialSetPlayerGotFirstFans(); return 0 })
	reg.RegisterSpecial(SpecialGetNumFansOfPlayerInTrainerFanClub, func(ctx *ScriptContext) uint16 { return ctx.SpecialGetNumFansOfPlayer() })
	reg.RegisterSpecial(SpecialIsFanClubMemberFanOfPlayer, func(ctx *ScriptContext) uint16 { return ctx.SpecialIsFanClubMemberFanOfPlayer() })
	reg.RegisterSpecial(SpecialScriptTryGainNewFanFromCounter, func(ctx *ScriptContext) uint16 { return ctx.SpecialTryGainNewFanFromCounter() })
}

// --- Equipo temporal (Wally tutorial / Battle Frontier) ---

// SpecialSavePlayerParty guarda una copia del equipo del jugador (PBH: SavePlayerParty).
func (ctx *ScriptContext) SpecialSavePlayerParty() {
	if ctx.Env == nil || ctx.Env.Party == nil {
		return
	}
	ctx.Env.Party.CalculateCount()
	ctx.Env.SavedPlayerParty = ctx.Env.Party.Mons
	ctx.Env.SavedPlayerPartyCount = ctx.Env.Party.Count
	ctx.Env.HasSavedParty = true
}

// SpecialLoadPlayerParty restaura el equipo guardado por SavePlayerParty (PBH: LoadPlayerParty).
func (ctx *ScriptContext) SpecialLoadPlayerParty() {
	if ctx.Env == nil || ctx.Env.Party == nil || !ctx.Env.HasSavedParty {
		return
	}
	ctx.Env.Party.Mons = ctx.Env.SavedPlayerParty
	ctx.Env.Party.Count = ctx.Env.SavedPlayerPartyCount
	ctx.Env.HasSavedParty = false
}

// SpecialLoadWallyZigzagoon sustituye temporalmente el equipo por el Zigzagoon nv.7 de Blasco (PBH: LoadWallyZigzagoon).
func (ctx *ScriptContext) SpecialLoadWallyZigzagoon() {
	if ctx.Env == nil || ctx.Env.Party == nil {
		return
	}
	ctx.Env.Party.Mons = [constants.PartySize]entity.Pokemon{}
	entity.CreateRandomMon(ctx.Env.RNG, ctx.Env.Snapshot, ctx.Env.CreateContext(), &ctx.Env.Party.Mons[0], constants.SpeciesZigzagoon, 7)
	ctx.Env.Party.Count = 1
}

// --- Camino de Bicis (Cycling Road) ---

// SpecialBeginCyclingRoadChallenge inicia el reto de tiempo/colisiones del Camino de Bicis (PBH: Special_BeginCyclingRoadChallenge).
func (ctx *ScriptContext) SpecialBeginCyclingRoadChallenge() {
	if ctx.Env == nil {
		return
	}
	ctx.Env.CyclingRoadStartTicks = 0
	ctx.Env.CyclingRoadCollisions = 0
	if ctx.Env.Movement != nil {
		ctx.Env.Movement.BikeCyclingChallenge = true
		ctx.Env.Movement.BikeCollisions = 0
	}
}

// SpecialGetPlayerAvatarBike devuelve 0 (a pie), 1 (Bici Carrera) o 2 (Bici Acrobática) (PBH: GetPlayerAvatarBike).
func (ctx *ScriptContext) SpecialGetPlayerAvatarBike() uint16 {
	if ctx.Env == nil || ctx.Env.Movement == nil {
		return 0
	}
	flags := ctx.Env.Movement.PlayerAvatar.Flags
	if (flags & movement.PlayerAvatarFlagAcroBike) != 0 {
		return 2
	}
	if (flags & movement.PlayerAvatarFlagMachBike) != 0 {
		return 1
	}
	return 0
}

// SpecialFinishCyclingRoadChallenge finaliza el reto y actualiza VarCyclingRoadRecordCollisions/Time (PBH: FinishCyclingRoadChallenge).
func (ctx *ScriptContext) SpecialFinishCyclingRoadChallenge() {
	if ctx.Env == nil || ctx.Env.World == nil {
		return
	}
	collisions := ctx.Env.CyclingRoadCollisions
	if ctx.Env.Movement != nil {
		collisions = ctx.Env.Movement.BikeCollisions
		ctx.Env.Movement.BikeCyclingChallenge = false
	}
	ws := ctx.Env.World
	ws.SpecialVar0x8004 = uint16(collisions)
	ws.SpecialVar0x8005 = uint16(ctx.Env.CyclingRoadStartTicks)
	prevCol := ws.VarGet(constants.VarCyclingRoadRecordCollisions)
	if prevCol == 0 || uint16(collisions) < prevCol {
		ws.VarSet(constants.VarCyclingRoadRecordCollisions, uint16(collisions))
		ws.VarSet(constants.VarCyclingRoadRecordTimeL, uint16(ctx.Env.CyclingRoadStartTicks&0xFFFF))
		ws.VarSet(constants.VarCyclingRoadRecordTimeH, uint16(ctx.Env.CyclingRoadStartTicks>>16))
	}
}

// SpecialGetRecordedCyclingRoadResults consulta el mejor récord guardado (PBH: GetRecordedCyclingRoadResults).
func (ctx *ScriptContext) SpecialGetRecordedCyclingRoadResults() uint16 {
	ws := ctx.world()
	if ws == nil {
		return 0
	}
	col := ws.VarGet(constants.VarCyclingRoadRecordCollisions)
	if col == 0 {
		return 0
	}
	ws.SpecialVar0x8004 = col
	ws.SpecialVar0x8005 = ws.VarGet(constants.VarCyclingRoadRecordTimeL)
	return 1
}

// --- Gimnasios Malvalona y Petalia ---

// SpecialMauvilleGymSetDefaultBarriers inicializa el estado por defecto de las barreras eléctricas (PBH: MauvilleGymSetDefaultBarriers).
func (ctx *ScriptContext) SpecialMauvilleGymSetDefaultBarriers() {
	if ws := ctx.world(); ws != nil {
		ws.VarSet(constants.VarMauvilleGymState, 0)
	}
}

// SpecialMauvilleGymPressSwitch alterna la máscara de interruptores del Gimnasio de Malvalona (PBH: MauvilleGymPressSwitch).
func (ctx *ScriptContext) SpecialMauvilleGymPressSwitch() {
	ws := ctx.world()
	if ws == nil {
		return
	}
	switchID := ws.SpecialVar0x8004
	if switchID < 4 {
		stateVal := ws.VarGet(constants.VarMauvilleGymState)
		ws.VarSet(constants.VarMauvilleGymState, stateVal^(1<<switchID))
	}
}

// SpecialMauvilleGymDeactivatePuzzle desactiva todas las barreras eléctricas tras vencer a Erico (PBH: MauvilleGymDeactivatePuzzle).
func (ctx *ScriptContext) SpecialMauvilleGymDeactivatePuzzle() {
	if ws := ctx.world(); ws != nil {
		ws.FlagSet(constants.FlagMauvilleGymBarriersState)
	}
}

// SpecialPetalburgGymUnlockRoomDoors marca las puertas de la sala actual del Gimnasio de Petalia como desbloqueadas.
func (ctx *ScriptContext) SpecialPetalburgGymUnlockRoomDoors() {
	if ws := ctx.world(); ws != nil {
		ws.VarSet(constants.VarPetalburgGymState, ws.VarGet(constants.VarPetalburgGymState)+1)
	}
}

// --- Utilidades de overworld, equipo y estadísticas ---

// SpecialStorePlayerCoordsInVars guarda X en SpecialVar0x8004 e Y en SpecialVar0x8005 (PBH: StorePlayerCoordsInVars).
func (ctx *ScriptContext) SpecialStorePlayerCoordsInVars() {
	if ctx.Env == nil || ctx.Env.Movement == nil || ctx.Env.World == nil {
		return
	}
	x, y := ctx.Env.Movement.PlayerGetDestCoords()
	ctx.Env.World.SpecialVar0x8004 = uint16(x - mapgrid.MapOffset)
	ctx.Env.World.SpecialVar0x8005 = uint16(y - mapgrid.MapOffset)
}

// SpecialGetPlayerTrainerIDOnesDigit devuelve el último dígito decimal del TID del jugador (PBH: GetPlayerTrainerIdOnesDigit).
func (ctx *ScriptContext) SpecialGetPlayerTrainerIDOnesDigit() uint16 {
	if ctx.Env == nil || ctx.Env.Profile == nil {
		return 0
	}
	return uint16(ctx.Env.Profile.TrainerID() & 0xFFFF % 10)
}

// SpecialGetPlayerBigGuyGirlString copia "big guy"/"big girl" en StringVars[0] (PBH: GetPlayerBigGuyGirlString).
func (ctx *ScriptContext) SpecialGetPlayerBigGuyGirlString() {
	if ctx.Env != nil && ctx.Env.Profile != nil && ctx.Env.Profile.PlayerGender() == constants.TrainerGenderFemale {
		ctx.setStringVar(0, "big girl")
		return
	}
	ctx.setStringVar(0, "big guy")
}

// SpecialGetRivalSonDaughterString copia "son"/"daughter" según género opuesto al jugador (PBH: GetRivalSonDaughterString).
func (ctx *ScriptContext) SpecialGetRivalSonDaughterString() {
	if ctx.Env != nil && ctx.Env.Profile != nil && ctx.Env.Profile.PlayerGender() == constants.TrainerGenderFemale {
		ctx.setStringVar(0, "son")
		return
	}
	ctx.setStringVar(0, "daughter")
}

// SpecialGetWeekCount devuelve semanas transcurridas en RTC / 7 (PBH: GetWeekCount).
func (ctx *ScriptContext) SpecialGetWeekCount() uint16 {
	if ctx.Env == nil || ctx.Env.Clock == nil {
		return 0
	}
	return uint16(ctx.Env.Clock.RtcGetLocalDayCount() / 7)
}

func (ctx *ScriptContext) leadMon() *entity.Pokemon {
	if ctx.Env == nil || ctx.Env.Party == nil {
		return nil
	}
	for i := 0; i < constants.PartySize; i++ {
		sp := ctx.Env.Party.Mons[i].Box.SpeciesOrEgg()
		if sp != constants.SpeciesNone && sp != constants.SpeciesEgg {
			return &ctx.Env.Party.Mons[i]
		}
	}
	return nil
}

// SpecialGetLeadMonFriendshipScore clasifica la amistad del líder en tramos 0..6 (PBH: GetLeadMonFriendshipScore).
func (ctx *ScriptContext) SpecialGetLeadMonFriendshipScore() uint16 {
	mon := ctx.leadMon()
	if mon == nil {
		return 0
	}
	f := mon.Box.Friendship
	switch {
	case f == 255:
		return 6
	case f >= 200:
		return 5
	case f >= 150:
		return 4
	case f >= 100:
		return 3
	case f >= 50:
		return 2
	case f >= 1:
		return 1
	default:
		return 0
	}
}

func (ctx *ScriptContext) checkLeadMonContestStat(stat int) uint16 {
	mon := ctx.leadMon()
	if mon == nil {
		return 0
	}
	var val uint8
	switch stat {
	case 0:
		val = mon.Box.Cool
	case 1:
		val = mon.Box.Beauty
	case 2:
		val = mon.Box.Cute
	case 3:
		val = mon.Box.Smart
	case 4:
		val = mon.Box.Tough
	}
	return boolToU16(val >= 200)
}

// SpecialIsGrassTypeInParty fija SpecialVarResult = 1 si algún Pokémon del equipo es tipo Planta (PBH: IsGrassTypeInParty).
func (ctx *ScriptContext) SpecialIsGrassTypeInParty() {
	if ctx.Env == nil || ctx.Env.Party == nil || ctx.Env.Snapshot == nil {
		ctx.setResult(0)
		return
	}
	for i := 0; i < constants.PartySize; i++ {
		sp := ctx.Env.Party.Mons[i].Box.SpeciesOrEgg()
		if sp == constants.SpeciesNone || sp == constants.SpeciesEgg {
			continue
		}
		if entity.IsSpeciesOfType(ctx.Env.Snapshot, sp, constants.TypeGrass) {
			ctx.setResult(1)
			return
		}
	}
	ctx.setResult(0)
}

func (ctx *ScriptContext) foundAbandonedShipKey(item constants.Item, hiddenFlag constants.FlagID) uint16 {
	if ctx.Env != nil && ctx.Env.Bag != nil && ctx.Env.Bag.CheckHasItem(item, 1, ctx.Env.BagCtx) {
		return 1
	}
	if ws := ctx.world(); ws != nil && ws.FlagGet(hiddenFlag) {
		return 1
	}
	return 0
}

// SpecialLeadMonHasEffortRibbon comprueba si el líder tiene la Cinta Esfuerzo (PBH: LeadMonHasEffortRibbon).
func (ctx *ScriptContext) SpecialLeadMonHasEffortRibbon() uint16 {
	mon := ctx.leadMon()
	if mon == nil {
		return 0
	}
	return boolToU16(mon.Box.EffortRibbon)
}

// SpecialGiveLeadMonEffortRibbon otorga la Cinta Esfuerzo al líder (PBH: GiveLeadMonEffortRibbon).
func (ctx *ScriptContext) SpecialGiveLeadMonEffortRibbon() {
	if mon := ctx.leadMon(); mon != nil {
		mon.Box.EffortRibbon = true
	}
}

// SpecialAreLeadMonEVsMaxedOut comprueba si el líder alcanza >= 510 EVs totales (PBH: Special_AreLeadMonEVsMaxedOut).
func (ctx *ScriptContext) SpecialAreLeadMonEVsMaxedOut() uint16 {
	mon := ctx.leadMon()
	if mon == nil {
		return 0
	}
	total := 0
	for _, ev := range mon.Box.EVs {
		total += int(ev)
	}
	return boolToU16(total >= int(constants.MaxTotalEVs))
}

// SpecialTryUpdateRusturfTunnelState avanza el estado del Túnel Fervergal si ambas rocas fueron rotas
// (PBH: TryUpdateRusturfTunnelState).
func (ctx *ScriptContext) SpecialTryUpdateRusturfTunnelState() uint16 {
	ws := ctx.world()
	if ws == nil {
		return 0
	}
	if ws.FlagGet(constants.FlagHideRusturfTunnelRock1) && ws.FlagGet(constants.FlagHideRusturfTunnelRock2) {
		ws.VarSet(constants.VarRusturfTunnelState, 5)
		return 1
	}
	return 0
}

// SpecialIsStarterInParty devuelve 1 si el jugador lleva su inicial elegido (Treecko/Torchic/Mudkip) (PBH: IsStarterInParty).
func (ctx *ScriptContext) SpecialIsStarterInParty() uint16 {
	if ctx.Env == nil || ctx.Env.Party == nil || ctx.Env.World == nil {
		return 0
	}
	starters := [3]constants.SpeciesID{constants.SpeciesTreecko, constants.SpeciesTorchic, constants.SpeciesMudkip}
	choice := ctx.Env.World.VarGet(constants.VarStarterMon)
	if choice >= 3 {
		return 0
	}
	target := starters[choice]
	for i := 0; i < constants.PartySize; i++ {
		if ctx.Env.Party.Mons[i].Box.SpeciesOrEgg() == target {
			return 1
		}
	}
	return 0
}

// SpecialCheckFreePokemonStorageSpace devuelve 1 si hay al menos un hueco libre en el equipo o en alguna caja del PC.
func (ctx *ScriptContext) SpecialCheckFreePokemonStorageSpace() uint16 {
	if ctx.Env == nil {
		return 0
	}
	if ctx.Env.Party != nil {
		ctx.Env.Party.CalculateCount()
		if int(ctx.Env.Party.Count) < constants.PartySize {
			return 1
		}
	}
	if ctx.Env.Storage != nil {
		for b := 0; b < storage.TotalBoxesCount; b++ {
			for p := 0; p < storage.InBoxCount; p++ {
				if !ctx.Env.Storage.Boxes[b][p].HasSpecies {
					return 1
				}
			}
		}
	}
	return 0
}

// SpecialGetPartyMonSpecies devuelve la especie del slot en SpecialVar0x8004 (PBH: ScriptGetPartyMonSpecies).
func (ctx *ScriptContext) SpecialGetPartyMonSpecies() uint16 {
	if ctx.Env == nil || ctx.Env.Party == nil || ctx.Env.World == nil {
		return uint16(constants.SpeciesNone)
	}
	idx := int(ctx.Env.World.SpecialVar0x8004)
	if idx >= constants.PartySize {
		return uint16(constants.SpeciesNone)
	}
	return uint16(ctx.Env.Party.Mons[idx].Box.SpeciesOrEgg())
}

// SpecialSetPacifidlogTMReceivedDay guarda el día actual para el contador semanal de MT en Pueblo Oromar.
func (ctx *ScriptContext) SpecialSetPacifidlogTMReceivedDay() uint16 {
	if ctx.Env == nil || ctx.Env.Clock == nil || ctx.Env.World == nil {
		return 0
	}
	day := uint16(ctx.Env.Clock.RtcGetLocalDayCount())
	ctx.Env.World.VarSet(constants.VarPacifidlogTMReceivedDay, day)
	return day
}

// SpecialGetDaysUntilPacifidlogTMAvailable devuelve los días restantes hasta la próxima MT de Pueblo Oromar.
func (ctx *ScriptContext) SpecialGetDaysUntilPacifidlogTMAvailable() uint16 {
	if ctx.Env == nil || ctx.Env.Clock == nil || ctx.Env.World == nil {
		return 0
	}
	cur := int32(ctx.Env.Clock.RtcGetLocalDayCount())
	prev := int32(ctx.Env.World.VarGet(constants.VarPacifidlogTMReceivedDay))
	diff := cur - prev
	if diff < 0 || diff >= 7 {
		return 0
	}
	return uint16(7 - diff)
}

// SpecialMonOTNameNotPlayer devuelve 1 si el Pokémon en SpecialVar0x8004 no tiene el OT del jugador.
func (ctx *ScriptContext) SpecialMonOTNameNotPlayer() uint16 {
	if ctx.Env == nil || ctx.Env.Party == nil || ctx.Env.World == nil || ctx.Env.Profile == nil {
		return 0
	}
	idx := int(ctx.Env.World.SpecialVar0x8004)
	if idx >= constants.PartySize {
		return 0
	}
	mon := &ctx.Env.Party.Mons[idx]
	return boolToU16(mon.Box.OTName != ctx.Env.Profile.PlayerName() || mon.Box.OTID != ctx.Env.Profile.TrainerID())
}

// SpecialIsBadEggInParty devuelve 1 si existe algún Huevo Malo en el equipo (PBH: IsBadEggInParty).
func (ctx *ScriptContext) SpecialIsBadEggInParty() uint16 {
	if ctx.Env == nil || ctx.Env.Party == nil {
		return 0
	}
	for i := 0; i < constants.PartySize; i++ {
		if ctx.Env.Party.Mons[i].Box.IsBadEgg {
			return 1
		}
	}
	return 0
}

// SpecialBufferVarsForIVRater evalúa los IVs del Pokémon en SpecialVar0x8004 (PBH: BufferVarsForIVRater).
// SpecialVar0x8005 = tramo de suma total (0..3), SpecialVar0x8006 = stat más alto (0..5), SpecialVar0x8007 = tramo del stat más alto (0..3).
func (ctx *ScriptContext) SpecialBufferVarsForIVRater() {
	if ctx.Env == nil || ctx.Env.Party == nil || ctx.Env.World == nil {
		return
	}
	idx := int(ctx.Env.World.SpecialVar0x8004)
	if idx >= constants.PartySize {
		return
	}
	ivs := ctx.Env.Party.Mons[idx].Box.IVs
	sum := 0
	bestStat := 0
	bestVal := uint8(0)
	for i := 0; i < int(constants.NumStats); i++ {
		sum += int(ivs[i])
		if ivs[i] > bestVal {
			bestVal = ivs[i]
			bestStat = i
		}
	}
	var sumTier uint16
	switch {
	case sum <= 90:
		sumTier = 0
	case sum <= 120:
		sumTier = 1
	case sum <= 150:
		sumTier = 2
	default:
		sumTier = 3
	}
	var statTier uint16
	switch {
	case bestVal <= 15:
		statTier = 0
	case bestVal <= 25:
		statTier = 1
	case bestVal <= 30:
		statTier = 2
	default:
		statTier = 3
	}
	ctx.Env.World.SpecialVar0x8005 = sumTier
	ctx.Env.World.SpecialVar0x8006 = uint16(bestStat)
	ctx.Env.World.SpecialVar0x8007 = statTier
}

// SpecialDoDeoxysRockInteraction avanza el puzle del triángulo de Deoxys en Isla Origen (PBH: DoDeoxysRockInteraction).
func (ctx *ScriptContext) SpecialDoDeoxysRockInteraction() {
	if ctx.Env == nil {
		return
	}
	const maxDeoxysLevel = 10
	if ctx.Env.DeoxysRockLevel >= maxDeoxysLevel {
		ctx.setResult(3) // encuentro con Deoxys listo
		return
	}
	ctx.Env.DeoxysRockLevel++
	ctx.Env.DeoxysRockStepCount = 0
	ctx.setResult(1) // roca movida a siguiente posición
}

// --- Club de Fans de Ciudad Calagua (PBH: TrainerFanClub en src/field_specials.c) ---

// SpecialSetPlayerGotFirstFans inicializa los 3 fans iniciales tras recibir el primer reconocimiento.
func (ctx *ScriptContext) SpecialSetPlayerGotFirstFans() {
	if ws := ctx.world(); ws != nil {
		ws.VarSet(constants.VarLilycoveFanClubState, ws.VarGet(constants.VarLilycoveFanClubState)|0x07)
	}
}

// SpecialGetNumFansOfPlayer cuenta los bits activos en el registro de fans de Calagua (0..8).
func (ctx *ScriptContext) SpecialGetNumFansOfPlayer() uint16 {
	ws := ctx.world()
	if ws == nil {
		return 0
	}
	mask := ws.VarGet(constants.VarLilycoveFanClubState) & 0xFF
	count := uint16(0)
	for i := uint(0); i < 8; i++ {
		if (mask & (1 << i)) != 0 {
			count++
		}
	}
	return count
}

// SpecialIsFanClubMemberFanOfPlayer comprueba si el miembro en SpecialVar0x8004 es fan del jugador.
func (ctx *ScriptContext) SpecialIsFanClubMemberFanOfPlayer() uint16 {
	ws := ctx.world()
	if ws == nil {
		return 0
	}
	member := ws.SpecialVar0x8004
	if member >= 8 {
		return 0
	}
	return boolToU16((ws.VarGet(constants.VarLilycoveFanClubState) & (1 << member)) != 0)
}

// SpecialTryGainNewFanFromCounter añade el primer miembro que aún no es fan del jugador.
func (ctx *ScriptContext) SpecialTryGainNewFanFromCounter() uint16 {
	ws := ctx.world()
	if ws == nil {
		return 0
	}
	mask := ws.VarGet(constants.VarLilycoveFanClubState)
	for i := uint(0); i < 8; i++ {
		if (mask & (1 << i)) == 0 {
			ws.VarSet(constants.VarLilycoveFanClubState, mask|(1<<i))
			return uint16(i)
		}
	}
	return 0xFF
}
