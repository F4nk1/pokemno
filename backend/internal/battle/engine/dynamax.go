// PBH Ref: include/battle_dynamax.h, src/battle_dynamax.c
// Nota: los 5 comandos nativos BS_* declarados en include/battle_dynamax.h se implementan en M3 junto a battle_script_commands.c.
package engine

import (
	"github.com/F4nk1/pokemno/backend/internal/battle/state"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/mathutil"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
)

// DynamaxTurnsCount es la duración estándar de Dynamax en turnos (PBH: #define DYNAMAX_TURNS_COUNT 3 en include/battle_dynamax.h:4).
const DynamaxTurnsCount = 3

// GMaxMoveEntry relaciona una especie Gigantamax y un tipo de movimiento con su movimiento G-Max exclusivo
// (PBH: struct GMaxMove en src/battle_dynamax.c:26-31).
type GMaxMoveEntry struct {
	Species  constants.SpeciesID
	MoveType constants.Type
	GMaxMove constants.Move
}

var gMaxMoveTable = [...]GMaxMoveEntry{
	{constants.SpeciesVenusaurGMax, constants.TypeGrass, constants.MoveGMaxVineLash},
	{constants.SpeciesBlastoiseGMax, constants.TypeWater, constants.MoveGMaxCannonade},
	{constants.SpeciesCharizardGMax, constants.TypeFire, constants.MoveGMaxWildfire},
	{constants.SpeciesButterfreeGMax, constants.TypeBug, constants.MoveGMaxBefuddle},
	{constants.SpeciesPikachuGMax, constants.TypeElectric, constants.MoveGMaxVoltCrash},
	{constants.SpeciesMeowthGMax, constants.TypeNormal, constants.MoveGMaxGoldRush},
	{constants.SpeciesMachampGMax, constants.TypeFighting, constants.MoveGMaxChiStrike},
	{constants.SpeciesGengarGMax, constants.TypeGhost, constants.MoveGMaxTerror},
	{constants.SpeciesKinglerGMax, constants.TypeWater, constants.MoveGMaxFoamBurst},
	{constants.SpeciesLaprasGMax, constants.TypeIce, constants.MoveGMaxResonance},
	{constants.SpeciesEeveeGMax, constants.TypeNormal, constants.MoveGMaxCuddle},
	{constants.SpeciesSnorlaxGMax, constants.TypeNormal, constants.MoveGMaxReplenish},
	{constants.SpeciesGarbodorGMax, constants.TypePoison, constants.MoveGMaxMalodor},
	{constants.SpeciesMelmetalGMax, constants.TypeSteel, constants.MoveGMaxMeltdown},
	{constants.SpeciesRillaboomGMax, constants.TypeGrass, constants.MoveGMaxDrumSolo},
	{constants.SpeciesCinderaceGMax, constants.TypeFire, constants.MoveGMaxFireball},
	{constants.SpeciesInteleonGMax, constants.TypeWater, constants.MoveGMaxHydrosnipe},
	{constants.SpeciesCorviknightGMax, constants.TypeFlying, constants.MoveGMaxWindRage},
	{constants.SpeciesOrbeetleGMax, constants.TypePsychic, constants.MoveGMaxGravitas},
	{constants.SpeciesDrednawGMax, constants.TypeWater, constants.MoveGMaxStonesurge},
	{constants.SpeciesCoalossalGMax, constants.TypeRock, constants.MoveGMaxVolcalith},
	{constants.SpeciesFlappleGMax, constants.TypeGrass, constants.MoveGMaxTartness},
	{constants.SpeciesAppletunGMax, constants.TypeGrass, constants.MoveGMaxSweetness},
	{constants.SpeciesSandacondaGMax, constants.TypeGround, constants.MoveGMaxSandblast},
	{constants.SpeciesToxtricityAmpedGMax, constants.TypeElectric, constants.MoveGMaxStunShock},
	{constants.SpeciesToxtricityLowKeyGMax, constants.TypeElectric, constants.MoveGMaxStunShock},
	{constants.SpeciesCentiskorchGMax, constants.TypeFire, constants.MoveGMaxCentiferno},
	{constants.SpeciesHattereneGMax, constants.TypeFairy, constants.MoveGMaxSmite},
	{constants.SpeciesGrimmsnarlGMax, constants.TypeDark, constants.MoveGMaxSnooze},
	{constants.SpeciesAlcremieGMax, constants.TypeFairy, constants.MoveGMaxFinale},
	{constants.SpeciesCopperajahGMax, constants.TypeSteel, constants.MoveGMaxSteelsurge},
	{constants.SpeciesDuraludonGMax, constants.TypeDragon, constants.MoveGMaxDepletion},
	{constants.SpeciesUrshifuSingleStrikeGMax, constants.TypeDark, constants.MoveGMaxOneBlow},
	{constants.SpeciesUrshifuRapidStrikeGMax, constants.TypeWater, constants.MoveGMaxRapidFlow},
}

// GMaxMoveTable devuelve una copia de solo lectura de la tabla sGMaxMoveTable (34 entradas).
func GMaxMoveTable() []GMaxMoveEntry {
	out := make([]GMaxMoveEntry, len(gMaxMoveTable))
	copy(out, gMaxMoveTable[:])
	return out
}

// CanDynamax comprueba si battler puede activar Dynamax (PBH: CanDynamax en src/battle_dynamax.c:72-121).
func (e *Engine) CanDynamax(battler constants.BattlerID) bool {
	s := e.S
	species := e.GetBattlerVisualSpecies(battler)
	holdEffect := e.GetBattlerHoldEffectIgnoreNegation(battler)

	if (s.BattleTypeFlags&constants.BattleTypeFirstBattle) != 0 && !s.IsOnPlayerSide(battler) {
		return false
	}

	pos := s.GetBattlerPosition(battler)
	if !e.BypassPlayerBagChecks && (pos == constants.BPositionPlayerLeft ||
		((s.BattleTypeFlags&constants.BattleTypeMulti) == 0 && pos == constants.BPositionPlayerRight)) {
		if s.PlayerBag == nil || !s.PlayerBag.CheckHasItem(constants.ItemDynamaxBand, 1, s.BagCtx) {
			return false
		}
		if s.BattleCfg.FlagDynamaxBattle == 0 || !e.worldFlagGet(s.BattleCfg.FlagDynamaxBattle) {
			return false
		}
	}

	baseSpecies := entity.GetBaseSpeciesID(s.Snap, species)
	if baseSpecies == constants.SpeciesZacian ||
		baseSpecies == constants.SpeciesZamazenta ||
		baseSpecies == constants.SpeciesEternatus {
		return false
	}

	if e.HasTrainerUsedGimmick(battler, state.GimmickDynamax) {
		return false
	}
	if !e.ShouldTrainerBattlerUseGimmick(battler, state.GimmickDynamax) {
		return false
	}
	if e.GetActiveGimmick(battler) != state.GimmickNone {
		return false
	}
	if !e.BypassPlayerBagChecks && (holdEffect == constants.HoldEffectZCrystal || holdEffect == constants.HoldEffectMegaStone) {
		return false
	}
	return true
}

// IsGigantamaxed devuelve true si battler está transformado en su forma Gigantamax (PBH: IsGigantamaxed).
func (e *Engine) IsGigantamaxed(battler constants.BattlerID) bool {
	s := e.S
	mon := s.GetBattlerMon(battler)
	if mon == nil || s.Snap == nil {
		return false
	}
	sp, ok := s.Snap.Species[s.BattleMons[battler].Species]
	return ok && sp.IsGigantamax && mon.Box.GigantamaxFactor
}

// ApplyDynamaxHPMultiplier multiplica HP y MaxHP del Pokémon de equipo por su multiplicador de Nivel Dynamax
// (PBH: ApplyDynamaxHPMultiplier en src/battle_dynamax.c:133-145).
func ApplyDynamaxHPMultiplier(mon *entity.Pokemon) {
	if mon == nil || mon.Box.Species == constants.SpeciesShedinja {
		return
	}
	mult := entity.GetDynamaxLevelHPMultiplier(uint32(mon.Box.DynamaxLevel), false)
	mon.HP = uint16(mathutil.UQ4_12ToInt(mathutil.UQ4_12(uint32(mon.HP)*uint32(mult)) + mathutil.UQ4_12Round))
	mon.MaxHP = uint16(mathutil.UQ4_12ToInt(mathutil.UQ4_12(uint32(mon.MaxHP)*uint32(mult)) + mathutil.UQ4_12Round))
}

// GetNonDynamaxHP devuelve el HP equivalente fuera de Dynamax (PBH: GetNonDynamaxHP en src/battle_dynamax.c:148-159).
func (e *Engine) GetNonDynamaxHP(battler constants.BattlerID) uint32 {
	s := e.S
	if e.GetActiveGimmick(battler) != state.GimmickDynamax || s.BattleMons[battler].Species == constants.SpeciesShedinja {
		return uint32(s.BattleMons[battler].HP)
	}
	mon := s.GetBattlerMon(battler)
	if mon == nil {
		return uint32(s.BattleMons[battler].HP)
	}
	mult := entity.GetDynamaxLevelHPMultiplier(uint32(mon.Box.DynamaxLevel), true)
	return mathutil.UQ4_12ToInt(mathutil.UQ4_12(uint32(s.BattleMons[battler].HP)*uint32(mult)) + mathutil.UQ4_12Round)
}

// GetNonDynamaxMaxHP devuelve el MaxHP equivalente fuera de Dynamax (PBH: GetNonDynamaxMaxHP en src/battle_dynamax.c:162-173).
func (e *Engine) GetNonDynamaxMaxHP(battler constants.BattlerID) uint32 {
	s := e.S
	if e.GetActiveGimmick(battler) != state.GimmickDynamax || s.BattleMons[battler].Species == constants.SpeciesShedinja {
		return uint32(s.BattleMons[battler].MaxHP)
	}
	mon := s.GetBattlerMon(battler)
	if mon == nil {
		return uint32(s.BattleMons[battler].MaxHP)
	}
	mult := entity.GetDynamaxLevelHPMultiplier(uint32(mon.Box.DynamaxLevel), true)
	return mathutil.UQ4_12ToInt(mathutil.UQ4_12(uint32(s.BattleMons[battler].MaxHP)*uint32(mult)) + mathutil.UQ4_12Round)
}

// ActivateDynamax activa Dynamax, elimina Sustituto y Choice lock, intenta Gigantamax y empuja BattleScript_DynamaxBegins
// (PBH: ActivateDynamax en src/battle_dynamax.c:176-195).
func (e *Engine) ActivateDynamax(battler constants.BattlerID) {
	s := e.S
	e.SetActiveGimmick(battler, state.GimmickDynamax)
	e.SetGimmickAsActivated(battler, state.GimmickDynamax)
	s.Struct.Dynamax.DynamaxTurns[battler] = DynamaxTurnsCount

	s.BattleMons[battler].Volatiles.Substitute = false
	s.Struct.ChoicedMove[battler] = constants.MoveNone

	if !s.BattleMons[battler].Volatiles.Transformed {
		e.TryBattleFormChange(battler, constants.FormChangeBattleGigantamax, e.GetBattlerAbility(battler))
	}
	s.EmitEvent(state.BattleEvent{Kind: state.EventGimmickActivate, Battler: battler, Gimmick: state.GimmickDynamax})
	e.BattleScriptPushCursorAndCallback(state.ScriptDynamaxBegins)
}

// UndoDynamax revierte el multiplicador de PS, desactiva GimmickDynamax y revierte Gigantamax si aplica
// (PBH: UndoDynamax en src/battle_dynamax.c:198-216).
func (e *Engine) UndoDynamax(battler constants.BattlerID) {
	s := e.S
	if e.GetActiveGimmick(battler) == state.GimmickDynamax {
		if mon := s.GetBattlerMon(battler); mon != nil {
			mult := entity.GetDynamaxLevelHPMultiplier(uint32(mon.Box.DynamaxLevel), true)
			hp := uint16(mathutil.UQ4_12ToInt(mathutil.UQ4_12(uint32(mon.HP)*uint32(mult)+1) + mathutil.UQ4_12Round))
			s.BattleMons[battler].HP = hp
			mon.HP = hp
			entity.CalculateMonStats(mon, s.Snap, s.BattleCfg)
			s.BattleMons[battler].MaxHP = mon.MaxHP
		}
	}
	e.SetActiveGimmick(battler, state.GimmickNone)
	if e.IsGigantamaxed(battler) {
		e.TryBattleFormChange(battler, constants.FormChangeEndBattle, e.GetBattlerAbility(battler))
	}
}

// IsMoveBlockedByMaxGuard indica si move es bloqueado por Maxibarrera pese a ignorar protección normal
// (PBH: IsMoveBlockedByMaxGuard en src/battle_dynamax.c:219-236).
func IsMoveBlockedByMaxGuard(move constants.Move) bool {
	switch move {
	case constants.MoveBlock,
		constants.MoveFlowerShield,
		constants.MoveGearUp,
		constants.MoveMagneticFlux,
		constants.MovePhantomForce,
		constants.MovePsychUp,
		constants.MoveShadowForce,
		constants.MoveTeatime,
		constants.MoveTransform:
		return true
	default:
		return false
	}
}

func (e *Engine) getTypeBasedMaxMove(battler constants.BattlerID, moveType constants.Type) constants.Move {
	s := e.S
	species := s.BattleMons[battler].Species
	targetSpecies := species
	ability := e.GetBattlerAbility(battler)

	if s.Snap != nil {
		if sp, ok := s.Snap.Species[species]; !ok || !sp.IsGigantamax {
			targetSpecies = e.GetBattleFormChangeTargetSpecies(battler, constants.FormChangeBattleGigantamax, ability)
		}
		if targetSpecies != species {
			species = targetSpecies
		}
		if sp, ok := s.Snap.Species[species]; ok && sp.IsGigantamax {
			for _, entry := range gMaxMoveTable {
				if entry.Species == species && entry.MoveType == moveType {
					return entry.GMaxMove
				}
			}
		}
		if ti, ok := s.Snap.Types[moveType]; ok && ti.MaxMove != constants.MoveNone {
			return ti.MaxMove
		}
		if ti0, ok := s.Snap.Types[0]; ok {
			return ti0.MaxMove
		}
	}
	return constants.MoveNone
}

// GetMaxMove resuelve el movimiento Dinamax o Gigamax correspondiente a baseMove
// (PBH: GetMaxMove en src/battle_dynamax.c:267-288).
func (e *Engine) GetMaxMove(battler constants.BattlerID, baseMove constants.Move) constants.Move {
	e.SetTypeBeforeUsingMove(baseMove, battler)
	moveType := e.GetBattleMoveType(baseMove)

	if baseMove == constants.MoveNone {
		return constants.MoveNone
	}
	if baseMove == constants.MoveStruggle {
		return constants.MoveStruggle
	}
	if e.S.Snap != nil && e.S.Snap.GetMoveCategory(baseMove) == constants.DamageCategoryStatus {
		return constants.MoveMaxGuard
	}
	return e.getTypeBasedMaxMove(battler, moveType)
}

type maxPowerTier uint8

const (
	maxPowerTier1 maxPowerTier = iota
	maxPowerTier2
	maxPowerTier3
	maxPowerTier4
	maxPowerTier5
	maxPowerTier6
	maxPowerTier7
	maxPowerTier8
)

// GetMaxMovePower devuelve la potencia base de un movimiento Dinamax según las tablas de PBH
// (PBH: GetMaxMovePower + GetMaxPowerTier en src/battle_dynamax.c:304-437).
func (e *Engine) GetMaxMovePower(move constants.Move) uint32 {
	snap := e.S.Snap
	if snap == nil {
		return 90
	}
	if snap.MoveHasAdditionalEffect(move, constants.MoveEffectFixedPower) {
		return 160
	}
	switch move {
	case constants.MoveTripleKick:
		return 80
	case constants.MoveGearGrind, constants.MoveDualWingbeat:
		return 100
	case constants.MoveTripleAxel:
		return 140
	}

	tier := getMaxPowerTier(snap.GetMovePower(move), snap.GetMoveStrikeCount(move), snap.IsMultiHitMove(move), snap.GetMoveEffect(move))
	moveType := snap.GetMoveType(move)
	if moveType == constants.TypeFighting || moveType == constants.TypePoison || move == constants.MoveMultiAttack {
		switch tier {
		case maxPowerTier1:
			return 70
		case maxPowerTier2:
			return 75
		case maxPowerTier3:
			return 80
		case maxPowerTier4:
			return 85
		case maxPowerTier5:
			return 90
		case maxPowerTier6:
			return 95
		case maxPowerTier7, maxPowerTier8:
			return 100
		default:
			return 70
		}
	}
	switch tier {
	case maxPowerTier1:
		return 90
	case maxPowerTier2:
		return 100
	case maxPowerTier3:
		return 110
	case maxPowerTier4:
		return 120
	case maxPowerTier5:
		return 130
	case maxPowerTier6:
		return 140
	case maxPowerTier7:
		return 130
	case maxPowerTier8:
		return 150
	default:
		return 90
	}
}

func getMaxPowerTier(power uint16, strikeCount uint8, multiHit bool, effect constants.BattleMoveEffects) maxPowerTier {
	if strikeCount >= 2 && strikeCount <= 5 {
		switch {
		case power <= 25:
			return maxPowerTier2
		case power <= 30:
			return maxPowerTier3
		case power <= 35:
			return maxPowerTier4
		case power <= 50:
			return maxPowerTier5
		default:
			return maxPowerTier6
		}
	}
	if multiHit {
		switch {
		case power <= 15:
			return maxPowerTier1
		case power <= 18:
			return maxPowerTier2
		case power <= 20:
			return maxPowerTier4
		default:
			return maxPowerTier5
		}
	}
	switch effect {
	case constants.EffectBide,
		constants.EffectFixedPercentDamage,
		constants.EffectLevelDamage,
		constants.EffectPsywave,
		constants.EffectReflectDamage,
		constants.EffectPresent,
		constants.EffectBeatUp,
		constants.EffectWeatherBall,
		constants.EffectFling,
		constants.EffectElectroBall,
		constants.EffectTerrainPulse,
		constants.EffectPunishment,
		constants.EffectTrumpCard,
		constants.EffectFixedHPDamage,
		constants.EffectSpitUp,
		constants.EffectNaturalGift,
		constants.EffectFinalGambit:
		return maxPowerTier2
	case constants.EffectOHKO,
		constants.EffectReturn,
		constants.EffectFrustration,
		constants.EffectHeatCrash,
		constants.EffectStoredPower,
		constants.EffectGyroBall:
		return maxPowerTier5
	case constants.EffectMagnitude,
		constants.EffectPowerBasedOnTargetHP:
		return maxPowerTier6
	case constants.EffectFlail,
		constants.EffectLowKick:
		return maxPowerTier7
	}
	switch {
	case power <= 40:
		return maxPowerTier1
	case power <= 50:
		return maxPowerTier2
	case power <= 60:
		return maxPowerTier3
	case power <= 70:
		return maxPowerTier4
	case power <= 100:
		return maxPowerTier5
	case power <= 140:
		return maxPowerTier6
	default:
		return maxPowerTier8
	}
}

// IsMaxMove devuelve true si move está en el rango [FirstMaxMove..LastMaxMove] (PBH: IsMaxMove).
func IsMaxMove(move constants.Move) bool {
	return move >= constants.FirstMaxMove && move <= constants.LastMaxMove
}

// ChooseDamageNonTypesString selecciona el índice de mensaje para efectos residuales G-Max (PBH: ChooseDamageNonTypesString).
func (e *Engine) ChooseDamageNonTypesString(t constants.Type) {
	switch t {
	case constants.TypeGrass:
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgTrappedWithVines)
	case constants.TypeWater:
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgCaughtInVortex)
	case constants.TypeFire:
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgSurroundedByFire)
	case constants.TypeRock:
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgSurroundedByRocks)
	}
}
