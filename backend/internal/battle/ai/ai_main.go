// PBH Ref: src/battle_ai_main.c, include/battle_ai_main.h
package ai

import (
	"github.com/F4nk1/pokemno/backend/internal/battle/engine"
	"github.com/F4nk1/pokemno/backend/internal/battle/state"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
)

const (
	aiActionDone        uint8 = 1 << 0
	aiActionFlee        uint8 = 1 << 1
	aiActionWatch       uint8 = 1 << 2
	aiActionDoNotAttack uint8 = 1 << 3
)

// ScoreFunc es el tipo de función dinámica personalizada para puntuación de movimientos de IA.
type ScoreFunc func(eng *engine.Engine, battlerAtk, battlerDef constants.BattlerID, move constants.Move, score int32) int32

// SwitchFunc es el tipo de función dinámica personalizada para cambios de IA.
type SwitchFunc func(eng *engine.Engine, battler constants.BattlerID) bool

// Controller implementa state.AIHooks encapsulando los hooks dinámicos por combate sin globales mutables.
type Controller struct {
	DynamicScoreFunc  ScoreFunc
	DynamicSwitchFunc SwitchFunc
}

// NewController crea una nueva instancia aislada de IA de combate.
func NewController() *Controller {
	return &Controller{}
}

// Verificación en tiempo de compilación de la interfaz state.AIHooks.
var _ state.AIHooks = (*Controller)(nil)

// ResetDynamicFunctions limpia los hooks dinámicos de IA del combate (PBH: ResetDynamicAiFunctions).
func (c *Controller) ResetDynamicFunctions(_ *state.BattleState) {
	c.DynamicScoreFunc = nil
	c.DynamicSwitchFunc = nil
}

// SetupItems inicializa BattleHistory y copia los objetos de entrenador elegibles (PBH: BattleAI_SetupItems).
func (c *Controller) SetupItems(s *state.BattleState) {
	s.History = state.BattleHistory{}
	if s.BattleTypeFlags&constants.BattleTypeTrainer == 0 {
		return
	}
	if s.BattleTypeFlags&(constants.BattleTypeLink|constants.BattleTypeSafari|constants.BattleTypeBattleTower|
		constants.BattleTypeEReaderTrainer|constants.BattleTypeSecretBase|constants.BattleTypeFrontier|
		constants.BattleTypeIngamePartner|constants.BattleTypeRecordedLink) != 0 {
		return
	}
	if s.Snap == nil {
		return
	}
	items := s.Snap.GetTrainerItemsFromID(s.Trainer.OpponentA, catalog.TrainerLookupContext{Difficulty: s.Difficulty})
	for _, item := range items {
		if item != constants.ItemNone && int(s.History.ItemsNo) < len(s.History.TrainerItems) {
			s.History.TrainerItems[s.History.ItemsNo] = item
			s.History.ItemsNo++
		}
	}
}

func getWildAIFlags(s *state.BattleState) uint64 {
	var avgLevel uint32
	if s.EnemyParty != nil {
		avgLevel = uint32(s.EnemyParty[0].Level)
		if s.IsDoubleBattle() && s.EnemyParty[1].Level > 0 {
			avgLevel = (uint32(s.EnemyParty[0].Level) + uint32(s.EnemyParty[1].Level)) / 2
		}
	}
	flags := constants.AIFlagCheckBadMove
	if avgLevel >= 20 {
		flags |= constants.AIFlagCheckViability
	}
	if avgLevel >= 60 {
		flags |= constants.AIFlagTryTo2HKO
	}
	if avgLevel >= 80 {
		flags |= constants.AIFlagHPAware
	}
	if s.BattleCfg.VarWildAIFlags != 0 && s.World != nil {
		if extra := s.World.VarGet(s.BattleCfg.VarWildAIFlags); extra != 0 {
			flags |= constants.AIFlag(extra)
		}
	}
	return uint64(flags)
}

func (c *Controller) getAIFlags(s *state.BattleState, trainerID constants.TrainerID, battler constants.BattlerID) uint64 {
	if s.BattleTypeFlags&constants.BattleTypeHasAI == 0 && !IsWildMonSmart(s) {
		return 0
	}
	var flags uint64
	if trainerID == 0xFFFF {
		flags = getWildAIFlags(s)
	} else {
		switch {
		case s.BattleTypeFlags&constants.BattleTypeSafari != 0:
			flags = uint64(constants.AIFlagSafari)
		case s.BattleTypeFlags&constants.BattleTypeRoamer != 0:
			flags = uint64(constants.AIFlagRoaming)
		case s.BattleTypeFlags&constants.BattleTypeFirstBattle != 0:
			flags = uint64(constants.AIFlagFirstBattle)
		case s.BattleTypeFlags&constants.BattleTypeFactory != 0 && s.Frontier != nil:
			flags = s.Frontier.GetFactoryAIScripts(s)
		case s.BattleTypeFlags&(constants.BattleTypeFrontier|constants.BattleTypeEReaderTrainer|constants.BattleTypeTrainerHill|constants.BattleTypeSecretBase) != 0:
			flags = uint64(constants.AIFlagCheckBadMove | constants.AIFlagCheckViability | constants.AIFlagTryToFaint)
		default:
			if s.Snap != nil {
				flags = uint64(s.Snap.GetTrainerAIFlagsFromID(trainerID, catalog.TrainerLookupContext{Difficulty: s.Difficulty, PartnerDifficulty: s.Difficulty}))
			}
		}
	}
	if s.IsDoubleBattle() && flags != 0 {
		flags |= uint64(constants.AIFlagDoubleBattle)
	}
	if constants.AIFlag(flags)&constants.AIFlagSmartSwitching != 0 {
		flags |= uint64(constants.AIFlagSmartMonChoices)
	}
	if constants.AIFlag(flags)&constants.AIFlagPredictIncomingMon != 0 {
		flags |= uint64(constants.AIFlagPredictSwitch)
	}
	if c.DynamicScoreFunc != nil {
		flags |= uint64(constants.AIFlagDynamicFunc)
	}
	_ = battler
	return flags
}

// SetupFlags asigna las banderas AI_FLAG_* a todos los combatientes del encuentro (PBH: BattleAI_SetupFlags).
func (c *Controller) SetupFlags(s *state.BattleState) {
	partnerTrainerID := constants.TrainerPartner(uint16(s.PartnerID), false)
	if IsAIVsAIBattle(s) {
		s.AIThinking.AIFlags[constants.BBattler0] = c.getAIFlags(s, partnerTrainerID, constants.BBattler0)
	} else {
		s.AIThinking.AIFlags[constants.BBattler0] = 0
	}

	if IsWildMonSmart(s) && s.BattleTypeFlags&(constants.BattleTypeLink|constants.BattleTypeTrainer) == 0 {
		s.AIThinking.AIFlags[constants.BBattler1] = c.getAIFlags(s, 0xFFFF, constants.BBattler1)
		s.AIThinking.AIFlags[constants.BBattler3] = c.getAIFlags(s, 0xFFFF, constants.BBattler3)
		if s.BattleCfg.WildNaturalEnemies && s.IsDoubleBattle() && s.EnemyParty != nil {
			spL := s.EnemyParty[0].Box.EffectiveSpecies()
			spR := s.EnemyParty[1].Box.EffectiveSpecies()
			if IsNaturalEnemy(s, spL, spR) {
				s.AIThinking.AIFlags[constants.BBattler1] |= uint64(constants.AIFlagAttacksPartner)
			}
			if IsNaturalEnemy(s, spR, spL) {
				s.AIThinking.AIFlags[constants.BBattler3] |= uint64(constants.AIFlagAttacksPartner)
			}
		}
	} else {
		s.AIThinking.AIFlags[constants.BBattler1] = c.getAIFlags(s, s.Trainer.OpponentA, constants.BBattler1)
		if s.Trainer.OpponentB != 0 && s.Trainer.OpponentB != 0xFFFF {
			s.AIThinking.AIFlags[constants.BBattler3] = c.getAIFlags(s, s.Trainer.OpponentB, constants.BBattler3)
		} else {
			s.AIThinking.AIFlags[constants.BBattler3] = s.AIThinking.AIFlags[constants.BBattler1]
		}
	}

	if s.BattleTypeFlags&constants.BattleTypeIngamePartner != 0 {
		s.AIThinking.AIFlags[constants.BBattler2] = c.getAIFlags(s, partnerTrainerID, constants.BBattler1)
	} else if s.IsDoubleBattle() && IsAIVsAIBattle(s) {
		s.AIThinking.AIFlags[constants.BBattler2] = s.AIThinking.AIFlags[constants.BBattler0]
	} else {
		combined := s.AIThinking.AIFlags[constants.BBattler1] | s.AIThinking.AIFlags[constants.BBattler3]
		s.AIThinking.AIFlags[constants.BBattler2] = combined
		s.AIThinking.AIFlags[constants.BBattler0] = combined
	}
}

func copyBattlerDataToAIParty(eng *engine.Engine, pos constants.BattlerPosition, side constants.BattleSide) {
	s := eng.S
	b := s.GetBattlerAtPosition(pos)
	idx := s.BattlerPartyIndexes[b]
	if idx >= constants.PartySize {
		return
	}
	aiMon := &s.AIParty.Mons[side][idx]
	bm := &s.BattleMons[b]
	aiMon.Species = bm.Species
	aiMon.Level = uint16(bm.Level)
	aiMon.Status = bm.Status1
	aiMon.Gender = uint8(eng.GetBattlerGender(b))
	aiMon.IsFainted = false
	aiMon.WasSentInBattle = true
	aiMon.SwitchInCount++
}

// InitPartyStruct inicializa el conocimiento de la IA sobre ambos equipos al inicio del combate (PBH: Ai_InitPartyStruct).
func (c *Controller) InitPartyStruct(s *state.BattleState) {
	eng := engine.NewEngine(s)
	isOmniscient := IsAIFlagPresent(s, constants.BBattler1, constants.AIFlagOmniscient) ||
		IsAIFlagPresent(s, constants.BBattler3, constants.AIFlagOmniscient)
	hasPartyKnowledge := IsAIFlagPresent(s, constants.BBattler1, constants.AIFlagKnowOpponentParty) ||
		IsAIFlagPresent(s, constants.BBattler3, constants.AIFlagKnowOpponentParty)

	s.AIParty.Count[constants.BSidePlayer] = countActiveParty(s.PlayerParty)
	s.AIParty.Count[constants.BSideOpponent] = countActiveParty(s.EnemyParty)

	copyBattlerDataToAIParty(eng, constants.BPositionPlayerLeft, constants.BSidePlayer)
	if s.IsDoubleBattle() {
		copyBattlerDataToAIParty(eng, constants.BPositionPlayerRight, constants.BSidePlayer)
	}
	if s.BattleTypeFlags&constants.BattleTypeIngamePartner != 0 {
		copyBattlerDataToAIParty(eng, constants.BPositionOpponentLeft, constants.BSideOpponent)
		copyBattlerDataToAIParty(eng, constants.BPositionOpponentRight, constants.BSideOpponent)
	}

	if s.PlayerParty == nil {
		return
	}
	for i := 0; i < constants.PartySize; i++ {
		mon := &s.PlayerParty[i]
		sp := mon.Box.EffectiveSpecies()
		if sp == constants.SpeciesNone {
			continue
		}
		if mon.HP == 0 {
			s.AIParty.Mons[constants.BSidePlayer][i].IsFainted = true
		}
		if isOmniscient || hasPartyKnowledge {
			s.AIParty.Mons[constants.BSidePlayer][i].Species = sp
		}
		if isOmniscient {
			s.AIParty.Mons[constants.BSidePlayer][i].Item = mon.Box.HeldItem
			if s.Snap != nil {
				s.AIParty.Mons[constants.BSidePlayer][i].HeldEffect = s.Snap.Items[mon.Box.HeldItem].HoldEffect
				if int(mon.Box.AbilityNum) < len(s.Snap.Species[sp].Abilities) {
					s.AIParty.Mons[constants.BSidePlayer][i].Ability = s.Snap.Species[sp].Abilities[mon.Box.AbilityNum]
				}
			}
			s.AIParty.Mons[constants.BSidePlayer][i].Moves = mon.Box.Moves
		}
	}
}

func countActiveParty(party *[constants.PartySize]entity.Pokemon) uint8 {
	if party == nil {
		return 0
	}
	var cnt uint8
	for i := 0; i < constants.PartySize; i++ {
		if party[i].Box.EffectiveSpecies() != constants.SpeciesNone {
			cnt++
		}
	}
	return cnt
}

// UpdateSwitchInData actualiza la memoria de historial de la IA cuando battler entra al campo (PBH: Ai_UpdateSwitchInData).
func (c *Controller) UpdateSwitchInData(s *state.BattleState, battler constants.BattlerID) {
	eng := engine.NewEngine(s)
	side := s.GetBattlerSide(battler)
	idx := s.BattlerPartyIndexes[battler]
	if idx >= constants.PartySize {
		return
	}
	aiMon := &s.AIParty.Mons[side][idx]
	if aiMon.WasSentInBattle {
		if aiMon.Ability != constants.AbilityNone {
			s.History.Abilities[battler] = aiMon.Ability
		}
		if aiMon.HeldEffect != constants.HoldEffectNone {
			s.History.ItemEffects[battler] = aiMon.HeldEffect
		}
		for i := 0; i < constants.MaxMonMoves; i++ {
			if aiMon.Moves[i] != constants.MoveNone {
				s.History.UsedMoves[battler][i] = aiMon.Moves[i]
			}
		}
		aiMon.SwitchInCount++
		aiMon.Status = s.BattleMons[battler].Status1
	} else {
		s.ClearBattlerMoveHistory(battler)
		s.ClearBattlerAbilityHistory(battler)
		s.ClearBattlerItemEffectHistory(battler)
		copyBattlerDataToAIParty(eng, s.GetBattlerPosition(battler), side)
	}
}

// UpdateFaintData limpia el historial del combatiente y marca IsFainted en AIParty (PBH: Ai_UpdateFaintData).
func (c *Controller) UpdateFaintData(s *state.BattleState, battler constants.BattlerID) {
	side := s.GetBattlerSide(battler)
	idx := s.BattlerPartyIndexes[battler]
	s.ClearBattlerMoveHistory(battler)
	s.ClearBattlerAbilityHistory(battler)
	s.ClearBattlerItemEffectHistory(battler)
	if idx < constants.PartySize {
		s.AIParty.Mons[side][idx].IsFainted = true
	}
}

// --- Precalculo por turno (PBH: SetAiLogicDataForTurn / CalcBattlerAiMovesData) ---

func aiSetMoveAccuracy(eng *engine.Engine, aiData *state.AiLogicData, battlerAtk, battlerDef constants.BattlerID, move constants.Move) uint8 {
	abAtk := aiData.Abilities[battlerAtk]
	abDef := aiData.Abilities[battlerDef]
	if eng.CanMoveSkipAccuracyCalc(battlerAtk, battlerDef, abAtk, abDef, move, state.ResultAICheck) {
		return bypassesAccuracyCalc
	}
	acc := eng.GetTotalAccuracy(battlerAtk, battlerDef, move, abAtk, abDef, aiData.HoldEffects[battlerAtk], aiData.HoldEffects[battlerDef])
	if acc > 100 {
		acc = 100
	}
	return uint8(acc)
}

// CalcBattlerAIMovesData calcula daño simulado, efectividad y precisión para los 4 movimientos de battlerAtk contra battlerDef
// (PBH: CalcBattlerAiMovesData en src/battle_ai_main.c:663-685).
func CalcBattlerAIMovesData(eng *engine.Engine, aiData *state.AiLogicData, battlerAtk, battlerDef constants.BattlerID, weather constants.BattleWeatherFlag, fieldStatus constants.FieldStatus) {
	s := eng.S
	moves := GetMovesArray(s, battlerAtk)
	lims := aiData.MoveLimitations[battlerAtk]
	for i := uint8(0); i < constants.MaxMonMoves; i++ {
		mv := moves[i]
		if IsMoveUnusable(i, mv, lims) {
			aiData.SimulatedDmg[battlerAtk][battlerDef][i] = state.SimulatedDamage{}
			aiData.Effectiveness[battlerAtk][battlerDef][i] = 0
			aiData.MoveAccuracy[battlerAtk][battlerDef][i] = 0
			continue
		}
		dmg, eff := AICalcDamage(eng, mv, battlerAtk, battlerDef, UseGimmick, NoGimmick, weather, fieldStatus)
		aiData.SimulatedDmg[battlerAtk][battlerDef][i] = dmg
		aiData.Effectiveness[battlerAtk][battlerDef][i] = eff
		aiData.MoveAccuracy[battlerAtk][battlerDef][i] = aiSetMoveAccuracy(eng, aiData, battlerAtk, battlerDef, mv)
	}
}

func setBattlerAIMovesData(eng *engine.Engine, aiData *state.AiLogicData, battlerAtk constants.BattlerID, weather constants.BattleWeatherFlag) {
	s := eng.S
	SaveBattlerData(s, battlerAtk)
	SetBattlerData(s, battlerAtk)
	for def := constants.BattlerID(0); uint8(def) < s.BattlersCount; def++ {
		if def == battlerAtk || !s.IsBattlerAlive(def) {
			continue
		}
		SaveBattlerData(s, def)
		SetBattlerData(s, def)
		CalcBattlerAIMovesData(eng, aiData, battlerAtk, def, weather, s.FieldStatuses)
		RestoreBattlerData(s, def)
	}
	RestoreBattlerData(s, battlerAtk)
}

// SetLogicDataForTurn recalcula AiLogicData una vez por turno antes de la selección de acciones
// (PBH: SetAiLogicDataForTurn en src/battle_ai_main.c:707-766).
func (c *Controller) SetLogicDataForTurn(s *state.BattleState) {
	s.AILogic = state.AiLogicData{}
	s.AIBattle.AIUsingGimmick = 0
	if s.BattleTypeFlags&constants.BattleTypeHasAI == 0 && !IsWildMonSmart(s) {
		return
	}
	eng := engine.NewEngine(s)
	s.AILogic.WeatherHasEffect = eng.HasWeatherEffect()
	weather := AIGetWeather(s)

	s.AILogic.AICalcInProgress = true
	for b := constants.BattlerID(0); uint8(b) < s.BattlersCount; b++ {
		if s.IsBattlerAlive(b) {
			SetBattlerAIData(eng, b, &s.AILogic)
		}
	}
	for b := constants.BattlerID(0); uint8(b) < s.BattlersCount; b++ {
		if s.IsBattlerAlive(b) {
			setBattlerAIMovesData(eng, &s.AILogic, b, weather)
		}
	}
	for b := constants.BattlerID(0); uint8(b) < s.BattlersCount; b++ {
		if s.IsOnPlayerSide(b) && CanAIPredictMove(s, b) && s.IsBattlerAlive(b) {
			BattleAISetupAIData(eng, 0xF, b)
			idx := c.chooseMoveOrAction(eng, b)
			if idx < constants.MaxMonMoves {
				s.AILogic.PredictedMove[b] = s.BattleMons[b].Moves[idx]
			}
			s.AILogic.PredictingMove = s.RNG.RandomPercentage(rng.RNGAIPredictMove, s.AICfg.PredictMoveChance)
		}
	}
	s.AILogic.AICalcInProgress = false
}

// BattleAISetupAIData inicializa las puntuaciones base (100 por defecto) preservando AIFlags (PBH: BattleAI_SetupAIData).
func BattleAISetupAIData(eng *engine.Engine, defaultScoreMoves uint8, battler constants.BattlerID) {
	s := eng.S
	flags := s.AIThinking.AIFlags
	s.AIThinking = state.AiThinkingStruct{AIFlags: flags}

	lims := s.AILogic.MoveLimitations[battler]
	for i := uint8(0); i < constants.MaxMonMoves; i++ {
		if lims&(1<<uint(i)) != 0 {
			s.AIThinking.Score[i] = 0
		} else if defaultScoreMoves&1 != 0 {
			s.AIThinking.Score[i] = constants.AIScoreDefault
		} else {
			s.AIThinking.Score[i] = 0
		}
		defaultScoreMoves >>= 1
	}
	s.BattlerTarget = eng.SetRandomTarget(battler)
	s.AIBattle.ChosenTarget[battler] = s.BattlerTarget
}

func (c *Controller) setupAIPredictionData(eng *engine.Engine, battler constants.BattlerID, switchType SwitchType) {
	s := eng.S
	opp := s.GetOppositeBattler(battler)
	s.AILogic.AIPredictionInProgress = true
	if IsAIFlagPresent(s, battler, constants.AIFlagPredictSwitch) && s.IsBattlerAlive(opp) {
		s.AILogic.MostSuitableMonID[opp] = GetMostSuitableMonToSwitchInto(eng, opp, switchType)
		if c.ShouldSwitch(eng, opp) {
			s.AILogic.ShouldSwitch |= 1 << uint(opp)
		}
		s.Struct.PrevTurnSpecies[opp] = s.BattleMons[opp].Species
	}
	s.AILogic.PredictingSwitch = s.RNG.RandomPercentage(rng.RNGAIPredictSwitch, s.AICfg.PredictSwitchChance)
	s.AILogic.AIPredictionInProgress = false
}

// ComputeBattlerDecisions ejecuta predicción, evaluación de cambio y puntuación de movimientos para battler
// (PBH: ComputeBattlerDecisions en src/battle_ai_main.c:366-399).
func (c *Controller) ComputeBattlerDecisions(s *state.BattleState, battler constants.BattlerID) {
	isAI := (s.BattleTypeFlags&constants.BattleTypeHasAI != 0 || IsWildMonSmart(s)) &&
		BattlerHasAI(s, battler) && s.BattleTypeFlags&constants.BattleTypePalace == 0
	if !isAI && !CanAIPredictMove(s, battler) {
		return
	}
	eng := engine.NewEngine(s)
	switchType := SwitchMidBattleOptional
	if IsAIFlagPresent(s, battler, constants.AIFlagRisky) {
		switchType = SwitchAfterKO
	}
	s.AILogic.AICalcInProgress = true

	BattleAISetupAIData(eng, 0xF, battler)
	c.setupAIPredictionData(eng, battler, SwitchMidBattleOptional)

	if isAI {
		s.AILogic.MostSuitableMonID[battler] = GetMostSuitableMonToSwitchInto(eng, battler, switchType)
		if c.ShouldSwitch(eng, battler) {
			s.AILogic.ShouldSwitch |= 1 << uint(battler)
		}
		s.Struct.PrevTurnSpecies[battler] = s.BattleMons[battler].Species
	}

	s.AIBattle.ChosenMoveIndex[battler] = c.BattleAIChooseMoveIndex(eng, battler)
	if isAI {
		if s.AIThinking.AIAction&aiActionFlee != 0 {
			s.AIBattle.ActionFlee = true
		}
		if s.AIThinking.AIAction&aiActionWatch != 0 {
			s.AIBattle.ChoiceWatch = true
		}
	}
	ModifySwitchAfterMoveScoring(eng, battler)
	s.AILogic.AICalcInProgress = false
}

// BattleAIChooseMoveIndex selecciona el mejor índice de movimiento y decide el uso de gimmick (PBH: BattleAI_ChooseMoveIndex).
func (c *Controller) BattleAIChooseMoveIndex(eng *engine.Engine, battler constants.BattlerID) uint8 {
	s := eng.S
	SetAIUsingGimmick(s, battler, UseGimmick)
	expChance := GetAIExplosionChanceFromHP(configAICfgAlias{
		ExplosionLowerHPThreshold:  s.AICfg.ExplosionLowerHPThreshold,
		ExplosionHigherHPThreshold: s.AICfg.ExplosionHigherHPThreshold,
		ExplosionMinimumChance:     s.AICfg.ExplosionMinimumChance,
		ExplosionMaximumChance:     s.AICfg.ExplosionMaximumChance,
	}, s.AILogic.HPPercents[battler])
	s.AILogic.ShouldConsiderExplosion = s.RNG.RandomPercentage(rng.RNGAIConsiderExplosion, expChance)
	s.AILogic.ShouldConsiderFinalGambit = s.RNG.RandomPercentage(rng.RNGAIFinalGambit, s.AICfg.FinalGambitChance)

	if s.Struct.Gimmick.UsableGimmick[battler] == state.GimmickTera && IsAIFlagPresent(s, battler, constants.AIFlagSmartTera) {
		DecideTerastal(eng, battler)
	}

	chosen := c.chooseMoveOrAction(eng, battler)
	if chosen < constants.MaxMonMoves && s.Struct.Gimmick.UsableGimmick[battler] != state.GimmickNone {
		mv := s.BattleMons[battler].Moves[chosen]
		if s.Struct.Gimmick.UsableGimmick[battler] == state.GimmickZMove && !ShouldUseZMove(eng, battler, s.BattlerTarget, mv) {
			SetAIUsingGimmick(s, battler, NoGimmick)
		}
		if s.Struct.Gimmick.UsableGimmick[battler] == state.GimmickTera && s.Snap.GetMoveEffect(mv) == constants.EffectProtect {
			SetAIUsingGimmick(s, battler, NoGimmick)
		}
	}
	return chosen
}

// AITrySwitchOrUseItem resuelve la acción de turno de la IA (Cambio, Objeto o Movimiento) devolviendo un ActionDecision estructurado
// (PBH: AI_TrySwitchOrUseItem en src/battle_ai_main.c:423-471).
func (c *Controller) AITrySwitchOrUseItem(s *state.BattleState, battler constants.BattlerID) state.ActionDecision {
	eng := engine.NewEngine(s)
	if s.BattleTypeFlags&constants.BattleTypeTrainer != 0 {
		if s.AILogic.ShouldSwitch&(1<<uint(battler)) != 0 && IsSwitchinValid(s, battler) {
			SetAIUsingGimmick(s, battler, NoGimmick)
			monIdx := s.Struct.AIMonToSwitchIntoID[battler]
			if monIdx >= constants.PartySize {
				monIdx = s.AILogic.MostSuitableMonID[battler]
			}
			if monIdx >= constants.PartySize {
				party := s.GetBattlerParty(battler)
				_, b1, b2 := GetActiveBattlerIds(s, battler)
				first, last := GetAIPartyIndexes(s, battler)
				for i := last - 1; i >= first; i-- {
					if party != nil && IsValidForBattle(&party[i]) &&
						!IsPartyMonOnFieldOrChosenToSwitch(s, i, b1, b2) && !IsAceMon(s, battler, i) {
						monIdx = uint8(i)
						break
					}
				}
			}
			if monIdx < constants.PartySize {
				s.Struct.AIMonToSwitchIntoID[battler] = monIdx
				s.Struct.MonToSwitchIntoID[battler] = monIdx
				s.AILogic.MonToSwitchInID[battler] = monIdx
				return state.ActionDecision{Ready: true, Action: state.BActionSwitch, Arg: uint16(monIdx)}
			}
		}
		if item, partyIdx, ok := ShouldUseItem(eng, battler); ok {
			SetAIUsingGimmick(s, battler, NoGimmick)
			s.Struct.ChosenItem[battler] = item
			s.Struct.ItemPartyIndex[battler] = partyIdx
			return state.ActionDecision{Ready: true, Action: state.BActionUseItem, Arg: uint16(item)}
		}
	}
	if s.AIBattle.ActionFlee {
		s.AIBattle.ActionFlee = false
		return state.ActionDecision{Ready: true, Action: state.BActionRun}
	}
	if s.AIBattle.ChoiceWatch {
		s.AIBattle.ChoiceWatch = false
		return state.ActionDecision{Ready: true, Action: state.BActionSafariWatchCarefully}
	}
	return state.ActionDecision{Ready: true, Action: state.BActionUseMove, Target: s.GetOppositeBattler(battler)}
}

// --- Selección de movimiento en Singles y Doubles ---

func (c *Controller) chooseMoveOrAction(eng *engine.Engine, battler constants.BattlerID) uint8 {
	if eng.S.IsDoubleBattle() {
		return c.chooseMoveOrActionDoubles(eng, battler)
	}
	return c.chooseMoveOrActionSingles(eng, battler)
}

func (c *Controller) chooseMoveOrActionSingles(eng *engine.Engine, battler constants.BattlerID) uint8 {
	s := eng.S
	opp := s.GetOppositeBattler(battler)
	s.AIThinking.AILogicID = 0
	s.AIThinking.MovesetIndex = 0
	s.AILogic.PartnerMove = constants.MoveNone

	flags := s.AIThinking.AIFlags[battler]
	for flags != 0 {
		if flags&1 != 0 {
			c.doAIProcessing(eng, battler, opp)
		}
		flags >>= 1
		s.AIThinking.AILogicID++
	}
	if IsAIFlagPresent(s, battler, constants.AIFlagCheckViability) {
		aiCompareDamagingMoves(eng, battler, opp)
	}
	for i := 0; i < constants.MaxMonMoves; i++ {
		s.AIBattle.FinalScore[battler][opp][i] = s.AIThinking.Score[i]
	}

	bestScore := s.AIThinking.Score[0]
	var ties [constants.MaxMonMoves]uint8
	ties[0] = 0
	numBest := uint32(1)
	for i := uint8(1); i < constants.MaxMonMoves; i++ {
		if s.BattleMons[battler].Moves[i] == constants.MoveNone {
			continue
		}
		sc := s.AIThinking.Score[i]
		if sc == bestScore {
			ties[numBest] = i
			numBest++
		} else if sc > bestScore {
			bestScore = sc
			ties[0] = i
			numBest = 1
		}
	}
	s.BattlerTarget = opp
	s.AIBattle.ChosenTarget[battler] = opp
	return ties[s.RNG.RandomUniform(rng.RNGAIScoreTieSingles, 0, numBest-1)]
}

func (c *Controller) chooseMoveOrActionDoubles(eng *engine.Engine, battler constants.BattlerID) uint8 {
	s := eng.S
	var bestScoreForTarget [constants.MaxBattlersCount]int32
	var bestMoveForTarget [constants.MaxBattlersCount]uint8
	for b := constants.BattlerID(0); b < constants.MaxBattlersCount; b++ {
		bestScoreForTarget[b] = -1_000_000
		bestMoveForTarget[b] = 0xFF
		if b == battler || uint8(b) >= s.BattlersCount || !s.IsBattlerAlive(b) {
			continue
		}
		BattleAISetupAIData(eng, 0xF, battler)
		s.BattlerTarget = b
		s.AILogic.PartnerMove = GetAllyChosenMove(s, battler)
		s.AIThinking.AILogicID = 0
		s.AIThinking.MovesetIndex = 0

		flags := s.AIThinking.AIFlags[battler]
		for flags != 0 {
			if flags&1 != 0 {
				c.doAIProcessing(eng, battler, b)
			}
			flags >>= 1
			s.AIThinking.AILogicID++
		}
		if IsAIFlagPresent(s, battler, constants.AIFlagCheckViability) {
			aiCompareDamagingMoves(eng, battler, b)
		}
		for i := 0; i < constants.MaxMonMoves; i++ {
			s.AIBattle.FinalScore[battler][b][i] = s.AIThinking.Score[i]
		}

		// Mejor movimiento para este objetivo
		bScore := int32(-1_000_000)
		var mTies [constants.MaxMonMoves]uint8
		mCount := uint32(0)
		for i := uint8(0); i < constants.MaxMonMoves; i++ {
			mv := s.BattleMons[battler].Moves[i]
			if IsMoveUnusable(i, mv, s.AILogic.MoveLimitations[battler]) {
				continue
			}
			if s.AIThinking.Score[i] > bScore {
				bScore = s.AIThinking.Score[i]
				mTies[0] = i
				mCount = 1
			} else if s.AIThinking.Score[i] == bScore {
				mTies[mCount] = i
				mCount++
			}
		}
		if mCount > 0 {
			bestScoreForTarget[b] = bScore
			bestMoveForTarget[b] = mTies[s.RNG.RandomUniform(rng.RNGAIScoreTieDoublesMove, 0, mCount-1)]
		}
	}

	mostPoints := int32(-1_000_000)
	var tTies [constants.MaxBattlersCount]constants.BattlerID
	tCount := uint32(0)
	for b := constants.BattlerID(0); uint8(b) < s.BattlersCount; b++ {
		if bestMoveForTarget[b] == 0xFF {
			continue
		}
		if bestScoreForTarget[b] > mostPoints {
			mostPoints = bestScoreForTarget[b]
			tTies[0] = b
			tCount = 1
		} else if bestScoreForTarget[b] == mostPoints {
			tTies[tCount] = b
			tCount++
		}
	}
	if tCount == 0 {
		return 0
	}
	chosenTarget := tTies[s.RNG.RandomUniform(rng.RNGAIScoreTieDoublesTarget, 0, tCount-1)]
	s.BattlerTarget = chosenTarget
	s.AIBattle.ChosenTarget[battler] = chosenTarget
	return bestMoveForTarget[chosenTarget]
}

// doAIProcessing ejecuta la función de puntuación activa de battleAiFuncTable para cada uno de los 4 movimientos
// (PBH: BattleAI_DoAIProcessing en src/battle_ai_main.c).
func (c *Controller) doAIProcessing(eng *engine.Engine, battlerAtk, battlerDef constants.BattlerID) {
	s := eng.S
	logicID := s.AIThinking.AILogicID
	if !hasBattleAIFunc(logicID) {
		return
	}
	for i := uint8(0); i < constants.MaxMonMoves; i++ {
		s.AIThinking.MovesetIndex = i
		mv := s.BattleMons[battlerAtk].Moves[i]
		s.AIThinking.MoveConsidered = mv
		if IsMoveUnusable(i, mv, s.AILogic.MoveLimitations[battlerAtk]) {
			s.AIThinking.Score[i] = 0
			continue
		}
		s.AIThinking.Score[i] = c.dispatchAIFunc(logicID, eng, battlerAtk, battlerDef, mv, s.AIThinking.Score[i])
	}
}

func hasBattleAIFunc(id uint8) bool {
	switch id {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 23, 25, 30, 60, 61, 62, 63:
		return true
	}
	return false
}

// dispatchAIFunc replica sBattleAiFuncTable[0..63] con las 17 funciones activas de PBH (src/battle_ai_main.c:76-143).
func (c *Controller) dispatchAIFunc(id uint8, eng *engine.Engine, atk, def constants.BattlerID, mv constants.Move, score int32) int32 {
	switch id {
	case 0:
		return aiCheckBadMove(eng, atk, def, mv, score)
	case 1:
		return aiTryToFaint(eng, atk, def, mv, score)
	case 2:
		return aiCheckViability(eng, atk, def, mv, score)
	case 3:
		return aiForceSetupFirstTurn(eng, atk, def, mv, score)
	case 4:
		return aiRisky(eng, atk, def, mv, score)
	case 5:
		return aiTryTo2HKO(eng, atk, def, mv, score)
	case 6:
		return aiPreferBatonPass(eng, atk, def, mv, score)
	case 7:
		return aiDoubleBattle(eng, atk, def, mv, score)
	case 8:
		return aiHPAware(eng, atk, def, mv, score)
	case 9:
		return aiPowerfulStatus(eng, atk, def, mv, score)
	case 23:
		return aiPredictSwitch(eng, atk, def, mv, score)
	case 25:
		return aiCheckPPStall(eng, atk, def, mv, score)
	case 30:
		return aiAttacksPartner(eng, atk, def, mv, score)
	case 60:
		if c.DynamicScoreFunc != nil {
			return c.DynamicScoreFunc(eng, atk, def, mv, score)
		}
		return score
	case 61:
		return aiRoaming(eng, atk, def, mv, score)
	case 62:
		return aiSafari(eng, atk, def, mv, score)
	case 63:
		return aiFirstBattle(eng, atk, def, mv, score)
	default:
		return score
	}
}

// --- Las 17 funciones de puntuación de PBH ---

// 0: AI_CheckBadMove penaliza movimientos inútiles, inmunes, bloqueados o redundantes.
func aiCheckBadMove(eng *engine.Engine, atk, def constants.BattlerID, mv constants.Move, score int32) int32 {
	s := eng.S
	idx := s.AIThinking.MovesetIndex
	eff := s.Snap.GetMoveEffect(mv)

	// Bloqueo por objetivo (habilidad absorbente, Polvo, Campo Psíquico, Dazzling, Bromista vs Siniestro)
	ctx := state.BattleContext{
		AICalc:                    true,
		BattlerAtk:                atk,
		BattlerDef:                def,
		Move:                      mv,
		ChosenMove:                mv,
		MoveType:                  s.Snap.GetMoveType(mv),
		AbilityAtk:                s.AILogic.Abilities[atk],
		AbilityDef:                AIGetMoldBreakerSanitizedAbility(eng, atk, s.AILogic.Abilities[atk], s.AILogic.Abilities[def], s.AILogic.HoldEffects[def], mv),
		HoldEffectAtk:             s.AILogic.HoldEffects[atk],
		HoldEffectDef:             s.AILogic.HoldEffects[def],
		TypeEffectivenessModifier: s.AILogic.Effectiveness[atk][def][idx],
	}
	if !s.IsBattlerAlly(atk, def) && AICanMoveBeBlockedByTarget(eng, &ctx) {
		return score + NoDamageOrFails
	}

	// Daño 0 o inmunidad de tipo en movimiento dañino
	if !eng.IsBattleMoveStatus(mv) {
		if s.AILogic.Effectiveness[atk][def][idx] == 0 || AIGetDamage(s, atk, def, idx, AIAttacking, &s.AILogic) == 0 {
			return score + NoDamageOrFails
		}
		if eff == constants.EffectFirstTurnOnly && s.Struct.BattlerState[atk].IsFirstTurn == 0 {
			return score + NoDamageOrFails
		}
		if eff == constants.EffectDreamEater && s.BattleMons[def].Status1&constants.Status1Sleep == 0 &&
			s.AILogic.Abilities[def] != constants.AbilityComatose {
			return score + NoDamageOrFails
		}
		if IsSelfSacrificeEffect(s, mv) && !ShouldConsiderSelfSacrificeDamageEffect(s, atk, def, mv,
			AIIsFaster(eng, atk, def, mv, GetIncomingMove(eng, atk, def, &s.AILogic), ConsiderPriorityCheck)) {
			return score - 12
		}
		return score
	}

	// Movimientos de estado
	switch eff {
	case constants.EffectNonVolatileStatus:
		if s.BattleMons[def].Status1 != 0 {
			return score + NoDamageOrFails
		}
		nv := s.Snap.GetMoveNonVolatileStatus(mv)
		abDef := ctx.AbilityDef
		switch nv {
		case constants.MoveEffectSleep:
			if !eng.CanBeSlept(atk, def, abDef, state.NotBlockedBySleepClause) {
				return score + NoDamageOrFails
			}
		case constants.MoveEffectPoison, constants.MoveEffectToxic:
			if !eng.CanBePoisoned(atk, def, ctx.AbilityAtk, abDef) {
				return score + NoDamageOrFails
			}
		case constants.MoveEffectBurn:
			if !eng.CanBeBurned(atk, def, abDef) {
				return score + NoDamageOrFails
			}
		case constants.MoveEffectParalysis:
			if !eng.CanBeParalyzed(atk, def, abDef) || s.AILogic.Effectiveness[atk][def][idx] == 0 {
				return score + NoDamageOrFails
			}
		}
	case constants.EffectConfuse:
		if s.BattleMons[def].Volatiles.ConfusionTurns > 0 || !eng.CanBeConfused(def) {
			return score + NoDamageOrFails
		}
	case constants.EffectLeechSeed:
		if s.BattleMons[def].Volatiles.LeechSeed != 0 || eng.HasAnyType(def, false, constants.TypeGrass) {
			return score + NoDamageOrFails
		}
	case constants.EffectReflect:
		if s.SideStatuses[s.GetBattlerSide(atk)]&constants.SideStatusReflect != 0 {
			return score + NoDamageOrFails
		}
	case constants.EffectLightScreen:
		if s.SideStatuses[s.GetBattlerSide(atk)]&constants.SideStatusLightScreen != 0 {
			return score + NoDamageOrFails
		}
	case constants.EffectAuroraVeil:
		if s.SideStatuses[s.GetBattlerSide(atk)]&constants.SideStatusAuroraVeil != 0 ||
			AIGetWeather(s)&constants.BWeatherIcyAny == 0 {
			return score + NoDamageOrFails
		}
	case constants.EffectTailwind:
		if s.SideStatuses[s.GetBattlerSide(atk)]&constants.SideStatusTailwind != 0 {
			return score + NoDamageOrFails
		}
	case constants.EffectStealthRock:
		if isHazardPresentOnSide(s, s.GetBattlerSide(def), constants.HazardsStealthRock) {
			return score + NoDamageOrFails
		}
	case constants.EffectStickyWeb:
		if isHazardPresentOnSide(s, s.GetBattlerSide(def), constants.HazardsStickyWeb) {
			return score + NoDamageOrFails
		}
	case constants.EffectSpikes:
		if s.SideTimers[s.GetBattlerSide(def)].SpikesAmount >= 3 {
			return score + NoDamageOrFails
		}
	case constants.EffectToxicSpikes:
		if s.SideTimers[s.GetBattlerSide(def)].ToxicSpikesAmount >= 2 {
			return score + NoDamageOrFails
		}
	case constants.EffectSubstitute:
		if s.BattleMons[atk].Volatiles.Substitute || s.BattleMons[atk].HP <= s.BattleMons[atk].MaxHP/4 {
			return score + NoDamageOrFails
		}
	case constants.EffectTaunt:
		if s.BattleMons[def].Volatiles.TauntTimer > 0 {
			return score + NoDamageOrFails
		}
	case constants.EffectEncore:
		if s.BattleMons[def].Volatiles.EncoreTimer > 0 || s.LastMoves[def] == constants.MoveNone {
			return score + NoDamageOrFails
		}
	case constants.EffectRestoreHP, constants.EffectSoftboiled, constants.EffectRoost,
		constants.EffectMorningSun, constants.EffectSynthesis, constants.EffectMoonlight, constants.EffectShoreUp:
		if s.IsBattlerAtMaxHP(atk) || s.BattleMons[atk].Volatiles.HealBlock {
			return score + NoDamageOrFails
		}
	case constants.EffectRest:
		if s.IsBattlerAtMaxHP(atk) || !eng.CanBeSlept(atk, atk, s.AILogic.Abilities[atk], state.NotBlockedBySleepClause) {
			return score + NoDamageOrFails
		}
	case constants.EffectWeather:
		if IsWeatherActive(s, constants.BWeatherPrimalAny) != WeatherInactive {
			return score + NoDamageOrFails
		}
		if w := weatherFlagForMove(s, mv); w != 0 && AIGetWeather(s)&w != 0 {
			return score + NoDamageOrFails
		}
	case constants.EffectElectricTerrain:
		if s.FieldStatuses&constants.StatusFieldElectricTerrain != 0 {
			return score + NoDamageOrFails
		}
	case constants.EffectGrassyTerrain:
		if s.FieldStatuses&constants.StatusFieldGrassyTerrain != 0 {
			return score + NoDamageOrFails
		}
	case constants.EffectMistyTerrain:
		if s.FieldStatuses&constants.StatusFieldMistyTerrain != 0 {
			return score + NoDamageOrFails
		}
	case constants.EffectPsychicTerrain:
		if s.FieldStatuses&constants.StatusFieldPsychicTerrain != 0 {
			return score + NoDamageOrFails
		}
	}
	return score
}

// 1: AI_TryToFaint prioriza debilitar al objetivo (FastKill +6, SlowKill +4, LastChance +2).
func aiTryToFaint(eng *engine.Engine, atk, def constants.BattlerID, mv constants.Move, score int32) int32 {
	s := eng.S
	if eng.IsBattleMoveStatus(mv) || IsTargetingPartner(s, atk, def) {
		return score
	}
	idx := s.AIThinking.MovesetIndex
	hits := GetNoOfHitsToKOBattler(eng, atk, def, idx, AIAttacking, ConsiderEndure)
	incoming := GetIncomingMove(eng, atk, def, &s.AILogic)
	aiFaster := AIIsFaster(eng, atk, def, mv, incoming, ConsiderPriorityCheck)

	if hits == 1 {
		if aiFaster {
			score += FastKill
		} else if !CanTargetFaintAI(eng, def, atk) {
			score += SlowKill
		} else {
			score += LastChance
		}
		if IsMoxieTypeAbility(s.AILogic.Abilities[atk]) {
			score += int32(WeakEffect)
		}
		if s.Snap.GetMoveEffect(mv) == constants.EffectFellStinger {
			score += int32(GoodEffect)
		}
	} else if CanTargetFaintAI(eng, def, atk) && !aiFaster &&
		eng.GetBattleMovePriority(atk, s.AILogic.Abilities[atk], mv) > 0 &&
		s.RNG.RandomPercentage(rng.RNGAIPrioritizeLastChance, s.AICfg.PrioritizeLastChanceChance) {
		score += LastChance
	}
	return score
}

// 2: AI_CheckViability puntúa efectos de movimiento, clima, terrenos, pantallas, trampas, curación, estados y setup.
func aiCheckViability(eng *engine.Engine, atk, def constants.BattlerID, mv constants.Move, score int32) int32 {
	s := eng.S
	if IsTargetingPartner(s, atk, def) {
		return score
	}
	eff := s.Snap.GetMoveEffect(mv)

	switch eff {
	case constants.EffectWeather:
		score += CalcWeatherScore(eng, atk, def, mv, &s.AILogic)
	case constants.EffectElectricTerrain:
		if ShouldSetFieldStatus(eng, atk, constants.StatusFieldElectricTerrain) {
			score += int32(GoodEffect)
		}
	case constants.EffectGrassyTerrain:
		if ShouldSetFieldStatus(eng, atk, constants.StatusFieldGrassyTerrain) {
			score += int32(GoodEffect)
		}
	case constants.EffectMistyTerrain:
		if ShouldSetFieldStatus(eng, atk, constants.StatusFieldMistyTerrain) {
			score += int32(GoodEffect)
		}
	case constants.EffectPsychicTerrain:
		if ShouldSetFieldStatus(eng, atk, constants.StatusFieldPsychicTerrain) {
			score += int32(GoodEffect)
		}
	case constants.EffectTrickRoom:
		if s.FieldStatuses&constants.StatusFieldTrickRoom == 0 {
			if ShouldSetFieldStatus(eng, atk, constants.StatusFieldTrickRoom) {
				score += int32(BestEffect)
			} else {
				score += int32(AwfulEffect)
			}
		} else if ShouldClearFieldStatus(eng, atk, constants.StatusFieldTrickRoom) {
			score += int32(GoodEffect)
		} else {
			score += int32(AwfulEffect)
		}
	case constants.EffectGravity:
		if s.FieldStatuses&constants.StatusFieldGravity == 0 && ShouldSetFieldStatus(eng, atk, constants.StatusFieldGravity) {
			score += int32(DecentEffect)
		}
	case constants.EffectReflect, constants.EffectLightScreen, constants.EffectAuroraVeil:
		if ShouldSetScreen(eng, atk, def, eff) {
			score += int32(GoodEffect)
		}
	case constants.EffectTailwind:
		if AIIsSlower(eng, atk, def, constants.MoveNone, constants.MoveNone, DontConsiderPriority) {
			score += int32(GoodEffect)
		}
	case constants.EffectStealthRock, constants.EffectSpikes, constants.EffectToxicSpikes, constants.EffectStickyWeb:
		if CountUsablePartyMons(s, def) > 0 && !CanTargetFaintAI(eng, def, atk) {
			score += int32(GoodEffect)
		}
	case constants.EffectRestoreHP, constants.EffectSoftboiled, constants.EffectRoost,
		constants.EffectMorningSun, constants.EffectSynthesis, constants.EffectMoonlight, constants.EffectShoreUp:
		if ShouldRecover(eng, atk, def, mv, 50) {
			score += int32(BestEffect)
		} else {
			score += int32(AwfulEffect)
		}
	case constants.EffectRest:
		if ShouldRecover(eng, atk, def, mv, 100) {
			score += int32(GoodEffect)
		} else {
			score += int32(AwfulEffect)
		}
	case constants.EffectNonVolatileStatus:
		nv := s.Snap.GetMoveNonVolatileStatus(mv)
		switch nv {
		case constants.MoveEffectSleep:
			score += int32(BestEffect)
		case constants.MoveEffectParalysis:
			if AIIsSlower(eng, atk, def, constants.MoveNone, constants.MoveNone, DontConsiderPriority) {
				score += int32(GoodEffect)
			} else {
				score += int32(DecentEffect)
			}
		case constants.MoveEffectBurn:
			if HasMoveWithCategory(eng, def, constants.DamageCategoryPhysical) {
				score += int32(GoodEffect)
			} else {
				score += int32(WeakEffect)
			}
		case constants.MoveEffectToxic, constants.MoveEffectPoison:
			score += int32(DecentEffect)
		}
	case constants.EffectAttackUp:
		score += int32(IncreaseStatUpScore(eng, atk, def, StatChangeAtk))
	case constants.EffectAttackUp2:
		score += int32(IncreaseStatUpScore(eng, atk, def, StatChangeAtk2))
	case constants.EffectSpecialAttackUp:
		score += int32(IncreaseStatUpScore(eng, atk, def, StatChangeSpAtk))
	case constants.EffectSpecialAttackUp2:
		score += int32(IncreaseStatUpScore(eng, atk, def, StatChangeSpAtk2))
	case constants.EffectSpeedUp:
		score += int32(IncreaseStatUpScore(eng, atk, def, StatChangeSpeed))
	case constants.EffectSpeedUp2:
		score += int32(IncreaseStatUpScore(eng, atk, def, StatChangeSpeed2))
	case constants.EffectDragonDance, constants.EffectCalmMind, constants.EffectBulkUp,
		constants.EffectQuiverDance, constants.EffectShellSmash, constants.EffectCoil,
		constants.EffectShiftGear, constants.EffectVictoryDance:
		if ShouldRaiseAnyStat(eng, atk, def) {
			score += int32(GoodEffect)
		}
	case constants.EffectProtect:
		if s.BattleMons[atk].Volatiles.ConsecutiveMoveUses > 0 {
			score += int32(AwfulEffect)
		} else if s.BattleMons[def].Status1&(constants.Status1Burn|constants.Status1PsnAny) != 0 ||
			s.AILogic.Abilities[atk] == constants.AbilitySpeedBoost ||
			s.AILogic.Abilities[atk] == constants.AbilityMoody ||
			s.Struct.Wish[atk].Counter == 1 {
			score += int32(GoodEffect)
		}
	case constants.EffectSubstitute:
		if !CanTargetFaintAI(eng, def, atk) && s.AILogic.HPPercents[atk] > 50 {
			score += int32(DecentEffect)
		}
	case constants.EffectFirstTurnOnly:
		if s.Struct.BattlerState[atk].IsFirstTurn != 0 {
			score += int32(GoodEffect)
		}
	case constants.EffectHitEscape:
		if CountUsablePartyMons(s, atk) > 0 && CanTargetFaintAI(eng, def, atk) {
			score += int32(DecentEffect)
		}
	case constants.EffectTaunt:
		if HasHealingEffect(s, def) || HasMoveWithCategory(eng, def, constants.DamageCategoryStatus) {
			score += int32(DecentEffect)
		}
	}

	if IsAIFlagPresent(s, atk, constants.AIFlagPreferStatusMoves) && eng.IsBattleMoveStatus(mv) && score >= constants.AIScoreDefault {
		score += int32(DecentEffect)
	}
	return score
}

// 3: AI_ForceSetupFirstTurn bonifica movimientos de setup en el primer turno del Pokémon.
func aiForceSetupFirstTurn(eng *engine.Engine, atk, def constants.BattlerID, mv constants.Move, score int32) int32 {
	if eng.S.Struct.BattlerState[atk].IsFirstTurn != 0 && IsStatRaisingEffect(eng.S.Snap.GetMoveEffect(mv)) &&
		!CanTargetFaintAI(eng, def, atk) {
		score += int32(BestEffect)
	}
	return score
}

// 4: AI_Risky favorece efectos de alto riesgo/recompensa (OHKO, alto crítico, confusión, explosión).
func aiRisky(eng *engine.Engine, atk, def constants.BattlerID, mv constants.Move, score int32) int32 {
	eff := eng.S.Snap.GetMoveEffect(mv)
	if eff == constants.EffectOHKO || eff == constants.EffectBellyDrum || eff == constants.EffectShellSmash ||
		eng.S.Snap.IsExplosionMove(mv) {
		score += StrongRiskyEffect
	} else if eff == constants.EffectConfuse || eng.S.Snap.GetMoveInfo(mv).CriticalHitStage > 0 {
		score += AverageRiskyEffect
	}
	return score
}

// 5: AI_TryTo2HKO bonifica cualquier movimiento que logre 1HKO o 2HKO.
func aiTryTo2HKO(eng *engine.Engine, atk, def constants.BattlerID, mv constants.Move, score int32) int32 {
	if eng.IsBattleMoveStatus(mv) || IsTargetingPartner(eng.S, atk, def) {
		return score
	}
	if GetNoOfHitsToKOBattler(eng, atk, def, eng.S.AIThinking.MovesetIndex, AIAttacking, ConsiderEndure) <= 2 {
		score += int32(DecentEffect)
	}
	return score
}

// 6: AI_PreferBatonPass bonifica setup y Relevo cuando ya hay estadísticas subidas.
func aiPreferBatonPass(eng *engine.Engine, atk, def constants.BattlerID, mv constants.Move, score int32) int32 {
	eff := eng.S.Snap.GetMoveEffect(mv)
	if eff == constants.EffectBatonPass && AnyStatIsRaised(eng.S, atk) && CountUsablePartyMons(eng.S, atk) > 0 {
		score += int32(BestEffect)
	} else if IsStatRaisingEffect(eff) && HasMoveWithEffect(eng.S, atk, constants.EffectBatonPass) {
		score += int32(DecentEffect)
	}
	return score
}

// 7: AI_DoubleBattle coordina sinergias y evita fuego amigo y duplicados con el compañero.
func aiDoubleBattle(eng *engine.Engine, atk, def constants.BattlerID, mv constants.Move, score int32) int32 {
	s := eng.S
	if !s.IsDoubleBattle() {
		return score
	}
	partner := constants.BattlePartner(atk)
	if IsTargetingPartner(s, atk, def) {
		eff := s.Snap.GetMoveEffect(mv)
		if eff == constants.EffectHelpingHand || eff == constants.EffectHealPulse ||
			eff == constants.EffectInstruct || eff == constants.EffectAfterYou ||
			eff == constants.EffectHitEnemyHealAlly {
			return score + int32(GoodEffect)
		}
		if !IsAIFlagPresent(s, atk, constants.AIFlagAttacksPartner) {
			return score + NoDamageOrFails
		}
		return score
	}

	// Evitar fuego amigo en movimientos que golpean al aliado (Earthquake, Surf, Discharge, etc.)
	mt := eng.GetBattlerMoveTargetType(atk, mv)
	if mt == constants.TargetFoesAndAlly && HasPartner(s, atk) {
		dmgPartner := AIGetDamage(s, atk, partner, s.AIThinking.MovesetIndex, AIAttacking, &s.AILogic)
		if dmgPartner > 0 {
			hits := GetNoOfHitsToKO(dmgPartner, int32(s.BattleMons[partner].HP))
			thresh := s.AICfg.FriendlyFireNormalThreshold
			if IsAIFlagPresent(s, atk, constants.AIFlagRisky) {
				thresh = s.AICfg.FriendlyFireRiskyThreshold
			} else if IsAIFlagPresent(s, atk, constants.AIFlagConservative) {
				thresh = s.AICfg.FriendlyFireConservativeThreshold
			}
			if int(hits) <= thresh {
				score -= 8
			}
		}
	}

	// Evitar duplicar estado de campo/clima/pantalla ya elegido por el compañero
	pMove := s.AILogic.PartnerMove
	if pMove != constants.MoveNone && s.Snap.GetMoveEffect(pMove) == s.Snap.GetMoveEffect(mv) && eng.IsBattleMoveStatus(mv) {
		score += int32(AwfulEffect)
	}
	return score
}

// 8: AI_HPAware ajusta puntuaciones en función de los PS propios y del rival.
func aiHPAware(eng *engine.Engine, atk, def constants.BattlerID, mv constants.Move, score int32) int32 {
	s := eng.S
	hpAI := s.AILogic.HPPercents[atk]
	hpDef := s.AILogic.HPPercents[def]
	eff := s.Snap.GetMoveEffect(mv)

	if hpAI > 70 {
		if IsStatRaisingEffect(eff) || IsHazardMove(s, mv) {
			score += int32(WeakEffect)
		}
	} else if hpAI < 30 {
		if IsStatRaisingEffect(eff) {
			score += int32(AwfulEffect)
		}
		if eff == constants.EffectRestoreHP || eff == constants.EffectSoftboiled || eff == constants.EffectRoost || eff == constants.EffectRest {
			score += int32(DecentEffect)
		}
	}
	if hpDef < 30 && eng.IsBattleMoveStatus(mv) && !IsHazardMove(s, mv) {
		score += int32(BadEffect)
	}
	return score
}

// 9: AI_PowerfulStatus da prioridad (+10) a efectos de estado/campo determinantes incluso sobre un KO.
func aiPowerfulStatus(eng *engine.Engine, atk, def constants.BattlerID, mv constants.Move, score int32) int32 {
	if score < constants.AIScoreDefault {
		return score
	}
	eff := eng.S.Snap.GetMoveEffect(mv)
	switch eff {
	case constants.EffectTrickRoom, constants.EffectTailwind, constants.EffectWeather,
		constants.EffectElectricTerrain, constants.EffectGrassyTerrain, constants.EffectMistyTerrain, constants.EffectPsychicTerrain,
		constants.EffectStealthRock, constants.EffectSpikes, constants.EffectToxicSpikes, constants.EffectStickyWeb,
		constants.EffectReflect, constants.EffectLightScreen, constants.EffectAuroraVeil:
		score += PowerfulStatusMove
	case constants.EffectNonVolatileStatus:
		if eng.S.Snap.GetMoveNonVolatileStatus(mv) == constants.MoveEffectSleep {
			score += PowerfulStatusMove
		}
	}
	return score
}

// 23: AI_PredictSwitch bonifica Persecución, trampas, setup y pivote si predice que el rival cambiará.
func aiPredictSwitch(eng *engine.Engine, atk, def constants.BattlerID, mv constants.Move, score int32) int32 {
	if !IsBattlerPredictedToSwitch(eng.S, def) {
		return score
	}
	eff := eng.S.Snap.GetMoveEffect(mv)
	switch {
	case eff == constants.EffectPursuit:
		score += int32(BestEffect)
	case IsHazardMove(eng.S, mv), IsStatRaisingEffect(eff), IsSwitchOutEffect(eff):
		score += int32(GoodEffect)
	case eff == constants.EffectProtect:
		score += int32(AwfulEffect)
	}
	return score
}

// 25: AI_CheckPpStall penaliza movimientos contra los que el jugador ha estado rotando inmunidades (PBH: PpStallReduction).
func aiCheckPPStall(eng *engine.Engine, atk, def constants.BattlerID, mv constants.Move, score int32) int32 {
	s := eng.S
	if mv == constants.MoveNone || s.PlayerParty == nil {
		return score
	}
	var totalStall uint32
	backup := s.BattleMons[0]
	ctx := state.BattleContext{
		AICalc:     true,
		BattlerAtk: atk,
		AbilityAtk: s.AILogic.Abilities[atk],
		Move:       mv,
		ChosenMove: mv,
		MoveType:   eng.GetBattleMoveType(mv),
	}
	for i := 0; i < constants.PartySize; i++ {
		st := s.AIBattle.PlayerStallMons[i]
		if st == 0 || s.PlayerParty[i].HP == 0 {
			continue
		}
		state.PokemonToBattleMon(s.Snap, &s.PlayerParty[i], &s.BattleMons[0])
		ctx.BattlerDef = 0
		ctx.AbilityDef = eng.GetBattlerAbility(0)
		ctx.HoldEffectDef = eng.GetBattlerHoldEffect(0)
		if AICanMoveBeBlockedByTarget(eng, &ctx) || eng.CalcTypeEffectivenessMultiplier(&ctx) == 0 {
			totalStall += uint32(st)
		}
	}
	s.BattleMons[0] = backup

	for i := uint32(0); i < totalStall; i++ {
		if s.RNG.RandomPercentage(rng.RNGAIPPStallDisregardMove, 100-s.AICfg.PPStallDisregardMovePercentage) {
			score -= int32(s.AICfg.PPStallScoreReduction)
			break
		}
	}
	return score
}

// 30: AI_AttacksPartner prioriza atacar al compañero cuando corresponde (enemigos naturales o flag explícito).
func aiAttacksPartner(eng *engine.Engine, atk, def constants.BattlerID, mv constants.Move, score int32) int32 {
	if IsTargetingPartner(eng.S, atk, def) && !eng.IsBattleMoveStatus(mv) {
		if eng.S.AICfg.AIFlagAttacksPartnerFocusesPartner || eng.S.BattleTypeFlags&constants.BattleTypeTrainer == 0 {
			score += int32(BestEffect)
		}
	}
	return score
}

// 61: AI_Roaming hace huir a los Pokémon errantes si no están atrapados.
func aiRoaming(eng *engine.Engine, atk, def constants.BattlerID, _ constants.Move, score int32) int32 {
	if AICanBattlerEscape(eng, atk) {
		eng.S.AIThinking.AIAction |= aiActionFlee
	}
	return score
}

// 62: AI_Safari decide si el Pokémon de Zona Safari observa o huye según su factor de huida.
func aiSafari(eng *engine.Engine, atk, _ constants.BattlerID, _ constants.Move, score int32) int32 {
	s := eng.S
	rate := int(s.Struct.SafariEscapeFactor) * 5
	if rate > 100 {
		rate = 100
	}
	if s.RNG.RandomPercentage(rng.RNGNone, rate) {
		s.AIThinking.AIAction |= aiActionFlee
	} else {
		s.AIThinking.AIAction |= aiActionWatch
	}
	return score
}

// 63: AI_FirstBattle evita debilitar al Pokémon del jugador durante el combate tutorial inicial si está bajo de PS.
func aiFirstBattle(eng *engine.Engine, atk, def constants.BattlerID, mv constants.Move, score int32) int32 {
	if eng.S.AILogic.HPPercents[def] <= 20 && !eng.IsBattleMoveStatus(mv) {
		score += NoDamageOrFails
	}
	return score
}

// aiCompareDamagingMoves otorga +1 (BestDamageMove) al mejor movimiento dañino por golpes a KO, daño y precisión
// (PBH: AI_CompareDamagingMoves en src/battle_ai_main.c).
func aiCompareDamagingMoves(eng *engine.Engine, atk, def constants.BattlerID) {
	s := eng.S
	bestIdx := -1
	bestHits := UnknownNoOfHits
	var bestDmg uint32
	var bestAcc uint8

	for i := uint8(0); i < constants.MaxMonMoves; i++ {
		mv := s.BattleMons[atk].Moves[i]
		if IsMoveUnusable(i, mv, s.AILogic.MoveLimitations[atk]) || eng.IsBattleMoveStatus(mv) {
			continue
		}
		if s.AIThinking.Score[i] < constants.AIScoreDefault {
			continue
		}
		dmg := AIGetDamage(s, atk, def, i, AIAttacking, &s.AILogic)
		if dmg == 0 {
			continue
		}
		hits := GetNoOfHitsToKOBattler(eng, atk, def, i, AIAttacking, ConsiderEndure)
		acc := s.AILogic.MoveAccuracy[atk][def][i]
		preferHighest := IsAIFlagPresent(s, atk, constants.AIFlagPreferHighestDamageMove)

		better := false
		switch {
		case bestIdx < 0:
			better = true
		case preferHighest:
			better = dmg > bestDmg
		case hits < bestHits:
			better = true
		case hits == bestHits && acc > bestAcc:
			better = true
		case hits == bestHits && acc == bestAcc && dmg > bestDmg:
			better = true
		}
		if better {
			bestIdx = int(i)
			bestHits = hits
			bestDmg = dmg
			bestAcc = acc
		}
	}
	if bestIdx >= 0 {
		s.AIThinking.Score[bestIdx] += BestDamageMove
	}
}

func isHazardPresentOnSide(s *state.BattleState, side constants.BattleSide, hazard constants.Hazards) bool {
	for i := uint8(0); i < s.Struct.NumHazards[side]; i++ {
		if s.Struct.HazardsQueue[side][i] == hazard {
			return true
		}
	}
	return false
}

func weatherFlagForMove(s *state.BattleState, mv constants.Move) constants.BattleWeatherFlag {
	switch constants.BattleWeather(s.Snap.GetMoveInfo(mv).Argument.WeatherType) {
	case constants.BattleWeatherRain:
		return constants.BWeatherRain
	case constants.BattleWeatherSun:
		return constants.BWeatherSun
	case constants.BattleWeatherSandstorm:
		return constants.BWeatherSandstorm
	case constants.BattleWeatherHail:
		return constants.BWeatherHail
	case constants.BattleWeatherSnow:
		return constants.BWeatherSnow
	default:
		return 0
	}
}
