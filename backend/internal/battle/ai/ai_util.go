// PBH Ref: src/battle_ai_util.c, include/battle_ai_util.h, include/battle_ai_main.h
package ai

import (
	"math"

	"github.com/F4nk1/pokemno/backend/internal/battle/engine"
	"github.com/F4nk1/pokemno/backend/internal/battle/state"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/mathutil"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
)

// Constantes de puntuación y comparación de PBH (include/battle_ai_main.h, include/battle_ai_util.h).
const (
	UnknownNoOfHits uint32 = math.MaxUint32

	AIOrderFaster int32 = 1
	AIOrderSlower int32 = -1

	BestDamageMove     int32 = 1
	PowerfulStatusMove int32 = 10
	NoDamageOrFails    int32 = -20

	FastKill   int32 = 6
	SlowKill   int32 = 4
	LastChance int32 = 2

	StrongRiskyEffect  int32 = 3
	AverageRiskyEffect int32 = 2

	MaxRollPercentage = 100
	MinRollPercentage = 85
	DmgRollPercentage = (MaxRollPercentage + MinRollPercentage + 1) / 2 // 93 (9º roll)

	bypassesAccuracyCalc uint8 = 101
)

// StatChange identifica la magnitud y estadística en puntuaciones de cambios de stats (PBH: enum StatChange).
type StatChange uint8

const (
	StatChangeAtk StatChange = iota
	StatChangeDef
	StatChangeSpeed
	StatChangeSpAtk
	StatChangeSpDef
	StatChangeAtk2
	StatChangeDef2
	StatChangeSpeed2
	StatChangeSpAtk2
	StatChangeSpDef2
	StatChangeAtk3
	StatChangeDef3
	StatChangeSpeed3
	StatChangeSpAtk3
	StatChangeSpDef3
	StatChangeAtkMax
	StatChangeAcc
	StatChangeEvasion
)

// AIScore representa los incrementos estándar de puntuación de efectos (PBH: enum AIScore).
type AIScore int32

const (
	NoIncrease    AIScore = 0
	WeakEffect    AIScore = 1
	DecentEffect  AIScore = 2
	GoodEffect    AIScore = 3
	BestEffect    AIScore = 4
	PerfectEffect AIScore = 10
	BadEffect     AIScore = -1
	AwfulEffect   AIScore = -3
	WorstEffect   AIScore = -10
)

// MoveComparisonResult clasifica la comparación de efectos secundarios entre dos movimientos dañinos.
type MoveComparisonResult uint8

const (
	MoveNeutralComparison MoveComparisonResult = iota
	MoveWonComparison
	MoveLostComparison
)

// DamageRollType selecciona el rollo mínimo, mediano o máximo en simulaciones de daño de IA.
type DamageRollType uint8

const (
	DmgRollLowest DamageRollType = iota
	DmgRollDefault
	DmgRollHighest
)

// DamageCalcContext distingue si la IA está atacando o estimando daño recibido.
type DamageCalcContext uint8

const (
	AIDefending DamageCalcContext = iota
	AIAttacking
)

// AIConsiderEndure controla si el cálculo de golpes para KO toma en cuenta Robustez / Banda Focus.
type AIConsiderEndure uint8

const (
	ConsiderEndure AIConsiderEndure = iota
	DontConsiderEndure
)

// AIPivot clasifica la conveniencia de usar un movimiento pivote (Ida y Vuelta / Voltiocambio / Última Palabra).
type AIPivot uint8

const (
	DontPivot AIPivot = iota
	CanTryPivot
	ShouldPivot
)

// WeatherState describe si un clima está activo y/o bloqueado por Aclimatación/Bucle Aire.
type WeatherState uint8

const (
	WeatherInactive WeatherState = iota
	WeatherActive
	WeatherActiveButBlocked
	WeatherInactiveAndBlocked
)

// AIConsiderGimmick indica si la simulación asume activación de gimmick (Mega/Z/Dynamax/Tera).
type AIConsiderGimmick uint8

const (
	NoGimmick AIConsiderGimmick = iota
	UseGimmick
)

// ConsiderPriority indica si el chequeo de velocidad incluye prioridad de movimientos.
type ConsiderPriority uint8

const (
	DontConsiderPriority ConsiderPriority = iota
	ConsiderPriorityCheck
)

// Grupos de efecto de IA para evitar duplicar acciones en combates dobles (PBH: AI_EFFECT_*).
const (
	AIEffectNone          uint32 = 0
	AIEffectWeather       uint32 = 1 << 0
	AIEffectTerrain       uint32 = 1 << 1
	AIEffectClearHazards  uint32 = 1 << 2
	AIEffectBreakScreens  uint32 = 1 << 3
	AIEffectResetStats    uint32 = 1 << 4
	AIEffectForceSwitch   uint32 = 1 << 5
	AIEffectTorment       uint32 = 1 << 6
	AIEffectLightScreen   uint32 = 1 << 7
	AIEffectReflect       uint32 = 1 << 8
	AIEffectGravity       uint32 = 1 << 9
	AIEffectChangeAbility uint32 = 1 << 10
	AIEffectAuroraVeil    uint32 = AIEffectLightScreen | AIEffectReflect
)

// --- Helpers de posición, bando, equipo y validez ---

func leftFoe(b constants.BattlerID) constants.BattlerID {
	return constants.BattleOpposite(b)
}

func rightFoe(b constants.BattlerID) constants.BattlerID {
	return constants.BattleOpposite(b) ^ constants.BitFlank
}

// IsMoveUnusable indica si el movimiento en moveIndex no puede usarse (PBH: IsMoveUnusable).
func IsMoveUnusable(moveIndex uint8, move constants.Move, moveLimitations state.MoveLimitation) bool {
	return move == constants.MoveNone || move == constants.MoveUnavailable || moveLimitations&(1<<uint(moveIndex)) != 0
}

// IsValidForBattle comprueba si el Pokémon de equipo está vivo y no es un Huevo (PBH: IsValidForBattle).
func IsValidForBattle(mon *entity.Pokemon) bool {
	if mon == nil {
		return false
	}
	sp := mon.Box.EffectiveSpecies()
	return sp != constants.SpeciesNone && sp != constants.SpeciesEgg && !mon.Box.IsEgg && mon.HP != 0
}

// IsAIVsAIBattle devuelve true si la flag global de combate IA vs IA está activa en WorldPort (PBH: IsAiVsAiBattle).
func IsAIVsAIBattle(s *state.BattleState) bool {
	return s.BattleCfg.FlagAIVsAIBattle != 0 && s.World != nil && s.World.FlagGet(s.BattleCfg.FlagAIVsAIBattle)
}

// IsWildMonSmart devuelve true si los Pokémon salvajes usan IA inteligente según BattleConfig/WorldPort.
func IsWildMonSmart(s *state.BattleState) bool {
	if s.BattleCfg.SmartWildAIFlag != 0 && s.World != nil && s.World.FlagGet(s.BattleCfg.SmartWildAIFlag) {
		return true
	}
	return false
}

// BattlerHasAI indica si battler está controlado por un actor IA (PBH: BattlerHasAi).
func BattlerHasAI(s *state.BattleState, battler constants.BattlerID) bool {
	if IsAIVsAIBattle(s) {
		return true
	}
	if int(battler) < len(s.Actors) && s.Actors[battler] != nil {
		return s.Actors[battler].IsAI()
	}
	return !s.IsOnPlayerSide(battler)
}

// IsAIFlagPresent comprueba si battler tiene activa la bandera de IA indicada.
func IsAIFlagPresent(s *state.BattleState, battler constants.BattlerID, flag constants.AIFlag) bool {
	return constants.AIFlag(s.AIThinking.AIFlags[battler])&flag != 0
}

// IsAIBattlerAware indica si la IA tiene conocimiento completo del rival (AI_FLAG_OMNISCIENT).
func IsAIBattlerAware(s *state.BattleState, battler constants.BattlerID) bool {
	if BattlerHasAI(s, battler) {
		return true
	}
	opp := s.GetOppositeBattler(battler)
	return IsAIFlagPresent(s, opp, constants.AIFlagOmniscient) ||
		(s.IsDoubleBattle() && IsAIFlagPresent(s, constants.BattlePartner(opp), constants.AIFlagOmniscient))
}

// CanAIPredictMove indica si algún rival de battler tiene AI_FLAG_PREDICT_MOVE.
func CanAIPredictMove(s *state.BattleState, battler constants.BattlerID) bool {
	opp := s.GetOppositeBattler(battler)
	return IsAIFlagPresent(s, opp, constants.AIFlagPredictMove) ||
		(s.IsDoubleBattle() && IsAIFlagPresent(s, constants.BattlePartner(opp), constants.AIFlagPredictMove))
}

// IsAIBattlerAssumingSTAB indica si el rival asume movimientos con STAB de battler.
func IsAIBattlerAssumingSTAB(s *state.BattleState, battler constants.BattlerID) bool {
	if BattlerHasAI(s, battler) {
		return false
	}
	opp := s.GetOppositeBattler(battler)
	return IsAIFlagPresent(s, opp, constants.AIFlagAssumeSTAB) ||
		(s.IsDoubleBattle() && IsAIFlagPresent(s, constants.BattlePartner(opp), constants.AIFlagAssumeSTAB))
}

// IsAIBattlerAssumingStatusMoves indica si el rival asume movimientos de estado de battler.
func IsAIBattlerAssumingStatusMoves(s *state.BattleState, battler constants.BattlerID) bool {
	if BattlerHasAI(s, battler) {
		return false
	}
	opp := s.GetOppositeBattler(battler)
	return IsAIFlagPresent(s, opp, constants.AIFlagAssumeStatusMoves) ||
		(s.IsDoubleBattle() && IsAIFlagPresent(s, constants.BattlePartner(opp), constants.AIFlagAssumeStatusMoves))
}

// ShouldRecordStatusMove evalúa la probabilidad configurada de asumir un movimiento de estado (PBH: ShouldRecordStatusMove).
func ShouldRecordStatusMove(eng *engine.Engine, move constants.Move) bool {
	s := eng.S
	cfg := s.AICfg
	if cfg.AssumeStatusMovesHasTuning {
		eff := s.Snap.GetMoveEffect(move)
		switch eff {
		case constants.EffectNonVolatileStatus:
			if s.Snap.GetMoveNonVolatileStatus(move) == constants.MoveEffectSleep &&
				s.RNG.RandomPercentage(rng.RNGAIAssumeStatusSleep, cfg.AssumeStatusHighOdds) {
				return true
			}
			if s.RNG.RandomPercentage(rng.RNGAIAssumeStatusNonvolatile, cfg.AssumeStatusMediumOdds) {
				return true
			}
		case constants.EffectAuroraVeil, constants.EffectWeatherAndSwitch, constants.EffectFirstTurnOnly,
			constants.EffectFollowMe, constants.EffectInstruct, constants.EffectJungleHealing, constants.EffectShedTail:
			return s.RNG.RandomPercentage(rng.RNGAIAssumeStatusHighOdds, cfg.AssumeStatusHighOdds)
		case constants.EffectAfterYou, constants.EffectDoodle, constants.EffectEncore, constants.EffectHaze,
			constants.EffectPartingShot, constants.EffectProtect, constants.EffectRest, constants.EffectRoar,
			constants.EffectRoost, constants.EffectSleepTalk, constants.EffectTaunt, constants.EffectTailwind,
			constants.EffectTrick, constants.EffectTrickRoom, constants.EffectLightScreen, constants.EffectReflect,
			constants.EffectSpikes, constants.EffectStealthRock, constants.EffectStickyWeb, constants.EffectToxicSpikes:
			return s.RNG.RandomPercentage(rng.RNGAIAssumeStatusMediumOdds, cfg.AssumeStatusMediumOdds)
		case constants.EffectEntrainment, constants.EffectFixedPercentDamage, constants.EffectGastroAcid,
			constants.EffectImprison, constants.EffectTeleport:
			return s.RNG.RandomPercentage(rng.RNGAIAssumeStatusLowOdds, cfg.AssumeStatusLowOdds)
		}
	}
	return s.RNG.RandomPercentage(rng.RNGAIAssumeAllStatus, cfg.AssumeAllStatusOdds) && eng.IsBattleMoveStatus(move)
}

// GetMovesArray devuelve el slice de 4 movimientos conocidos por la IA para battler (PBH: GetMovesArray).
func GetMovesArray(s *state.BattleState, battler constants.BattlerID) [constants.MaxMonMoves]constants.Move {
	if BattlerHasAI(s, battler) || IsAIBattlerAware(s, battler) {
		return s.BattleMons[battler].Moves
	}
	return s.History.UsedMoves[battler]
}

// GetHealthPercentage devuelve el porcentaje de PS actuales de battler (0..100).
func GetHealthPercentage(s *state.BattleState, battler constants.BattlerID) uint8 {
	bm := &s.BattleMons[battler]
	if bm.MaxHP == 0 {
		return 0
	}
	return uint8(uint32(bm.HP) * 100 / uint32(bm.MaxHP))
}

// IsBattle1v1 devuelve true si solo hay 1 combatiente vivo en cada bando (PBH: IsBattle1v1).
func IsBattle1v1(s *state.BattleState) bool {
	if !s.IsDoubleBattle() {
		return true
	}
	var pAlive, oAlive int
	for b := constants.BattlerID(0); uint8(b) < s.BattlersCount; b++ {
		if !s.IsBattlerAlive(b) {
			continue
		}
		if s.IsOnPlayerSide(b) {
			pAlive++
		} else {
			oAlive++
		}
	}
	return pAlive <= 1 && oAlive <= 1
}

// HasTwoOpponents devuelve true si ambos oponentes frente a battler siguen vivos.
func HasTwoOpponents(s *state.BattleState, battler constants.BattlerID) bool {
	if !s.IsDoubleBattle() {
		return false
	}
	return s.IsBattlerAlive(leftFoe(battler)) && s.IsBattlerAlive(rightFoe(battler))
}

// HasPartnerIgnoreFlags devuelve true si el aliado adyacente a battler sigue vivo.
func HasPartnerIgnoreFlags(s *state.BattleState, battler constants.BattlerID) bool {
	if !s.IsDoubleBattle() {
		return false
	}
	return s.IsBattlerAlive(constants.BattlePartner(battler))
}

// HasPartner devuelve true si el aliado está vivo y la IA no tiene AI_FLAG_ATTACKS_PARTNER.
func HasPartner(s *state.BattleState, battler constants.BattlerID) bool {
	return HasPartnerIgnoreFlags(s, battler) && !IsAIFlagPresent(s, battler, constants.AIFlagAttacksPartner)
}

// IsTargetingPartner indica si battlerDef es realmente el aliado de battlerAtk.
func IsTargetingPartner(s *state.BattleState, battlerAtk, battlerDef constants.BattlerID) bool {
	return s.IsDoubleBattle() && battlerDef == constants.BattlePartner(battlerAtk) && s.IsBattlerAlive(battlerDef)
}

// GetAllyChosenMove devuelve el movimiento ya elegido por el aliado si se conoce (PBH: GetAllyChosenMove).
func GetAllyChosenMove(s *state.BattleState, battler constants.BattlerID) constants.Move {
	if !HasPartnerIgnoreFlags(s, battler) {
		return constants.MoveNone
	}
	partner := constants.BattlePartner(battler)
	if s.ChosenActionByBattler[partner] == state.BActionUseMove {
		return s.ChosenMoveByBattler[partner]
	}
	if idx := s.AIBattle.ChosenMoveIndex[partner]; idx < constants.MaxMonMoves {
		return s.BattleMons[partner].Moves[idx]
	}
	return constants.MoveNone
}

// GetAIPartyIndexes devuelve el rango [firstId, lastId) del equipo perteneciente a battler (PBH: GetAIPartyIndexes).
func GetAIPartyIndexes(s *state.BattleState, battler constants.BattlerID) (int, int) {
	first, last := s.GetSidePartyIndexes(battler)
	return int(first), int(last)
}

// GetActiveBattlerIds rellena los IDs de combatientes activos del bando de battler y devuelve un rival vivo.
func GetActiveBattlerIds(s *state.BattleState, battler constants.BattlerID) (opp, b1, b2 constants.BattlerID) {
	if s.IsDoubleBattle() {
		b1 = battler
		b2 = constants.BattlePartner(battler)
		opp = leftFoe(battler)
		if !s.IsBattlerAlive(opp) {
			opp = rightFoe(battler)
		}
	} else {
		b1 = battler
		b2 = battler
		opp = s.GetOppositeBattler(battler)
	}
	return opp, b1, b2
}

// IsPartyMonOnFieldOrChosenToSwitch indica si partyIndex ya está en campo o reservado para entrar.
func IsPartyMonOnFieldOrChosenToSwitch(s *state.BattleState, partyIndex int, b1, b2 constants.BattlerID) bool {
	return partyIndex == int(s.BattlerPartyIndexes[b1]) ||
		partyIndex == int(s.BattlerPartyIndexes[b2]) ||
		partyIndex == int(s.Struct.MonToSwitchIntoID[b1]) ||
		partyIndex == int(s.Struct.MonToSwitchIntoID[b2])
}

// CountUsablePartyMons cuenta cuántos Pokémon de reserva pueden entrar por battler (PBH: CountUsablePartyMons).
func CountUsablePartyMons(s *state.BattleState, battler constants.BattlerID) int {
	party := s.GetBattlerParty(battler)
	if party == nil {
		return 0
	}
	_, b1, b2 := GetActiveBattlerIds(s, battler)
	first, last := GetAIPartyIndexes(s, battler)
	count := 0
	for i := first; i < last; i++ {
		if IsValidForBattle(&party[i]) && !IsPartyMonOnFieldOrChosenToSwitch(s, i, b1, b2) {
			count++
		}
	}
	return count
}

// GetFirstFaintedPartyIndex devuelve el primer índice debilitado elegible para Plegaria Vital / Revivir.
func GetFirstFaintedPartyIndex(s *state.BattleState, battler constants.BattlerID) uint8 {
	party := s.GetBattlerParty(battler)
	if party == nil {
		return constants.PartySize
	}
	first, last := GetAIPartyIndexes(s, battler)
	for i := first; i < last; i++ {
		sp := party[i].Box.EffectiveSpecies()
		if sp != constants.SpeciesNone && sp != constants.SpeciesEgg && !party[i].Box.IsEgg && party[i].HP == 0 {
			return uint8(i)
		}
	}
	return constants.PartySize
}

// --- Guardado y restauración temporal de combatientes para simulaciones ---

// SaveBattlerData guarda el estado real de battler antes de sustituirlo por el conocimiento de la IA (PBH: SaveBattlerData).
func SaveBattlerData(s *state.BattleState, battler constants.BattlerID) {
	if !BattlerHasAI(s, battler) && !s.AIThinking.Saved[battler].Saved {
		s.AIThinking.Saved[battler].Saved = true
		s.AIThinking.Saved[battler].Ability = s.BattleMons[battler].Ability
		s.AIThinking.Saved[battler].HeldItem = s.BattleMons[battler].Item
		s.AIThinking.Saved[battler].Species = s.BattleMons[battler].Species
		s.AIThinking.Saved[battler].Moves = s.BattleMons[battler].Moves
	}
	s.AIThinking.Saved[battler].Types = s.BattleMons[battler].Types
}

// SetBattlerData reemplaza temporalmente los datos del rival por lo que la IA conoce/asume (PBH: SetBattlerData).
func SetBattlerData(s *state.BattleState, battler constants.BattlerID) {
	if !BattlerHasAI(s, battler) && s.AIThinking.Saved[battler].Saved {
		s.BattleMons[battler].Ability = s.AILogic.Abilities[battler]
		s.BattleMons[battler].Item = s.AILogic.Items[battler]
		if !IsAIBattlerAware(s, battler) {
			s.BattleMons[battler].Moves = s.History.UsedMoves[battler]
		}
	}
}

// RestoreBattlerData restaura los datos reales de battler tras simular daño (PBH: RestoreBattlerData).
func RestoreBattlerData(s *state.BattleState, battler constants.BattlerID) {
	if !BattlerHasAI(s, battler) && s.AIThinking.Saved[battler].Saved {
		s.AIThinking.Saved[battler].Saved = false
		s.BattleMons[battler].Ability = s.AIThinking.Saved[battler].Ability
		s.BattleMons[battler].Item = s.AIThinking.Saved[battler].HeldItem
		s.BattleMons[battler].Species = s.AIThinking.Saved[battler].Species
		s.BattleMons[battler].Moves = s.AIThinking.Saved[battler].Moves
	}
	s.BattleMons[battler].Types = s.AIThinking.Saved[battler].Types
}

// --- Conocimiento de habilidades, objetos, clima y terreno ---

// AIDecideKnownAbilityForTurn determina la habilidad conocida o asumida de battler para este turno
// (PBH: AI_DecideKnownAbilityForTurn en src/battle_ai_util.c).
func AIDecideKnownAbilityForTurn(eng *engine.Engine, battler constants.BattlerID) constants.Ability {
	s := eng.S
	if BattlerHasAI(s, battler) || IsAIBattlerAware(s, battler) {
		return eng.GetBattlerAbility(battler)
	}
	if s.AICfg.AssumeSTABSeesAbility && IsAIBattlerAssumingSTAB(s, battler) {
		return eng.GetBattlerAbility(battler)
	}
	if ab := s.History.Abilities[battler]; ab != constants.AbilityNone {
		if eng.IsNeutralizingGasOnField() && !s.Snap.Abilities[ab].CantBeSuppressed {
			return constants.AbilityNone
		}
		return ab
	}
	if s.Snap != nil {
		sp := eng.GetBattlerVisualSpecies(battler)
		info := s.Snap.Species[sp]
		// Si la especie solo tiene una habilidad posible, la IA la conoce.
		var unique constants.Ability
		count := 0
		for _, ab := range info.Abilities {
			if ab != constants.AbilityNone && ab != unique {
				unique = ab
				count++
			}
		}
		if count == 1 {
			return unique
		}
	}
	return constants.AbilityNone
}

// AIDecideHoldEffectForTurn determina el efecto de objeto conocido de battler (PBH: AI_DecideHoldEffectForTurn).
func AIDecideHoldEffectForTurn(eng *engine.Engine, battler constants.BattlerID) constants.HoldEffect {
	s := eng.S
	if !IsBattlerItemEnabled(eng, battler) {
		return constants.HoldEffectNone
	}
	if BattlerHasAI(s, battler) || IsAIBattlerAware(s, battler) {
		return eng.GetBattlerHoldEffect(battler)
	}
	return s.History.ItemEffects[battler]
}

// IsBattlerItemEnabled comprueba si el objeto de battler no está suprimido por Klutz/Embargo/Magic Room.
func IsBattlerItemEnabled(eng *engine.Engine, battler constants.BattlerID) bool {
	s := eng.S
	if s.BattleMons[battler].Ability == constants.AbilityKlutz ||
		s.BattleMons[battler].Volatiles.Embargo ||
		s.FieldStatuses&constants.StatusFieldMagicRoom != 0 {
		return false
	}
	return true
}

// AIGetMoldBreakerSanitizedAbility aplica Rompemoldes / Teravoltaje / Turbollama / Ignora-habilidad
// (PBH: AI_GetMoldBreakerSanitizedAbility).
func AIGetMoldBreakerSanitizedAbility(eng *engine.Engine, battlerAtk constants.BattlerID, abilityAtk, abilityDef constants.Ability, holdEffectDef constants.HoldEffect, move constants.Move) constants.Ability {
	s := eng.S
	if holdEffectDef == constants.HoldEffectAbilityShield {
		return abilityDef
	}
	if (eng.IsMoldBreakerTypeAbility(battlerAtk, abilityAtk) || s.Snap.MoveIgnoresTargetAbility(move)) &&
		s.Snap != nil && s.Snap.Abilities[abilityDef].Breakable {
		return constants.AbilityNone
	}
	return abilityDef
}

// AIGetWeather devuelve el clima efectivo en campo considerando WeatherHasEffect (PBH: AI_GetWeather).
func AIGetWeather(s *state.BattleState) constants.BattleWeatherFlag {
	if !s.AILogic.WeatherHasEffect {
		return 0
	}
	return s.BattleWeather
}

// AIGetSwitchinWeather calcula el clima que existiría al entrar battler (Drizzle/Drought/Sand Stream/Snow Warning).
func AIGetSwitchinWeather(eng *engine.Engine, battler constants.BattlerID) constants.BattleWeatherFlag {
	w := AIGetWeather(eng.S)
	if w&constants.BWeatherPrimalAny != 0 {
		return w
	}
	switch eng.S.AILogic.Abilities[battler] {
	case constants.AbilityDrizzle:
		return constants.BWeatherRainNormal
	case constants.AbilityDrought, constants.AbilityOrichalcumPulse:
		return constants.BWeatherSunNormal
	case constants.AbilitySandStream:
		return constants.BWeatherSandstorm
	case constants.AbilitySnowWarning:
		if eng.S.BattleCfg.SnowWarning >= constants.Gen9 {
			return constants.BWeatherSnow
		}
		return constants.BWeatherHail
	case constants.AbilityPrimordialSea:
		return constants.BWeatherRainPrimal
	case constants.AbilityDesolateLand:
		return constants.BWeatherSunPrimal
	case constants.AbilityDeltaStream:
		return constants.BWeatherStrongWinds
	}
	return w
}

// AIGetSwitchinFieldStatus calcula el terreno que existiría al entrar battler (*Surge / Hadron Engine).
func AIGetSwitchinFieldStatus(eng *engine.Engine, battler constants.BattlerID) constants.FieldStatus {
	fs := eng.S.FieldStatuses
	switch eng.S.AILogic.Abilities[battler] {
	case constants.AbilityElectricSurge, constants.AbilityHadronEngine:
		return (fs &^ constants.StatusFieldTerrainAny) | constants.StatusFieldElectricTerrain
	case constants.AbilityGrassySurge:
		return (fs &^ constants.StatusFieldTerrainAny) | constants.StatusFieldGrassyTerrain
	case constants.AbilityMistySurge:
		return (fs &^ constants.StatusFieldTerrainAny) | constants.StatusFieldMistyTerrain
	case constants.AbilityPsychicSurge:
		return (fs &^ constants.StatusFieldTerrainAny) | constants.StatusFieldPsychicTerrain
	}
	return fs
}

// IsWeatherActive evalúa si el clima indicado está activo o suprimido por Aclimatación/Bucle Aire (PBH: IsWeatherActive).
func IsWeatherActive(s *state.BattleState, flags constants.BattleWeatherFlag) WeatherState {
	has := s.BattleWeather&flags != 0
	if s.AILogic.WeatherHasEffect {
		if has {
			return WeatherActive
		}
		return WeatherInactive
	}
	if has {
		return WeatherActiveButBlocked
	}
	return WeatherInactiveAndBlocked
}

// AIIsBattlerGrounded indica si battler toca el suelo según los datos de IA (PBH: AI_IsBattlerGrounded).
func AIIsBattlerGrounded(eng *engine.Engine, battler constants.BattlerID) bool {
	return eng.IsBattlerGrounded(battler, eng.S.AILogic.Abilities[battler], eng.S.AILogic.HoldEffects[battler])
}

// SetBattlerAIData actualiza las métricas por turno de un combatiente en AiLogicData (PBH: SetBattlerAiData).
func SetBattlerAIData(eng *engine.Engine, battler constants.BattlerID, aiData *state.AiLogicData) {
	s := eng.S
	ab := AIDecideKnownAbilityForTurn(eng, battler)
	he := AIDecideHoldEffectForTurn(eng, battler)
	aiData.Abilities[battler] = ab
	aiData.Items[battler] = s.BattleMons[battler].Item
	aiData.HoldEffects[battler] = he
	aiData.HoldEffectParams[battler] = eng.GetBattlerHoldEffectParam(battler)
	if s.LastMoves[battler] == constants.MoveUnavailable {
		aiData.LastUsedMove[battler] = constants.MoveNone
	} else {
		aiData.LastUsedMove[battler] = s.LastMoves[battler]
	}
	aiData.HPPercents[battler] = GetHealthPercentage(s, battler)
	aiData.MoveLimitations[battler] = state.MoveLimitation(eng.CheckMoveLimitations(battler, 0, state.MoveLimitationsAll))
	aiData.SpeedStats[battler] = uint16(eng.GetBattlerTotalSpeedStat(battler, ab, he))

	if IsAIBattlerAssumingSTAB(s, battler) {
		for i := 0; i < constants.MaxMonMoves; i++ {
			mv := s.BattleMons[battler].Moves[i]
			if mv != constants.MoveNone && s.Snap.GetMovePower(mv) != 0 && eng.HasAnyType(battler, false, s.Snap.GetMoveType(mv)) {
				s.RecordKnownMove(battler, mv)
			}
		}
	}
	if IsAIBattlerAssumingStatusMoves(s, battler) {
		for i := 0; i < constants.MaxMonMoves; i++ {
			mv := s.BattleMons[battler].Moves[i]
			if mv != constants.MoveNone && ShouldRecordStatusMove(eng, mv) {
				s.RecordKnownMove(battler, mv)
			}
		}
	}
}

// --- Simulación de daño de IA (PBH: AI_CalcDamage / AI_CalcDamageSaveBattlers) ---

func getDamageByRollType(dmg int32, rollType DamageRollType) int32 {
	var pct int32
	switch rollType {
	case DmgRollLowest:
		pct = MinRollPercentage
	case DmgRollHighest:
		pct = MaxRollPercentage
	default:
		pct = DmgRollPercentage
	}
	out := dmg * pct / 100
	if dmg > 0 && out == 0 {
		return 1
	}
	return out
}

func shouldCalcCritDamage(eng *engine.Engine, ctx *state.BattleContext) bool {
	if eng.S.BattleMons[ctx.BattlerDef].Ability == constants.AbilityBattleArmor ||
		eng.S.BattleMons[ctx.BattlerDef].Ability == constants.AbilityShellArmor ||
		eng.S.SideStatuses[eng.S.GetBattlerSide(ctx.BattlerDef)]&constants.SideStatusLuckyChant != 0 {
		return false
	}
	if eng.S.Snap.GetMoveInfo(ctx.Move).AlwaysCriticalHit {
		return true
	}
	if eng.S.BattleCfg.CritChance == constants.Gen1 {
		chance := eng.CalcCritChanceStageGen1(ctx)
		if IsAIFlagPresent(eng.S, ctx.BattlerAtk, constants.AIFlagRisky) && int(chance) >= eng.S.AICfg.RiskyAICritThresholdGen1 {
			return true
		}
		return chance >= 255
	}
	stage := eng.CalcCritChanceStage(ctx)
	if stage < 0 {
		return false
	}
	if stage >= 3 {
		return true
	}
	if IsAIFlagPresent(eng.S, ctx.BattlerAtk, constants.AIFlagRisky) && int(stage) >= eng.S.AICfg.RiskyAICritStageThreshold {
		return true
	}
	return false
}

// AICalcDamageSaveBattlers guarda/establece datos conocidos de ambos combatientes y ejecuta AICalcDamage.
func AICalcDamageSaveBattlers(eng *engine.Engine, move constants.Move, battlerAtk, battlerDef constants.BattlerID, considerGimmickAtk, considerGimmickDef AIConsiderGimmick) (state.SimulatedDamage, mathutil.UQ4_12) {
	s := eng.S
	SaveBattlerData(s, battlerAtk)
	SaveBattlerData(s, battlerDef)
	SetBattlerData(s, battlerAtk)
	SetBattlerData(s, battlerDef)
	dmg, eff := AICalcDamage(eng, move, battlerAtk, battlerDef, considerGimmickAtk, considerGimmickDef, AIGetWeather(s), s.FieldStatuses)
	RestoreBattlerData(s, battlerAtk)
	RestoreBattlerData(s, battlerDef)
	return dmg, eff
}

// AICalcDamage calcula el daño simulado (mínimo/mediano/máximo) y la efectividad usando el motor real con ctx.AICalc=true
// (PBH: AI_CalcDamage en src/battle_ai_util.c:896-1020).
func AICalcDamage(
	eng *engine.Engine,
	move constants.Move,
	battlerAtk, battlerDef constants.BattlerID,
	considerGimmickAtk, considerGimmickDef AIConsiderGimmick,
	weather constants.BattleWeatherFlag,
	fieldStatuses constants.FieldStatus,
) (state.SimulatedDamage, mathutil.UQ4_12) {
	var sim state.SimulatedDamage
	s := eng.S
	if move == constants.MoveNone || move == constants.MoveUnavailable {
		return sim, 0
	}
	eff := s.Snap.GetMoveEffect(move)
	if eff == constants.EffectHitEnemyHealAlly && battlerDef == constants.BattlePartner(battlerAtk) {
		return sim, 0
	}
	if eff == constants.EffectNaturePower {
		move = eng.GetNaturePowerMove()
		eff = s.Snap.GetMoveEffect(move)
	}

	prevCalc := s.AILogic.AICalcInProgress
	s.AILogic.AICalcInProgress = true
	defer func() {
		s.AILogic.AICalcInProgress = prevCalc
	}()

	toggledAtk := false
	toggledDef := false
	if considerGimmickAtk == UseGimmick && s.Struct.Gimmick.UsableGimmick[battlerAtk] != state.GimmickNone &&
		eng.GetActiveGimmick(battlerAtk) == state.GimmickNone {
		toggledAtk = true
		eng.SetActiveGimmick(battlerAtk, s.Struct.Gimmick.UsableGimmick[battlerAtk])
	}
	if considerGimmickDef == UseGimmick && s.Struct.Gimmick.UsableGimmick[battlerDef] != state.GimmickNone &&
		eng.GetActiveGimmick(battlerDef) == state.GimmickNone {
		toggledDef = true
		eng.SetActiveGimmick(battlerDef, s.Struct.Gimmick.UsableGimmick[battlerDef])
	}

	prevDynType := s.Struct.DynamicMoveType
	prevSwapCat := s.Struct.SwapDamageCategory
	prevMagBP := s.Struct.MagnitudeBasePower
	prevPresBP := s.Struct.PresentBasePower
	prevMulti := s.MultiHitCounter
	savedTypes := s.BattleMons[battlerAtk].Types

	eng.SetDynamicMoveCategory(battlerAtk, battlerDef, move)
	eng.SetTypeBeforeUsingMove(move, battlerAtk)
	s.Struct.MagnitudeBasePower = 70
	s.Struct.PresentBasePower = 80

	ctx := state.BattleContext{
		AICalc:        true,
		BattlerAtk:    battlerAtk,
		BattlerDef:    battlerDef,
		Move:          move,
		ChosenMove:    move,
		MoveType:      eng.GetBattleMoveType(move),
		FieldStatuses: fieldStatuses,
		RandomFactor:  false,
		UpdateFlags:   false,
		Weather:       weather,
		HoldEffectAtk: s.AILogic.HoldEffects[battlerAtk],
		HoldEffectDef: s.AILogic.HoldEffects[battlerDef],
		AbilityAtk:    s.AILogic.Abilities[battlerAtk],
	}
	ctx.AbilityDef = AIGetMoldBreakerSanitizedAbility(eng, battlerAtk, ctx.AbilityAtk, s.AILogic.Abilities[battlerDef], ctx.HoldEffectDef, move)
	ctx.IsCrit = shouldCalcCritDamage(eng, &ctx)
	ctx.TypeEffectivenessModifier = eng.CalcTypeEffectivenessMultiplier(&ctx)

	movePower := s.Snap.GetMovePower(move)
	if (movePower != 0 || eff == constants.EffectLevelDamage || eff == constants.EffectPsywave ||
		eff == constants.EffectFixedPercentDamage || eff == constants.EffectFixedHPDamage ||
		eff == constants.EffectEndeavor || eff == constants.EffectFinalGambit || eff == constants.EffectOHKO) &&
		ctx.TypeEffectivenessModifier != 0 && !AICanMoveBeBlockedByTarget(eng, &ctx) {
		// Protean / Libero simulation
		if (ctx.AbilityAtk == constants.AbilityProtean || ctx.AbilityAtk == constants.AbilityLibero) &&
			!(s.BattleCfg.ProteanLibero >= constants.Gen9 && s.BattleMons[battlerAtk].Volatiles.UsedProteanLibero) &&
			eng.GetActiveGimmick(battlerAtk) != state.GimmickTera {
			if ctx.MoveType != constants.TypeMystery && ctx.MoveType != constants.TypeNone {
				s.BattleMons[battlerAtk].SetType(ctx.MoveType)
			}
		}

		fixedDmg := eng.DoFixedDamageMoveCalc(&ctx)
		if fixedDmg != math.MaxInt32 {
			if fixedDmg < 0 {
				fixedDmg = 0
			}
			if fixedDmg > math.MaxUint16 {
				fixedDmg = math.MaxUint16
			}
			sim = state.SimulatedDamage{
				Minimum: uint16(fixedDmg),
				Median:  uint16(fixedDmg),
				Maximum: uint16(fixedDmg),
			}
		} else if eff == constants.EffectTripleKick {
			strikes := s.Snap.GetMoveStrikeCount(move)
			if strikes == 0 {
				strikes = 3
			}
			var sumMin, sumMed, sumMax int32
			for s.MultiHitCounter = strikes; s.MultiHitCounter > 0; s.MultiHitCounter-- {
				oneHit := eng.CalculateMoveDamageVars(&ctx)
				sumMin += eng.ApplyModifiersAfterDmgRoll(&ctx, getDamageByRollType(oneHit, DmgRollLowest))
				sumMed += eng.ApplyModifiersAfterDmgRoll(&ctx, getDamageByRollType(oneHit, DmgRollDefault))
				sumMax += eng.ApplyModifiersAfterDmgRoll(&ctx, getDamageByRollType(oneHit, DmgRollHighest))
			}
			sim = clampSimDamage(sumMin, sumMed, sumMax)
		} else {
			rawDmg := eng.CalculateMoveDamageVars(&ctx)
			dMin := eng.ApplyModifiersAfterDmgRoll(&ctx, getDamageByRollType(rawDmg, DmgRollLowest))
			dMed := eng.ApplyModifiersAfterDmgRoll(&ctx, getDamageByRollType(rawDmg, DmgRollDefault))
			dMax := eng.ApplyModifiersAfterDmgRoll(&ctx, getDamageByRollType(rawDmg, DmgRollHighest))

			// Multi-hit multiplier (Skill Link / Loaded Dice / fixed strikes)
			mult := int32(1)
			if sc := s.Snap.GetMoveStrikeCount(move); sc > 1 {
				mult = int32(sc)
			} else if s.Snap.IsMultiHitMove(move) {
				if ctx.AbilityAtk == constants.AbilitySkillLink {
					mult = 5
				} else if ctx.HoldEffectAtk == constants.HoldEffectLoadedDice {
					mult = 4
				} else {
					mult = 2
				}
			}
			if mult > 1 {
				dMin *= mult
				dMed *= mult
				dMax *= mult
			}
			sim = clampSimDamage(dMin, dMed, dMax)
		}
	}

	// Restore temporary settings
	s.BattleMons[battlerAtk].Types = savedTypes
	s.Struct.DynamicMoveType = prevDynType
	s.Struct.SwapDamageCategory = prevSwapCat
	s.Struct.MagnitudeBasePower = prevMagBP
	s.Struct.PresentBasePower = prevPresBP
	s.MultiHitCounter = prevMulti
	if toggledAtk {
		eng.SetActiveGimmick(battlerAtk, state.GimmickNone)
	}
	if toggledDef {
		eng.SetActiveGimmick(battlerDef, state.GimmickNone)
	}
	return sim, ctx.TypeEffectivenessModifier
}

func clampSimDamage(dMin, dMed, dMax int32) state.SimulatedDamage {
	clamp := func(v int32) uint16 {
		if v < 0 {
			return 0
		}
		if v > math.MaxUint16 {
			return math.MaxUint16
		}
		return uint16(v)
	}
	return state.SimulatedDamage{Minimum: clamp(dMin), Median: clamp(dMed), Maximum: clamp(dMax)}
}

// AIGetDamage devuelve el daño estimado para moveIndex según contexto (Conservative usa Minimum, Risky/Defending según reglas PBH).
func AIGetDamage(s *state.BattleState, battlerAtk, battlerDef constants.BattlerID, moveIndex uint8, calcCtx DamageCalcContext, aiData *state.AiLogicData) uint32 {
	if moveIndex >= constants.MaxMonMoves {
		return 0
	}
	dmg := aiData.SimulatedDmg[battlerAtk][battlerDef][moveIndex]
	if calcCtx == AIAttacking {
		if IsAIFlagPresent(s, battlerAtk, constants.AIFlagConservative) {
			return uint32(dmg.Minimum)
		}
		if IsAIFlagPresent(s, battlerAtk, constants.AIFlagRisky) {
			return uint32(dmg.Maximum)
		}
		return uint32(dmg.Median)
	}
	// AIDefending: conservative assumes max incoming roll, risky assumes min roll
	if IsAIFlagPresent(s, battlerDef, constants.AIFlagConservative) {
		return uint32(dmg.Maximum)
	}
	if IsAIFlagPresent(s, battlerDef, constants.AIFlagRisky) {
		return uint32(dmg.Minimum)
	}
	return uint32(dmg.Median)
}

// AIGetMoveEffectiveness devuelve el multiplicador de efectividad de move contra battlerDef.
func AIGetMoveEffectiveness(eng *engine.Engine, move constants.Move, battlerAtk, battlerDef constants.BattlerID) mathutil.UQ4_12 {
	s := eng.S
	moves := GetMovesArray(s, battlerAtk)
	for i := 0; i < constants.MaxMonMoves; i++ {
		if moves[i] == move && s.AILogic.Effectiveness[battlerAtk][battlerDef][i] != 0 {
			return s.AILogic.Effectiveness[battlerAtk][battlerDef][i]
		}
	}
	ctx := state.BattleContext{
		AICalc:        true,
		BattlerAtk:    battlerAtk,
		BattlerDef:    battlerDef,
		Move:          move,
		ChosenMove:    move,
		MoveType:      s.Snap.GetMoveType(move),
		AbilityAtk:    s.AILogic.Abilities[battlerAtk],
		AbilityDef:    s.AILogic.Abilities[battlerDef],
		HoldEffectAtk: s.AILogic.HoldEffects[battlerAtk],
		HoldEffectDef: s.AILogic.HoldEffects[battlerDef],
		Weather:       AIGetWeather(s),
		FieldStatuses: s.FieldStatuses,
	}
	return eng.CalcTypeEffectivenessMultiplier(&ctx)
}

// --- Bloqueos de objetivo, velocidad y cálculos de KO ---

// AICanMoveBeBlockedByTarget evalúa si el objetivo anulará el movimiento por habilidad/terreno/polvo/Bromista
// (PBH: AI_CanMoveBeBlockedByTarget).
func AICanMoveBeBlockedByTarget(eng *engine.Engine, ctx *state.BattleContext) bool {
	s := eng.S
	if eng.IsBattleMoveStatus(ctx.Move) && ctx.AbilityDef == constants.AbilityGoodAsGold &&
		!s.IsBattlerAlly(ctx.BattlerAtk, ctx.BattlerDef) {
		return true
	}
	if s.Snap.IsPowderMove(ctx.Move) && !eng.IsAffectedByPowderMove(ctx.BattlerDef, ctx.AbilityDef, ctx.HoldEffectDef) {
		return true
	}
	if s.Snap.IsSoundMove(ctx.Move) && ctx.AbilityDef == constants.AbilitySoundproof {
		return true
	}
	if s.Snap.IsBallisticMove(ctx.Move) && ctx.AbilityDef == constants.AbilityBulletproof {
		return true
	}
	if s.Snap.IsWindMove(ctx.Move) && ctx.AbilityDef == constants.AbilityWindRider {
		return true
	}
	// Type-absorbing abilities
	switch ctx.AbilityDef {
	case constants.AbilityLevitate, constants.AbilityEarthEater:
		if ctx.MoveType == constants.TypeGround && !AIIsBattlerGrounded(eng, ctx.BattlerDef) {
			return true
		}
	case constants.AbilityWaterAbsorb, constants.AbilityStormDrain, constants.AbilityDrySkin:
		if ctx.MoveType == constants.TypeWater {
			return true
		}
	case constants.AbilityVoltAbsorb, constants.AbilityLightningRod, constants.AbilityMotorDrive:
		if ctx.MoveType == constants.TypeElectric {
			return true
		}
	case constants.AbilityFlashFire, constants.AbilityWellBakedBody:
		if ctx.MoveType == constants.TypeFire {
			return true
		}
	case constants.AbilitySapSipper:
		if ctx.MoveType == constants.TypeGrass {
			return true
		}
	case constants.AbilityWonderGuard:
		if !eng.IsBattleMoveStatus(ctx.Move) && ctx.TypeEffectivenessModifier <= mathutil.UQ4_12One {
			return true
		}
	}
	if AIIsPriorityBlocked(eng, ctx.BattlerAtk, ctx.BattlerDef, ctx.Move, &s.AILogic) {
		return true
	}
	return false
}

// AIIsPriorityBlocked comprueba si Dazzling/Armor Tail/Queenly Majesty, Campo Psíquico o Bromista vs Siniestro bloquean move.
func AIIsPriorityBlocked(eng *engine.Engine, battlerAtk, battlerDef constants.BattlerID, move constants.Move, aiData *state.AiLogicData) bool {
	s := eng.S
	if s.IsBattlerAlly(battlerAtk, battlerDef) {
		return false
	}
	prio := eng.GetBattleMovePriority(battlerAtk, aiData.Abilities[battlerAtk], move)
	if prio <= 0 {
		return false
	}
	if engine.IsDazzlingAbility(aiData.Abilities[battlerDef]) ||
		(s.IsDoubleBattle() && s.IsBattlerAlive(constants.BattlePartner(battlerDef)) &&
			engine.IsDazzlingAbility(aiData.Abilities[constants.BattlePartner(battlerDef)])) {
		return true
	}
	if eng.IsPsychicTerrainAffected(battlerDef, aiData.Abilities[battlerDef], aiData.HoldEffects[battlerDef], s.FieldStatuses) {
		return true
	}
	if eng.IsBattleMoveStatus(move) && aiData.Abilities[battlerAtk] == constants.AbilityPrankster &&
		s.BattleCfg.PranksterDarkTypes >= constants.Gen7 && eng.HasAnyType(battlerDef, false, constants.TypeDark) {
		return true
	}
	return false
}

// AIWhoStrikesFirst compara quién actúa antes entre battlerAI y battlerDef (PBH: AI_WhoStrikesFirst).
func AIWhoStrikesFirst(eng *engine.Engine, battlerAI, battlerDef constants.BattlerID, aiMove, playerMove constants.Move, considerPrio ConsiderPriority) int32 {
	s := eng.S
	if considerPrio == ConsiderPriorityCheck {
		pAI := eng.GetBattleMovePriority(battlerAI, s.AILogic.Abilities[battlerAI], aiMove)
		pDef := eng.GetBattleMovePriority(battlerDef, s.AILogic.Abilities[battlerDef], playerMove)
		if pAI > pDef {
			return AIOrderFaster
		}
		if pAI < pDef {
			return AIOrderSlower
		}
	}
	spAI := s.AILogic.SpeedStats[battlerAI]
	spDef := s.AILogic.SpeedStats[battlerDef]
	if s.FieldStatuses&constants.StatusFieldTrickRoom != 0 {
		if spAI < spDef {
			return AIOrderFaster
		}
		if spAI > spDef {
			return AIOrderSlower
		}
	} else {
		if spAI > spDef {
			return AIOrderFaster
		}
		if spAI < spDef {
			return AIOrderSlower
		}
	}
	if IsAIFlagPresent(s, battlerAI, constants.AIFlagRisky) {
		return AIOrderFaster
	}
	return AIOrderSlower
}

// AIIsFaster devuelve true si battlerAI golpea antes que battlerDef.
func AIIsFaster(eng *engine.Engine, battlerAI, battlerDef constants.BattlerID, aiMove, playerMove constants.Move, considerPrio ConsiderPriority) bool {
	return AIWhoStrikesFirst(eng, battlerAI, battlerDef, aiMove, playerMove, considerPrio) == AIOrderFaster
}

// AIIsSlower devuelve true si battlerAI golpea después de battlerDef.
func AIIsSlower(eng *engine.Engine, battlerAI, battlerDef constants.BattlerID, aiMove, playerMove constants.Move, considerPrio ConsiderPriority) bool {
	return AIWhoStrikesFirst(eng, battlerAI, battlerDef, aiMove, playerMove, considerPrio) == AIOrderSlower
}

// GetNoOfHitsToKO calcula cuántos golpes de daño dmg se necesitan para debilitar hp (PBH: GetNoOfHitsToKO).
func GetNoOfHitsToKO(dmg uint32, hp int32) uint32 {
	if dmg == 0 {
		return UnknownNoOfHits
	}
	if hp <= 0 {
		return 1
	}
	return (uint32(hp) + dmg - 1) / dmg
}

// CanEndureHit comprueba si battler resistiría un golpe letal con Robustez o Banda Focus (PBH: CanEndureHit).
func CanEndureHit(eng *engine.Engine, battler, attacker constants.BattlerID, move constants.Move) bool {
	s := eng.S
	if !s.IsBattlerAtMaxHP(battler) {
		return false
	}
	if s.Snap.GetMoveStrikeCount(move) > 1 || s.Snap.IsMultiHitMove(move) {
		return false
	}
	ab := AIGetMoldBreakerSanitizedAbility(eng, attacker, s.AILogic.Abilities[attacker], s.AILogic.Abilities[battler], s.AILogic.HoldEffects[battler], move)
	if ab == constants.AbilitySturdy && s.BattleCfg.Sturdy >= constants.Gen5 {
		return true
	}
	if s.AILogic.HoldEffects[battler] == constants.HoldEffectFocusSash {
		return true
	}
	return false
}

// GetNoOfHitsToKOBattler calcula golpes para KO considerando Robustez/Focus Sash si considerEndure==ConsiderEndure.
func GetNoOfHitsToKOBattler(eng *engine.Engine, battlerAtk, battlerDef constants.BattlerID, moveIndex uint8, calcCtx DamageCalcContext, considerEndure AIConsiderEndure) uint32 {
	s := eng.S
	dmg := AIGetDamage(s, battlerAtk, battlerDef, moveIndex, calcCtx, &s.AILogic)
	hits := GetNoOfHitsToKO(dmg, int32(s.BattleMons[battlerDef].HP))
	if hits == 1 && considerEndure == ConsiderEndure {
		moves := GetMovesArray(s, battlerAtk)
		if CanEndureHit(eng, battlerDef, battlerAtk, moves[moveIndex]) {
			hits = 2
		}
	}
	return hits
}

// GetBestNoOfHitsToKO devuelve el mínimo número de golpes que necesita battlerAtk para debilitar a battlerDef.
func GetBestNoOfHitsToKO(eng *engine.Engine, battlerAtk, battlerDef constants.BattlerID, calcCtx DamageCalcContext) uint32 {
	s := eng.S
	moves := GetMovesArray(s, battlerAtk)
	best := UnknownNoOfHits
	for i := uint8(0); i < constants.MaxMonMoves; i++ {
		if IsMoveUnusable(i, moves[i], s.AILogic.MoveLimitations[battlerAtk]) {
			continue
		}
		h := GetNoOfHitsToKOBattler(eng, battlerAtk, battlerDef, i, calcCtx, ConsiderEndure)
		if h < best {
			best = h
		}
	}
	return best
}

// GetBestDmgFromBattler devuelve el mayor daño simulado que battler puede infligir a target.
func GetBestDmgFromBattler(s *state.BattleState, battler, target constants.BattlerID, calcCtx DamageCalcContext) uint32 {
	moves := GetMovesArray(s, battler)
	var best uint32
	for i := uint8(0); i < constants.MaxMonMoves; i++ {
		if IsMoveUnusable(i, moves[i], s.AILogic.MoveLimitations[battler]) {
			continue
		}
		if d := AIGetDamage(s, battler, target, i, calcCtx, &s.AILogic); d > best {
			best = d
		}
	}
	return best
}

// IsBestDmgMove indica si move iguala el máximo daño simulado de battlerAtk contra battlerDef.
func IsBestDmgMove(s *state.BattleState, battlerAtk, battlerDef constants.BattlerID, calcCtx DamageCalcContext, move constants.Move) bool {
	best := GetBestDmgFromBattler(s, battlerAtk, battlerDef, calcCtx)
	if best == 0 {
		return false
	}
	moves := GetMovesArray(s, battlerAtk)
	for i := uint8(0); i < constants.MaxMonMoves; i++ {
		if moves[i] == move && AIGetDamage(s, battlerAtk, battlerDef, i, calcCtx, &s.AILogic) == best {
			return true
		}
	}
	return false
}

// CanTargetFaintAI devuelve true si algún movimiento conocido de battlerDef puede debilitar a battlerAtk en 1 golpe.
func CanTargetFaintAI(eng *engine.Engine, battlerDef, battlerAtk constants.BattlerID) bool {
	return CanTargetFaintAIWithMod(eng, battlerDef, battlerAtk, 0, 0)
}

// CanTargetFaintAIWithMod comprueba si battlerDef debilita a battlerAtk considerando ajuste de PS (hpMod) y daño (dmgMod).
func CanTargetFaintAIWithMod(eng *engine.Engine, battlerDef, battlerAtk constants.BattlerID, hpMod, dmgMod int32) bool {
	s := eng.S
	if !s.IsBattlerAlive(battlerDef) {
		return false
	}
	effHP := int32(s.BattleMons[battlerAtk].HP) + hpMod
	if effHP > int32(s.BattleMons[battlerAtk].MaxHP) {
		effHP = int32(s.BattleMons[battlerAtk].MaxHP)
	}
	if effHP <= 0 {
		return true
	}
	bestDmg := int32(GetBestDmgFromBattler(s, battlerDef, battlerAtk, AIDefending)) + dmgMod
	return bestDmg >= effHP
}

// AIOpponentCanFaintAIWithMod comprueba si algún rival activo puede debilitar a battler tras curar healAmount PS.
func AIOpponentCanFaintAIWithMod(eng *engine.Engine, battler constants.BattlerID, healAmount uint32) bool {
	s := eng.S
	for b := constants.BattlerID(0); uint8(b) < s.BattlersCount; b++ {
		if !s.IsBattlerAlly(battler, b) && s.IsBattlerAlive(b) {
			if CanTargetFaintAIWithMod(eng, b, battler, int32(healAmount), 0) {
				return true
			}
		}
	}
	return false
}

// CanIndexMoveFaintTarget indica si moveIndex debilita a battlerDef en 1 golpe.
func CanIndexMoveFaintTarget(eng *engine.Engine, battlerAtk, battlerDef constants.BattlerID, idx uint8, calcCtx DamageCalcContext) bool {
	return GetNoOfHitsToKOBattler(eng, battlerAtk, battlerDef, idx, calcCtx, ConsiderEndure) == 1
}

// CanAIFaintTarget indica si battlerAtk tiene algún movimiento que debilite a battlerDef en <= numHits golpes.
func CanAIFaintTarget(eng *engine.Engine, battlerAtk, battlerDef constants.BattlerID, numHits uint32) bool {
	return GetBestNoOfHitsToKO(eng, battlerAtk, battlerDef, AIAttacking) <= numHits
}

// AIExpectsToFaintPlayer devuelve true si el movimiento elegido por la IA espera debilitar al objetivo en 1 golpe.
func AIExpectsToFaintPlayer(eng *engine.Engine, battler constants.BattlerID) bool {
	s := eng.S
	target := s.AIBattle.ChosenTarget[battler]
	idx := s.AIBattle.ChosenMoveIndex[battler]
	if uint8(target) >= s.BattlersCount || idx >= constants.MaxMonMoves || !s.IsBattlerAlive(target) {
		return false
	}
	return CanIndexMoveFaintTarget(eng, battler, target, idx, AIAttacking) &&
		AIIsFaster(eng, battler, target, s.BattleMons[battler].Moves[idx], GetIncomingMove(eng, battler, target, &s.AILogic), ConsiderPriorityCheck)
}

// --- Predicados de movimientos, categorías, efectos y estados ---

func HasMove(s *state.BattleState, battler constants.BattlerID, move constants.Move) bool {
	for _, m := range GetMovesArray(s, battler) {
		if m == move {
			return true
		}
	}
	return false
}

func HasDamagingMove(eng *engine.Engine, battler constants.BattlerID) bool {
	for _, m := range GetMovesArray(eng.S, battler) {
		if m != constants.MoveNone && m != constants.MoveUnavailable && !eng.IsBattleMoveStatus(m) {
			return true
		}
	}
	return false
}

func HasDamagingMoveOfType(eng *engine.Engine, battler constants.BattlerID, t constants.Type) bool {
	for _, m := range GetMovesArray(eng.S, battler) {
		if m != constants.MoveNone && m != constants.MoveUnavailable && !eng.IsBattleMoveStatus(m) && eng.S.Snap.GetMoveType(m) == t {
			return true
		}
	}
	return false
}

func HasMoveWithCategory(eng *engine.Engine, battler constants.BattlerID, cat constants.DamageCategory) bool {
	for _, m := range GetMovesArray(eng.S, battler) {
		if m != constants.MoveNone && m != constants.MoveUnavailable && eng.S.Snap.GetMoveCategory(m) == cat {
			return true
		}
	}
	return false
}

func HasMoveWithEffect(s *state.BattleState, battler constants.BattlerID, eff constants.BattleMoveEffects) bool {
	for _, m := range GetMovesArray(s, battler) {
		if m != constants.MoveNone && m != constants.MoveUnavailable && s.Snap.GetMoveEffect(m) == eff {
			return true
		}
	}
	return false
}

func HasBattlerSideMoveWithEffect(s *state.BattleState, battler constants.BattlerID, eff constants.BattleMoveEffects) bool {
	if HasMoveWithEffect(s, battler, eff) {
		return true
	}
	if HasPartnerIgnoreFlags(s, battler) && HasMoveWithEffect(s, constants.BattlePartner(battler), eff) {
		return true
	}
	return false
}

func HasMoveWithAdditionalEffect(s *state.BattleState, battler constants.BattlerID, eff constants.MoveEffect) bool {
	for _, m := range GetMovesArray(s, battler) {
		if m != constants.MoveNone && m != constants.MoveUnavailable && s.Snap.MoveHasAdditionalEffect(m, eff) {
			return true
		}
	}
	return false
}

func HasBattlerSideMoveWithAdditionalEffect(s *state.BattleState, battler constants.BattlerID, eff constants.MoveEffect) bool {
	if HasMoveWithAdditionalEffect(s, battler, eff) {
		return true
	}
	if HasPartnerIgnoreFlags(s, battler) && HasMoveWithAdditionalEffect(s, constants.BattlePartner(battler), eff) {
		return true
	}
	return false
}

func HasNonVolatileMoveEffect(s *state.BattleState, battler constants.BattlerID, eff constants.MoveEffect) bool {
	for _, m := range GetMovesArray(s, battler) {
		if m != constants.MoveNone && m != constants.MoveUnavailable &&
			s.Snap.GetMoveEffect(m) == constants.EffectNonVolatileStatus &&
			s.Snap.GetMoveNonVolatileStatus(m) == eff {
			return true
		}
	}
	return false
}

func HasMoveWithFlag(s *state.BattleState, battler constants.BattlerID, pred func(constants.Move) bool) bool {
	for _, m := range GetMovesArray(s, battler) {
		if m != constants.MoveNone && m != constants.MoveUnavailable && pred(m) {
			return true
		}
	}
	return false
}

func HasMoveWithLowAccuracy(s *state.BattleState, battlerAtk, battlerDef constants.BattlerID, threshold uint8, ignoreStatus bool) bool {
	moves := GetMovesArray(s, battlerAtk)
	for i := 0; i < constants.MaxMonMoves; i++ {
		m := moves[i]
		if m == constants.MoveNone || m == constants.MoveUnavailable {
			continue
		}
		if ignoreStatus && s.Snap.GetMoveCategory(m) == constants.DamageCategoryStatus {
			continue
		}
		acc := s.AILogic.MoveAccuracy[battlerAtk][battlerDef][i]
		if acc > 0 && acc <= threshold {
			return true
		}
	}
	return false
}

func HasHealingEffect(s *state.BattleState, battler constants.BattlerID) bool {
	for _, m := range GetMovesArray(s, battler) {
		switch s.Snap.GetMoveEffect(m) {
		case constants.EffectRestoreHP, constants.EffectSoftboiled, constants.EffectRoost,
			constants.EffectMorningSun, constants.EffectSynthesis, constants.EffectMoonlight,
			constants.EffectShoreUp, constants.EffectRest, constants.EffectWish, constants.EffectStrengthSap:
			return true
		}
	}
	return false
}

func IsHazardMove(s *state.BattleState, move constants.Move) bool {
	switch s.Snap.GetMoveEffect(move) {
	case constants.EffectSpikes, constants.EffectToxicSpikes, constants.EffectStealthRock, constants.EffectStickyWeb:
		return true
	}
	return false
}

func IsHazardClearingMove(s *state.BattleState, move constants.Move) bool {
	switch s.Snap.GetMoveEffect(move) {
	case constants.EffectRapidSpin, constants.EffectDefog, constants.EffectTidyUp, constants.EffectCourtChange:
		return true
	}
	return false
}

func IsSwitchOutEffect(eff constants.BattleMoveEffects) bool {
	switch eff {
	case constants.EffectHitEscape, constants.EffectPartingShot, constants.EffectBatonPass,
		constants.EffectTeleport, constants.EffectWeatherAndSwitch, constants.EffectShedTail:
		return true
	}
	return false
}

func IsStatRaisingEffect(eff constants.BattleMoveEffects) bool {
	switch eff {
	case constants.EffectAttackUp, constants.EffectAttackUp2, constants.EffectDefenseUp, constants.EffectDefenseUp2,
		constants.EffectSpeedUp, constants.EffectSpeedUp2, constants.EffectSpecialAttackUp, constants.EffectSpecialAttackUp2,
		constants.EffectSpecialDefenseUp, constants.EffectSpecialDefenseUp2, constants.EffectDragonDance,
		constants.EffectCalmMind, constants.EffectBulkUp, constants.EffectQuiverDance, constants.EffectShellSmash,
		constants.EffectCoil, constants.EffectShiftGear, constants.EffectGrowth,
		constants.EffectBellyDrum, constants.EffectVictoryDance, constants.EffectTidyUp, constants.EffectGeomancy:
		return true
	}
	return false
}

func IsSelfSacrificeEffect(s *state.BattleState, move constants.Move) bool {
	return s.Snap.IsExplosionMove(move) || s.Snap.GetMoveEffect(move) == constants.EffectFinalGambit ||
		s.Snap.GetMoveEffect(move) == constants.EffectMemento || s.Snap.GetMoveEffect(move) == constants.EffectHealingWish ||
		s.Snap.GetMoveEffect(move) == constants.EffectLunarDance
}

// GetAIExplosionChanceFromHP interpola la probabilidad de Explosión según el % de PS (PBH: GetAIExplosionChanceFromHP).
func GetAIExplosionChanceFromHP(cfg configAICfgAlias, hpPercent uint8) int {
	hp := int(hpPercent)
	if hp >= cfg.ExplosionHigherHPThreshold {
		return cfg.ExplosionMinimumChance
	}
	if hp <= cfg.ExplosionLowerHPThreshold {
		return cfg.ExplosionMaximumChance
	}
	return cfg.ExplosionHigherHPThreshold - hp
}

type configAICfgAlias = struct {
	ExplosionLowerHPThreshold  int
	ExplosionHigherHPThreshold int
	ExplosionMinimumChance     int
	ExplosionMaximumChance     int
}

// ShouldFinalGambit evalúa si la IA considera usar Sacrificio (PBH: ShouldFinalGambit).
func ShouldFinalGambit(s *state.BattleState, battlerAtk, battlerDef constants.BattlerID, aiIsFaster bool) bool {
	if !s.AILogic.ShouldConsiderFinalGambit || !aiIsFaster {
		return false
	}
	if IsAIFlagPresent(s, battlerAtk, constants.AIFlagOmniscient) {
		return s.BattleMons[battlerAtk].HP >= s.BattleMons[battlerDef].HP
	}
	return s.AILogic.HPPercents[battlerAtk] >= s.AILogic.HPPercents[battlerDef] &&
		s.Snap.Species[s.BattleMons[battlerAtk].Species].BaseHP >= s.Snap.Species[s.BattleMons[battlerDef].Species].BaseHP
}

// ShouldConsiderSelfSacrificeDamageEffect determina si la IA admite movimientos de autosacrificio dañinos.
func ShouldConsiderSelfSacrificeDamageEffect(s *state.BattleState, battlerAtk, battlerDef constants.BattlerID, move constants.Move, aiIsFaster bool) bool {
	if s.AICfg.LastMonPrefersNotSacrifice && CountUsablePartyMons(s, battlerAtk) == 0 {
		return false
	}
	if IsAIFlagPresent(s, battlerAtk, constants.AIFlagWillSuicide) {
		return true
	}
	if !s.IsDoubleBattle() && s.Snap.IsExplosionMove(move) && s.AILogic.ShouldConsiderExplosion {
		return true
	}
	if s.Snap.GetMoveEffect(move) == constants.EffectFinalGambit {
		return ShouldFinalGambit(s, battlerAtk, battlerDef, aiIsFaster)
	}
	return false
}

// --- Predicados de stats, habilidades, estados, pantallas, recuperación y gimmicks ---

func CountPositiveStatStages(s *state.BattleState, battler constants.BattlerID) uint32 {
	var total uint32
	for st := constants.StatAtk; st < constants.NumBattleStats; st++ {
		if s.BattleMons[battler].StatStages[st] > constants.DefaultStatStage {
			total += uint32(s.BattleMons[battler].StatStages[st] - constants.DefaultStatStage)
		}
	}
	return total
}

func CountNegativeStatStages(s *state.BattleState, battler constants.BattlerID) uint32 {
	var total uint32
	for st := constants.StatAtk; st < constants.NumBattleStats; st++ {
		if s.BattleMons[battler].StatStages[st] < constants.DefaultStatStage {
			total += uint32(constants.DefaultStatStage - s.BattleMons[battler].StatStages[st])
		}
	}
	return total
}

func AnyStatIsRaised(s *state.BattleState, battler constants.BattlerID) bool {
	return CountPositiveStatStages(s, battler) > 0
}

func BattlerStatCanRise(eng *engine.Engine, battler constants.BattlerID, ability constants.Ability, stat constants.Stat) bool {
	if ability == constants.AbilityContrary {
		return eng.S.BattleMons[battler].StatStages[stat] > constants.MinStatStage
	}
	return eng.S.BattleMons[battler].StatStages[stat] < constants.MaxStatStage
}

func CanLowerStat(eng *engine.Engine, battlerAtk, battlerDef constants.BattlerID, aiData *state.AiLogicData, stat constants.Stat) bool {
	if eng.S.BattleMons[battlerDef].StatStages[stat] <= constants.MinStatStage {
		return false
	}
	if eng.S.SideStatuses[eng.S.GetBattlerSide(battlerDef)]&constants.SideStatusMist != 0 &&
		aiData.Abilities[battlerAtk] != constants.AbilityInfiltrator {
		return false
	}
	abDef := aiData.Abilities[battlerDef]
	if abDef == constants.AbilityClearBody || abDef == constants.AbilityWhiteSmoke ||
		abDef == constants.AbilityFullMetalBody || aiData.HoldEffects[battlerDef] == constants.HoldEffectClearAmulet {
		return false
	}
	if stat == constants.StatAtk && abDef == constants.AbilityHyperCutter {
		return false
	}
	if stat == constants.StatDef && abDef == constants.AbilityBigPecks {
		return false
	}
	if stat == constants.StatAcc && (abDef == constants.AbilityKeenEye || abDef == constants.AbilityMindsEye) {
		return false
	}
	return true
}

func AIIsAbilityOnSide(s *state.BattleState, battler constants.BattlerID, ability constants.Ability) bool {
	if s.AILogic.Abilities[battler] == ability {
		return true
	}
	if HasPartnerIgnoreFlags(s, battler) && s.AILogic.Abilities[constants.BattlePartner(battler)] == ability {
		return true
	}
	return false
}

func AIIsDamagedByRecoil(s *state.BattleState, battler constants.BattlerID) bool {
	ab := s.AILogic.Abilities[battler]
	return ab != constants.AbilityMagicGuard && ab != constants.AbilityRockHead
}

func IsMoxieTypeAbility(ab constants.Ability) bool {
	switch ab {
	case constants.AbilityMoxie, constants.AbilityChillingNeigh, constants.AbilityAsOneIceRider,
		constants.AbilityGrimNeigh, constants.AbilityAsOneShadowRider, constants.AbilityBeastBoost,
		constants.AbilitySoulHeart:
		return true
	}
	return false
}

func DoesAbilityRaiseStatsWhenLowered(ab constants.Ability) bool {
	return ab == constants.AbilityDefiant || ab == constants.AbilityCompetitive || ab == constants.AbilityContrary
}

func AICanBattlerEscape(eng *engine.Engine, battler constants.BattlerID) bool {
	return eng.CanBattlerSwitch(battler)
}

func IsBattlerTrapped(eng *engine.Engine, battlerAtk, battlerDef constants.BattlerID) bool {
	return !eng.CanBattlerSwitch(battlerDef)
}

// GetIncomingMove devuelve el movimiento predicho del rival o su mejor movimiento dañino.
func GetIncomingMove(eng *engine.Engine, battler, opposingBattler constants.BattlerID, aiData *state.AiLogicData) constants.Move {
	s := eng.S
	if aiData.PredictingMove && aiData.PredictedMove[opposingBattler] != constants.MoveNone {
		return aiData.PredictedMove[opposingBattler]
	}
	moves := GetMovesArray(s, opposingBattler)
	var bestMove constants.Move
	var bestDmg uint32
	for i := uint8(0); i < constants.MaxMonMoves; i++ {
		if IsMoveUnusable(i, moves[i], aiData.MoveLimitations[opposingBattler]) {
			continue
		}
		if d := AIGetDamage(s, opposingBattler, battler, i, AIDefending, aiData); d > bestDmg {
			bestDmg = d
			bestMove = moves[i]
		}
	}
	return bestMove
}

// IsBattlerPredictedToSwitch indica si la IA predice que battler cambiará este turno.
func IsBattlerPredictedToSwitch(s *state.BattleState, battler constants.BattlerID) bool {
	return s.AILogic.PredictingSwitch && s.AILogic.ShouldSwitch&(1<<uint(battler)) != 0
}

// ShouldCureStatusWithItem indica si conviene curar el estado actual de battler con un objeto de mochila.
func ShouldCureStatusWithItem(s *state.BattleState, battler constants.BattlerID, aiData *state.AiLogicData) bool {
	bm := &s.BattleMons[battler]
	if bm.Status1 == 0 && bm.Volatiles.ConfusionTurns == 0 {
		return false
	}
	ab := aiData.Abilities[battler]
	if ab == constants.AbilityGuts || ab == constants.AbilityQuickFeet || ab == constants.AbilityMarvelScale ||
		(ab == constants.AbilityPoisonHeal && bm.Status1&constants.Status1PsnAny != 0) ||
		(ab == constants.AbilityToxicBoost && bm.Status1&constants.Status1PsnAny != 0) ||
		(ab == constants.AbilityFlareBoost && bm.Status1&constants.Status1Burn != 0) {
		return false
	}
	return true
}

// ShouldRecover evalúa si a battlerAtk le conviene usar un movimiento de recuperación (PBH: ShouldRecover).
func ShouldRecover(eng *engine.Engine, battlerAtk, battlerDef constants.BattlerID, move constants.Move, healPercent uint32) bool {
	s := eng.S
	if s.IsBattlerAtMaxHP(battlerAtk) {
		return false
	}
	if s.BattleMons[battlerAtk].Volatiles.HealBlock {
		return false
	}
	healAmt := uint32(s.BattleMons[battlerAtk].MaxHP) * healPercent / 100
	if healAmt == 0 {
		healAmt = 1
	}
	if CanTargetFaintAIWithMod(eng, battlerDef, battlerAtk, int32(healAmt), 0) {
		return false
	}
	if int(s.AILogic.HPPercents[battlerAtk]) <= s.AICfg.EnableRecoveryThreshold {
		return true
	}
	return CanTargetFaintAI(eng, battlerDef, battlerAtk) && !CanTargetFaintAIWithMod(eng, battlerDef, battlerAtk, int32(healAmt), 0)
}

// ShouldSetScreen indica si conviene colocar Reflejo, Pantalla de Luz o Velo Aurora (PBH: ShouldSetScreen).
func ShouldSetScreen(eng *engine.Engine, battlerAtk, battlerDef constants.BattlerID, eff constants.BattleMoveEffects) bool {
	s := eng.S
	side := s.GetBattlerSide(battlerAtk)
	switch eff {
	case constants.EffectReflect:
		return s.SideStatuses[side]&constants.SideStatusReflect == 0 &&
			(HasMoveWithCategory(eng, battlerDef, constants.DamageCategoryPhysical) || !IsAIBattlerAware(s, battlerDef))
	case constants.EffectLightScreen:
		return s.SideStatuses[side]&constants.SideStatusLightScreen == 0 &&
			(HasMoveWithCategory(eng, battlerDef, constants.DamageCategorySpecial) || !IsAIBattlerAware(s, battlerDef))
	case constants.EffectAuroraVeil:
		return s.SideStatuses[side]&constants.SideStatusAuroraVeil == 0 &&
			AIGetWeather(s)&constants.BWeatherIcyAny != 0
	}
	return false
}

// ShouldRaiseAnyStat indica si conviene boostear alguna estadística ofensiva/defensiva contra battlerDef.
func ShouldRaiseAnyStat(eng *engine.Engine, battlerAtk, battlerDef constants.BattlerID) bool {
	s := eng.S
	if CanTargetFaintAI(eng, battlerDef, battlerAtk) {
		return false
	}
	ab := s.AILogic.Abilities[battlerAtk]
	if HasMoveWithCategory(eng, battlerAtk, constants.DamageCategoryPhysical) && BattlerStatCanRise(eng, battlerAtk, ab, constants.StatAtk) {
		return true
	}
	if HasMoveWithCategory(eng, battlerAtk, constants.DamageCategorySpecial) && BattlerStatCanRise(eng, battlerAtk, ab, constants.StatSpAtk) {
		return true
	}
	if BattlerStatCanRise(eng, battlerAtk, ab, constants.StatSpeed) && AIIsSlower(eng, battlerAtk, battlerDef, constants.MoveNone, constants.MoveNone, DontConsiderPriority) {
		return true
	}
	return false
}

// IncreaseStatUpScore evalúa la utilidad de subir una stat concreta (PBH: IncreaseStatUpScore).
func IncreaseStatUpScore(eng *engine.Engine, battlerAtk, battlerDef constants.BattlerID, statChange StatChange) AIScore {
	s := eng.S
	ab := s.AILogic.Abilities[battlerAtk]
	if ab == constants.AbilityContrary {
		return BadEffect
	}
	if CanTargetFaintAI(eng, battlerDef, battlerAtk) {
		return NoIncrease
	}
	switch statChange {
	case StatChangeAtk, StatChangeAtk2, StatChangeAtk3, StatChangeAtkMax:
		if HasMoveWithCategory(eng, battlerAtk, constants.DamageCategoryPhysical) && BattlerStatCanRise(eng, battlerAtk, ab, constants.StatAtk) {
			if statChange >= StatChangeAtk2 {
				return GoodEffect
			}
			return DecentEffect
		}
	case StatChangeSpAtk, StatChangeSpAtk2, StatChangeSpAtk3:
		if HasMoveWithCategory(eng, battlerAtk, constants.DamageCategorySpecial) && BattlerStatCanRise(eng, battlerAtk, ab, constants.StatSpAtk) {
			if statChange >= StatChangeSpAtk2 {
				return GoodEffect
			}
			return DecentEffect
		}
	case StatChangeSpeed, StatChangeSpeed2, StatChangeSpeed3:
		if BattlerStatCanRise(eng, battlerAtk, ab, constants.StatSpeed) &&
			AIIsSlower(eng, battlerAtk, battlerDef, constants.MoveNone, constants.MoveNone, DontConsiderPriority) {
			return DecentEffect
		}
	case StatChangeDef, StatChangeDef2, StatChangeDef3:
		if BattlerStatCanRise(eng, battlerAtk, ab, constants.StatDef) &&
			HasMoveWithCategory(eng, battlerDef, constants.DamageCategoryPhysical) {
			return WeakEffect
		}
	case StatChangeSpDef, StatChangeSpDef2, StatChangeSpDef3:
		if BattlerStatCanRise(eng, battlerAtk, ab, constants.StatSpDef) &&
			HasMoveWithCategory(eng, battlerDef, constants.DamageCategorySpecial) {
			return WeakEffect
		}
	case StatChangeAcc:
		if BattlerStatCanRise(eng, battlerAtk, ab, constants.StatAcc) &&
			HasMoveWithLowAccuracy(s, battlerAtk, battlerDef, uint8(s.AICfg.LowAccuracyThreshold), false) {
			return WeakEffect
		}
	case StatChangeEvasion:
		if BattlerStatCanRise(eng, battlerAtk, ab, constants.StatEvasion) {
			return WeakEffect
		}
	}
	return NoIncrease
}

// --- Gimmicks de IA (PBH: SetAIUsingGimmick, IsAIUsingGimmick, ShouldUseZMove, DecideTerastal) ---

// SetAIUsingGimmick marca o limpia el bit de uso previsto de gimmick para battler.
func SetAIUsingGimmick(s *state.BattleState, battler constants.BattlerID, use AIConsiderGimmick) {
	if use == UseGimmick {
		s.AIBattle.AIUsingGimmick |= 1 << uint(battler)
	} else {
		s.AIBattle.AIUsingGimmick &^= 1 << uint(battler)
	}
}

// IsAIUsingGimmick devuelve true si la IA decidió activar su gimmick en battler.
func IsAIUsingGimmick(s *state.BattleState, battler constants.BattlerID) bool {
	return s.AIBattle.AIUsingGimmick&(1<<uint(battler)) != 0
}

// ShouldUseZMove determina si conviene activar el Movimiento Z para chosenMove (PBH: ShouldUseZMove).
func ShouldUseZMove(eng *engine.Engine, battlerAtk, battlerDef constants.BattlerID, chosenMove constants.Move) bool {
	s := eng.S
	if s.Struct.Gimmick.UsableGimmick[battlerAtk] != state.GimmickZMove {
		return false
	}
	if !eng.IsViableZMove(battlerAtk, chosenMove) {
		return false
	}
	if eng.IsBattleMoveStatus(chosenMove) {
		return s.AILogic.HPPercents[battlerAtk] <= uint8(s.AICfg.ZEffectRestoreHPHigherThreshold)
	}
	// Si el movimiento base ya debilita en 1 golpe sin Z-Move, conservar el cristal Z.
	dmgNoZ, _ := AICalcDamage(eng, chosenMove, battlerAtk, battlerDef, NoGimmick, NoGimmick, AIGetWeather(s), s.FieldStatuses)
	if uint32(dmgNoZ.Median) >= uint32(s.BattleMons[battlerDef].HP) {
		return false
	}
	dmgZ, _ := AICalcDamage(eng, chosenMove, battlerAtk, battlerDef, UseGimmick, NoGimmick, AIGetWeather(s), s.FieldStatuses)
	return dmgZ.Median > dmgNoZ.Median
}

// DecideTerastal decide de forma inteligente si activar Teracristalización en 1v1 (PBH: DecideTerastal en src/battle_ai_util.c:5401-5520).
func DecideTerastal(eng *engine.Engine, battler constants.BattlerID) {
	s := eng.S
	if s.Struct.Gimmick.UsableGimmick[battler] != state.GimmickTera ||
		!IsAIFlagPresent(s, battler, constants.AIFlagSmartTera) || !IsBattle1v1(s) {
		return
	}
	opp := s.GetOppositeBattler(battler)
	aiMoves := GetMovesArray(s, battler)
	oppMoves := GetMovesArray(s, opp)

	var dealtWithout [constants.MaxMonMoves]state.SimulatedDamage
	var takenWith [constants.MaxMonMoves]state.SimulatedDamage
	var effTakenWith [constants.MaxMonMoves]mathutil.UQ4_12

	for i := uint8(0); i < constants.MaxMonMoves; i++ {
		if !IsMoveUnusable(i, aiMoves[i], s.AILogic.MoveLimitations[battler]) && !eng.IsBattleMoveStatus(aiMoves[i]) {
			dealtWithout[i], _ = AICalcDamage(eng, aiMoves[i], battler, opp, NoGimmick, NoGimmick, AIGetWeather(s), s.FieldStatuses)
		}
		if !IsMoveUnusable(i, oppMoves[i], s.AILogic.MoveLimitations[opp]) && !eng.IsBattleMoveStatus(oppMoves[i]) {
			takenWith[i], effTakenWith[i] = AICalcDamage(eng, oppMoves[i], opp, battler, UseGimmick, UseGimmick, AIGetWeather(s), s.FieldStatuses)
		}
	}

	aiHP := uint32(s.BattleMons[battler].HP)
	oppHP := uint32(s.BattleMons[opp].HP)
	enablesKO := false
	avoidsKO := false
	var maxTakenNoTera, maxTakenWithTera uint32

	for i := 0; i < constants.MaxMonMoves; i++ {
		if uint32(s.AILogic.SimulatedDmg[battler][opp][i].Median) >= oppHP && uint32(dealtWithout[i].Median) < oppHP {
			enablesKO = true
		}
		if uint32(s.AILogic.SimulatedDmg[opp][battler][i].Median) > maxTakenNoTera {
			maxTakenNoTera = uint32(s.AILogic.SimulatedDmg[opp][battler][i].Median)
		}
		if uint32(takenWith[i].Median) > maxTakenWithTera {
			maxTakenWithTera = uint32(takenWith[i].Median)
		}
	}
	if maxTakenNoTera >= aiHP && maxTakenWithTera < aiHP {
		avoidsKO = true
	}

	res := NoGimmick
	if enablesKO || avoidsKO {
		res = UseGimmick
	} else {
		// Conservar Tera proporcionalmente al número de miembros vivos capaces de Teracristalizar.
		party := s.GetBattlerParty(battler)
		numPossible := 0
		if party != nil {
			for i := 0; i < constants.PartySize; i++ {
				if IsValidForBattle(&party[i]) && party[i].Box.TeraType > 0 {
					numPossible++
				}
			}
		}
		conserveChance := 0
		if numPossible > 1 {
			conserveChance = s.AICfg.AIConserveTeraChancePerMon * (numPossible - 1)
		}
		if !s.RNG.RandomPercentage(rng.RNGAIConserveTera, conserveChance) {
			res = UseGimmick
		}
	}

	if res == UseGimmick {
		for i := 0; i < constants.MaxMonMoves; i++ {
			s.AILogic.SimulatedDmg[opp][battler][i] = takenWith[i]
			s.AILogic.Effectiveness[opp][battler][i] = effTakenWith[i]
		}
	} else {
		for i := 0; i < constants.MaxMonMoves; i++ {
			s.AILogic.SimulatedDmg[battler][opp][i] = dealtWithout[i]
		}
	}
	SetAIUsingGimmick(s, battler, res)
}

// IsNaturalEnemy determina pares depredador/rival natural en combates salvajes dobles
// (PBH: IsNaturalEnemy en src/battle_ai_util.c:6253-6276).
func IsNaturalEnemy(s *state.BattleState, speciesAttacker, speciesTarget constants.SpeciesID) bool {
	if !s.BattleCfg.WildNaturalEnemies {
		return false
	}
	switch speciesAttacker {
	case constants.SpeciesZangoose:
		return speciesTarget == constants.SpeciesSeviper
	case constants.SpeciesSeviper:
		return speciesTarget == constants.SpeciesZangoose
	case constants.SpeciesHeatmor:
		return speciesTarget == constants.SpeciesDurant
	case constants.SpeciesDurant:
		return speciesTarget == constants.SpeciesHeatmor
	case constants.SpeciesSableye:
		return speciesTarget == constants.SpeciesCarbink
	case constants.SpeciesMareanie:
		return speciesTarget == constants.SpeciesCorsola
	default:
		return false
	}
}

// GetBattlerSecondaryDamage estima el daño pasivo al fin de turno (quemadura, veneno, clima, drenadoras).
func GetBattlerSecondaryDamage(eng *engine.Engine, battler constants.BattlerID) uint32 {
	s := eng.S
	ab := s.AILogic.Abilities[battler]
	if ab == constants.AbilityMagicGuard {
		return 0
	}
	maxHP := uint32(s.BattleMons[battler].MaxHP)
	var dmg uint32
	if s.BattleMons[battler].Status1&constants.Status1Burn != 0 {
		div := uint32(16)
		if s.BattleCfg.BurnDamage < constants.Gen7 {
			div = 8
		}
		if ab == constants.AbilityHeatproof {
			div *= 2
		}
		dmg += max(1, maxHP/div)
	}
	if s.BattleMons[battler].Status1&constants.Status1Poison != 0 && ab != constants.AbilityPoisonHeal {
		dmg += max(1, maxHP/8)
	}
	if s.BattleMons[battler].Status1&constants.Status1ToxicPoison != 0 && ab != constants.AbilityPoisonHeal {
		dmg += max(1, maxHP/16)
	}
	w := AIGetWeather(s)
	if w&constants.BWeatherSandstorm != 0 &&
		!eng.HasAnyType(battler, false, constants.TypeRock, constants.TypeGround, constants.TypeSteel) &&
		ab != constants.AbilitySandVeil && ab != constants.AbilitySandRush && ab != constants.AbilitySandForce &&
		ab != constants.AbilityOvercoat && s.AILogic.HoldEffects[battler] != constants.HoldEffectSafetyGoggles {
		dmg += max(1, maxHP/16)
	}
	if w&constants.BWeatherHail != 0 &&
		!eng.HasAnyType(battler, false, constants.TypeIce) &&
		ab != constants.AbilityIceBody && ab != constants.AbilitySnowCloak && ab != constants.AbilitySlushRush &&
		ab != constants.AbilityOvercoat && s.AILogic.HoldEffects[battler] != constants.HoldEffectSafetyGoggles {
		dmg += max(1, maxHP/16)
	}
	return dmg
}
