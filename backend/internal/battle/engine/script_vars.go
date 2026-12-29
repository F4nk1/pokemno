// PBH Ref: src/battle_script_commands.c (variables simbólicas de scripts y evaluador de comparaciones),
// src/battle_util.c (GetBattlerVolatile, SetMonVolatile)
package engine

import (
	"github.com/F4nk1/pokemno/backend/internal/battle/state"
	"github.com/F4nk1/pokemno/backend/internal/constants"
)

// compareScriptValues evalúa las 6 operaciones CMP_* sobre enteros sin signo de 32 bits.
func compareScriptValues(cmp constants.CompareOp, lhs, rhs uint32) bool {
	switch cmp {
	case constants.CmpEqual:
		return lhs == rhs
	case constants.CmpNotEqual:
		return lhs != rhs
	case constants.CmpGreaterThan:
		return lhs > rhs
	case constants.CmpLessThan:
		return lhs < rhs
	case constants.CmpCommonBits:
		return (lhs & rhs) != 0
	case constants.CmpNoCommonBits:
		return (lhs & rhs) == 0
	default:
		return false
	}
}

// evalScriptConfigCond evalúa dinámicamente en runtime las 7 directivas .if de data/battle_scripts_1.s
// contra BattleState.BattleCfg (sin fijar una única generación en tiempo de compilación).
func (e *Engine) evalScriptConfigCond(cond state.ScriptConfigCond) bool {
	cfg := &e.S.BattleCfg
	switch cond {
	case state.CfgCondDreamEaterSubLtGen5:
		return cfg.DreamEaterSubstitute < constants.Gen5
	case state.CfgCondStockpileDefsLtGen4:
		return cfg.StockpileRaisesDefs < constants.Gen4
	case state.CfgCondDarkVoidFailGeGen7:
		return cfg.DarkVoidFail >= constants.Gen7
	case state.CfgCondChargeSpDefGeGen5:
		return cfg.ChargeSpDefRaise >= constants.Gen5
	case state.CfgCondSkillSwapGeGen4:
		return cfg.SkillSwap >= constants.Gen4
	case state.CfgCondWhiteoutMoneyGeGen4:
		return cfg.WhiteoutMoney >= constants.Gen4
	case state.CfgCondAskMoveConfirmation:
		return true // PBH default P_ASK_MOVE_CONFIRMATION == TRUE
	default:
		return false
	}
}

// --- Acceso simbólico sin punteros crudos a variables de BattleState ---

func (e *Engine) readScriptVarByte(v state.ScriptVarID) uint8 {
	s := e.S
	switch v {
	case state.VarNone, state.VarNoop, state.VarZero:
		return 0
	case state.VarBattleComm0:
		return s.BattleCommunication[0]
	case state.VarBattleComm1:
		return s.BattleCommunication[1]
	case state.VarBattleComm2:
		return s.BattleCommunication[2]
	case state.VarBattleComm3:
		return s.BattleCommunication[3]
	case state.VarBattleComm4:
		return s.BattleCommunication[4]
	case state.VarMultistringChooser:
		return s.BattleCommunication[constants.MultistringChooser]
	case state.VarMissType:
		return s.BattleCommunication[constants.MissType]
	case state.VarMsgDisplay:
		return s.BattleCommunication[constants.MsgDisplay]
	case state.VarBattleOutcome:
		return uint8(s.BattleOutcome)
	case state.VarBattleTypeFlags:
		return uint8(s.BattleTypeFlags)
	case state.VarBattleWeather:
		return uint8(s.BattleWeather)
	case state.VarBattlerAbility:
		return uint8(s.BattlerAbility)
	case state.VarBattlerAttacker:
		return uint8(s.BattlerAttacker)
	case state.VarBattlerFainted:
		return uint8(s.BattlerFainted)
	case state.VarBattlerTarget:
		return uint8(s.BattlerTarget)
	case state.VarBattlersCount:
		return s.BattlersCount
	case state.VarBattlersBySpeed:
		return uint8(s.BattlersBySpeed[0])
	case state.VarChosenMove:
		return uint8(s.ChosenMove)
	case state.VarCurrentMove:
		return uint8(s.CurrentMove)
	case state.VarEffectBattler:
		return uint8(s.EffectBattler)
	case state.VarFieldStatuses:
		return uint8(s.FieldStatuses)
	case state.VarHitMarker:
		return uint8(s.HitMarker)
	case state.VarLastUsedAbility:
		return uint8(s.LastUsedAbility)
	case state.VarNumSafariBalls:
		return 0
	case state.VarBattleTextBuff1:
		return uint8(s.TextBuffs[0].IntValue)
	case state.VarTrainerBattleParamOpponentA:
		return uint8(s.Trainer.OpponentA)
	case state.VarSAbilityOverwrite:
		return uint8(s.Scripting.AbilityOverwrite)
	case state.VarSAbilityOverwriteHi:
		return uint8(s.Scripting.AbilityOverwrite >> 8)
	case state.VarSBattler:
		return uint8(s.Scripting.Battler)
	case state.VarSBattleStyle:
		return s.Scripting.BattleStyle
	case state.VarSBerryOverride:
		if s.Scripting.OverrideBerryReqs {
			return 1
		}
		return 0
	case state.VarSBAnimArg1:
		return s.Scripting.AnimArg1
	case state.VarSBAnimArg2:
		return s.Scripting.AnimArg2
	case state.VarSBAnimTargetsHit:
		return s.Scripting.AnimTargetsHit
	case state.VarSBAnimTurn:
		return s.Scripting.AnimTurn
	case state.VarSExpCatch:
		if s.Scripting.ExpOnCatch {
			return 1
		}
		return 0
	case state.VarSFixedAbilityPopup:
		if s.Scripting.FixedPopup {
			return 1
		}
		return 0
	case state.VarSGiveExpState:
		return s.Scripting.GetExpState
	case state.VarSIllusionNickHack:
		if s.Scripting.IllusionNickHack {
			return 1
		}
		return 0
	case state.VarSLearnMoveState:
		return s.Scripting.LearnMoveState
	case state.VarSLvlBoxState:
		return s.Scripting.DrawLvlUpBoxState
	case state.VarSMonCaught:
		if s.Scripting.MonCaught {
			return 1
		}
		return 0
	case state.VarSMoveEffect:
		return uint8(s.Scripting.MoveEffect)
	case state.VarSMoveEffectHi:
		return 0
	case state.VarSMoveEndState:
		return s.Scripting.MoveEndState
	case state.VarSMultihitString:
		return s.Scripting.MultihitCount
	case state.VarSSavedBattler:
		return uint8(s.Scripting.SavedBattler)
	case state.VarSSavedStatChanger:
		return s.Scripting.SavedStatChanger
	case state.VarSShiftSwitched:
		if s.Scripting.ShiftSwitched {
			return 1
		}
		return 0
	case state.VarSStatChanger:
		return s.Scripting.StatChanger
	case state.VarSStatAnimPlayed:
		if s.Scripting.StatAnimPlayed {
			return 1
		}
		return 0
	case state.VarSStickyWebStatDrop:
		if s.Scripting.StickyWebStatDrop {
			return 1
		}
		return 0
	case state.VarSSwitchCase:
		return s.Scripting.SwitchCase
	default:
		return 0
	}
}

func (e *Engine) writeScriptVarByte(v state.ScriptVarID, val uint8) {
	s := e.S
	switch v {
	case state.VarNone, state.VarNoop, state.VarZero:
		return
	case state.VarBattleComm0:
		s.BattleCommunication[0] = val
	case state.VarBattleComm1:
		s.BattleCommunication[1] = val
	case state.VarBattleComm2:
		s.BattleCommunication[2] = val
	case state.VarBattleComm3:
		s.BattleCommunication[3] = val
	case state.VarBattleComm4:
		s.BattleCommunication[4] = val
	case state.VarMultistringChooser:
		s.BattleCommunication[constants.MultistringChooser] = val
	case state.VarMissType:
		s.BattleCommunication[constants.MissType] = val
	case state.VarMsgDisplay:
		s.BattleCommunication[constants.MsgDisplay] = val
	case state.VarBattleOutcome:
		s.BattleOutcome = constants.BattleOutcome(val)
	case state.VarBattleTypeFlags:
		s.BattleTypeFlags = (s.BattleTypeFlags &^ 0xFF) | constants.BattleType(val)
	case state.VarBattleWeather:
		s.BattleWeather = (s.BattleWeather &^ 0xFF) | constants.BattleWeatherFlag(val)
	case state.VarBattlerAbility:
		s.BattlerAbility = constants.BattlerID(val)
	case state.VarBattlerAttacker:
		s.BattlerAttacker = constants.BattlerID(val)
	case state.VarBattlerFainted:
		s.BattlerFainted = constants.BattlerID(val)
	case state.VarBattlerTarget:
		s.BattlerTarget = constants.BattlerID(val)
	case state.VarBattlersCount:
		s.BattlersCount = val
	case state.VarBattlersBySpeed:
		s.BattlersBySpeed[0] = constants.BattlerID(val)
	case state.VarChosenMove:
		s.ChosenMove = (s.ChosenMove &^ 0xFF) | constants.Move(val)
	case state.VarCurrentMove:
		s.CurrentMove = (s.CurrentMove &^ 0xFF) | constants.Move(val)
	case state.VarEffectBattler:
		s.EffectBattler = constants.BattlerID(val)
	case state.VarFieldStatuses:
		s.FieldStatuses = (s.FieldStatuses &^ 0xFF) | constants.FieldStatus(val)
	case state.VarHitMarker:
		s.HitMarker = (s.HitMarker &^ 0xFF) | constants.HitMarker(val)
	case state.VarLastUsedAbility:
		s.LastUsedAbility = (s.LastUsedAbility &^ 0xFF) | constants.Ability(val)
	case state.VarBattleTextBuff1:
		s.TextBuffs[0].IntValue = int32(val)
	case state.VarSAbilityOverwrite:
		s.Scripting.AbilityOverwrite = (s.Scripting.AbilityOverwrite & 0xFF00) | constants.Ability(val)
	case state.VarSAbilityOverwriteHi:
		s.Scripting.AbilityOverwrite = (s.Scripting.AbilityOverwrite & 0x00FF) | (constants.Ability(val) << 8)
	case state.VarSBattler:
		s.Scripting.Battler = constants.BattlerID(val)
	case state.VarSBattleStyle:
		s.Scripting.BattleStyle = val
	case state.VarSBerryOverride:
		s.Scripting.OverrideBerryReqs = val != 0
	case state.VarSBAnimArg1:
		s.Scripting.AnimArg1 = val
	case state.VarSBAnimArg2:
		s.Scripting.AnimArg2 = val
	case state.VarSBAnimTargetsHit:
		s.Scripting.AnimTargetsHit = val
	case state.VarSBAnimTurn:
		s.Scripting.AnimTurn = val
	case state.VarSExpCatch:
		s.Scripting.ExpOnCatch = val != 0
	case state.VarSFixedAbilityPopup:
		s.Scripting.FixedPopup = val != 0
	case state.VarSGiveExpState:
		s.Scripting.GetExpState = val
	case state.VarSIllusionNickHack:
		s.Scripting.IllusionNickHack = val != 0
	case state.VarSLearnMoveState:
		s.Scripting.LearnMoveState = val
	case state.VarSLvlBoxState:
		s.Scripting.DrawLvlUpBoxState = val
	case state.VarSMonCaught:
		s.Scripting.MonCaught = val != 0
	case state.VarSMoveEffect:
		s.Scripting.MoveEffect = constants.MoveEffect(val)
	case state.VarSMoveEffectHi:
		// MoveEffect cabe en uint8; byte alto es 0 en Go.
	case state.VarSMoveEndState:
		s.Scripting.MoveEndState = val
	case state.VarSMultihitString:
		s.Scripting.MultihitCount = val
	case state.VarSSavedBattler:
		s.Scripting.SavedBattler = constants.BattlerID(val)
	case state.VarSSavedStatChanger:
		s.Scripting.SavedStatChanger = val
	case state.VarSShiftSwitched:
		s.Scripting.ShiftSwitched = val != 0
	case state.VarSStatChanger:
		s.Scripting.StatChanger = val
	case state.VarSStatAnimPlayed:
		s.Scripting.StatAnimPlayed = val != 0
	case state.VarSStickyWebStatDrop:
		s.Scripting.StickyWebStatDrop = val != 0
	case state.VarSSwitchCase:
		s.Scripting.SwitchCase = val
	}
}

func (e *Engine) readScriptVarHalfword(v state.ScriptVarID) uint16 {
	s := e.S
	switch v {
	case state.VarBattleWeather:
		return uint16(s.BattleWeather)
	case state.VarChosenMove:
		return uint16(s.ChosenMove)
	case state.VarCurrentMove:
		return uint16(s.CurrentMove)
	case state.VarLastUsedAbility:
		return uint16(s.LastUsedAbility)
	case state.VarSAbilityOverwrite:
		return uint16(s.Scripting.AbilityOverwrite)
	case state.VarSMoveEffect:
		return uint16(s.Scripting.MoveEffect)
	case state.VarTrainerBattleParamOpponentA:
		return uint16(s.Trainer.OpponentA)
	case state.VarSBAnimArg1:
		return uint16(s.Scripting.AnimArg1) | (uint16(s.Scripting.AnimArg2) << 8)
	case state.VarBattleTypeFlags:
		return uint16(s.BattleTypeFlags)
	case state.VarFieldStatuses:
		return uint16(s.FieldStatuses)
	case state.VarHitMarker:
		return uint16(s.HitMarker)
	default:
		return uint16(e.readScriptVarByte(v))
	}
}

func (e *Engine) writeScriptVarHalfword(v state.ScriptVarID, val uint16) {
	s := e.S
	switch v {
	case state.VarBattleWeather:
		s.BattleWeather = constants.BattleWeatherFlag(val)
	case state.VarChosenMove:
		s.ChosenMove = constants.Move(val)
	case state.VarCurrentMove:
		s.CurrentMove = constants.Move(val)
	case state.VarLastUsedAbility:
		s.LastUsedAbility = constants.Ability(val)
	case state.VarSAbilityOverwrite:
		s.Scripting.AbilityOverwrite = constants.Ability(val)
	case state.VarSMoveEffect:
		s.Scripting.MoveEffect = constants.MoveEffect(val)
	case state.VarTrainerBattleParamOpponentA:
		s.Trainer.OpponentA = constants.TrainerID(val)
	case state.VarSBAnimArg1:
		s.Scripting.AnimArg1 = uint8(val)
		s.Scripting.AnimArg2 = uint8(val >> 8)
	case state.VarBattleTypeFlags:
		s.BattleTypeFlags = (s.BattleTypeFlags &^ 0xFFFF) | constants.BattleType(val)
	case state.VarFieldStatuses:
		s.FieldStatuses = (s.FieldStatuses &^ 0xFFFF) | constants.FieldStatus(val)
	case state.VarHitMarker:
		s.HitMarker = (s.HitMarker &^ 0xFFFF) | constants.HitMarker(val)
	default:
		e.writeScriptVarByte(v, uint8(val))
	}
}

func (e *Engine) readScriptVarWord(v state.ScriptVarID) uint32 {
	s := e.S
	switch v {
	case state.VarBattleTypeFlags:
		return uint32(s.BattleTypeFlags)
	case state.VarFieldStatuses:
		return uint32(s.FieldStatuses)
	case state.VarHitMarker:
		return uint32(s.HitMarker)
	case state.VarBattleWeather:
		return uint32(s.BattleWeather)
	default:
		return uint32(e.readScriptVarHalfword(v))
	}
}

func (e *Engine) writeScriptVarWord(v state.ScriptVarID, val uint32) {
	s := e.S
	switch v {
	case state.VarBattleTypeFlags:
		s.BattleTypeFlags = constants.BattleType(val)
	case state.VarFieldStatuses:
		s.FieldStatuses = constants.FieldStatus(val)
	case state.VarHitMarker:
		s.HitMarker = constants.HitMarker(val)
	case state.VarBattleWeather:
		s.BattleWeather = constants.BattleWeatherFlag(val)
	default:
		e.writeScriptVarHalfword(v, uint16(val))
	}
}

// readScriptVarIndexedByte lee el byte en posición idx desde una variable tipo arreglo (p. ej. gBattlersBySpeed[idx]).
func (e *Engine) readScriptVarIndexedByte(v state.ScriptVarID, idx uint8) uint8 {
	s := e.S
	switch v {
	case state.VarBattlersBySpeed:
		if int(idx) < len(s.BattlersBySpeed) {
			return uint8(s.BattlersBySpeed[idx])
		}
		return 0
	case state.VarBattleComm0:
		if int(idx) < len(s.BattleCommunication) {
			return s.BattleCommunication[idx]
		}
		return 0
	default:
		return e.readScriptVarByte(v)
	}
}

// --- GetBattlerVolatile / SetMonVolatile (PBH: src/battle_util.c) ---

func boolToU32(b bool) uint32 {
	if b {
		return 1
	}
	return 0
}

// GetBattlerVolatile lee dinámicamente el campo de Volatiles correspondiente a vol (PBH: GetBattlerVolatile).
func (e *Engine) GetBattlerVolatile(battler constants.BattlerID, vol constants.Volatile) uint32 {
	if int(battler) >= len(e.S.BattleMons) {
		return 0
	}
	v := &e.S.BattleMons[battler].Volatiles
	switch vol {
	case constants.VolatileConfusion:
		return uint32(v.ConfusionTurns)
	case constants.VolatileFlinched:
		return boolToU32(v.Flinched)
	case constants.VolatileUproar:
		return uint32(v.UproarTurns)
	case constants.VolatileTorment:
		return boolToU32(v.Torment)
	case constants.VolatileBide:
		return uint32(v.BideTurns)
	case constants.VolatileRampageTurns:
		return uint32(v.RampageTurns)
	case constants.VolatileMultipleTurns:
		return boolToU32(v.MultipleTurns)
	case constants.VolatileWrapped:
		return boolToU32(v.Wrapped)
	case constants.VolatileWrappedBy:
		return uint32(v.WrappedBy)
	case constants.VolatileWrappedMove:
		return uint32(v.WrappedMove)
	case constants.VolatilePowder:
		return boolToU32(v.Powder)
	case constants.VolatileInfatuation:
		return uint32(v.Infatuation)
	case constants.VolatileDefenseCurl:
		return boolToU32(v.DefenseCurl)
	case constants.VolatileTransformed:
		return boolToU32(v.Transformed)
	case constants.VolatileRage:
		return boolToU32(v.Rage)
	case constants.VolatileSubstitute:
		return boolToU32(v.Substitute)
	case constants.VolatileDestinyBond:
		return uint32(v.DestinyBond)
	case constants.VolatileEscapePrevention:
		return boolToU32(v.EscapePrevention)
	case constants.VolatileNightmare:
		return boolToU32(v.Nightmare)
	case constants.VolatileCursed:
		return boolToU32(v.Cursed)
	case constants.VolatileForesight:
		return boolToU32(v.Foresight)
	case constants.VolatileDragonCheer:
		return boolToU32(v.DragonCheer)
	case constants.VolatileFocusEnergy:
		return boolToU32(v.FocusEnergy)
	case constants.VolatileBonusCritStages:
		return uint32(v.BonusCritStages)
	case constants.VolatileSemiInvulnerable:
		return uint32(v.SemiInvulnerable)
	case constants.VolatileElectrified:
		return boolToU32(v.Electrified)
	case constants.VolatileMudSport:
		return boolToU32(v.MudSport)
	case constants.VolatileWaterSport:
		return boolToU32(v.WaterSport)
	case constants.VolatileInfiniteConfusion:
		return boolToU32(v.InfiniteConfusion)
	case constants.VolatileSaltCure:
		return boolToU32(v.SaltCure)
	case constants.VolatileSyrupBomb:
		return boolToU32(v.SyrupBomb)
	case constants.VolatileStickySyrupedBy:
		return uint32(v.StickySyrupedBy)
	case constants.VolatileGlaiveRush:
		return boolToU32(v.GlaiveRush)
	case constants.VolatileLeechSeed:
		return uint32(v.LeechSeed)
	case constants.VolatileLockOn:
		return uint32(v.LockOn)
	case constants.VolatilePerishSong:
		return boolToU32(v.PerishSong)
	case constants.VolatileMinimize:
		return boolToU32(v.Minimize)
	case constants.VolatileChargeTimer:
		return uint32(v.ChargeTimer)
	case constants.VolatileRoot:
		return boolToU32(v.Root)
	case constants.VolatileYawn:
		return uint32(v.Yawn)
	case constants.VolatileImprison:
		return boolToU32(v.Imprison)
	case constants.VolatileGrudge:
		return boolToU32(v.Grudge)
	case constants.VolatileGastroAcid:
		return boolToU32(v.GastroAcid)
	case constants.VolatileEmbargo:
		return boolToU32(v.Embargo)
	case constants.VolatileSmackDown:
		return boolToU32(v.SmackDown)
	case constants.VolatileTelekinesis:
		return boolToU32(v.Telekinesis)
	case constants.VolatileMiracleEye:
		return boolToU32(v.MiracleEye)
	case constants.VolatileMagnetRise:
		return boolToU32(v.MagnetRise)
	case constants.VolatileHealBlock:
		return boolToU32(v.HealBlock)
	case constants.VolatileAquaRing:
		return boolToU32(v.AquaRing)
	case constants.VolatileLaserFocus:
		return boolToU32(v.LaserFocus)
	case constants.VolatilePowerTrick:
		return boolToU32(v.PowerTrick)
	case constants.VolatileNoRetreat:
		return boolToU32(v.NoRetreat)
	case constants.VolatileVesselOfRuin:
		return boolToU32(v.VesselOfRuin)
	case constants.VolatileSwordOfRuin:
		return boolToU32(v.SwordOfRuin)
	case constants.VolatileTabletsOfRuin:
		return boolToU32(v.TabletsOfRuin)
	case constants.VolatileBeadsOfRuin:
		return boolToU32(v.BeadsOfRuin)
	case constants.VolatileIsTransformedMonShiny:
		return boolToU32(v.IsTransformedMonShiny)
	case constants.VolatileTransformedMonPID:
		return v.TransformedMonPID
	case constants.VolatileTransformedMonSpecies:
		return uint32(v.TransformedMonSpecies)
	case constants.VolatileDisabledMove:
		return uint32(v.DisabledMove)
	case constants.VolatileEncoredMove:
		return uint32(v.EncoredMove)
	case constants.VolatileProtectUses:
		return uint32(v.ConsecutiveMoveUses)
	case constants.VolatileStockpileCounter:
		return uint32(v.StockpileCounter)
	case constants.VolatileStockpileDef:
		return uint32(v.StockpileDef)
	case constants.VolatileStockpileSpDef:
		return uint32(v.StockpileSpDef)
	case constants.VolatileStockpileBeforeDef:
		return uint32(v.StockpileBeforeDef)
	case constants.VolatileStockpileBeforeSpDef:
		return uint32(v.StockpileBeforeSpDef)
	case constants.VolatileSubstituteHP:
		return uint32(v.SubstituteHP)
	case constants.VolatileEncoredMovePos:
		return uint32(v.EncoredMovePos)
	case constants.VolatileDisableTimer:
		return uint32(v.DisableTimer)
	case constants.VolatileEncoreTimer:
		return uint32(v.EncoreTimer)
	case constants.VolatilePerishSongTimer:
		return uint32(v.PerishSongTimer)
	case constants.VolatileRolloutTimer:
		return uint32(v.RolloutTimer)
	case constants.VolatileFuryCutterCounter:
		return uint32(v.FuryCutterCounter)
	case constants.VolatileMetronomeItemCounter:
		return uint32(v.MetronomeItemCounter)
	case constants.VolatileBattlerPreventingEscape:
		return uint32(v.BattlerPreventingEscape)
	case constants.VolatileBattlerWithSureHit:
		return uint32(v.BattlerWithSureHit)
	case constants.VolatileMimickedMoves:
		return uint32(v.MimickedMoves)
	case constants.VolatileRechargeTimer:
		return uint32(v.RechargeTimer)
	case constants.VolatileAutotomizeCount:
		return uint32(v.AutotomizeCount)
	case constants.VolatileSlowStartTimer:
		return uint32(v.SlowStartTimer)
	case constants.VolatileEmbargoTimer:
		return uint32(v.EmbargoTimer)
	case constants.VolatileMagnetRiseTimer:
		return uint32(v.MagnetRiseTimer)
	case constants.VolatileTelekinesisTimer:
		return uint32(v.TelekinesisTimer)
	case constants.VolatileHealBlockTimer:
		return uint32(v.HealBlockTimer)
	case constants.VolatileTauntTimer:
		return uint32(v.TauntTimer)
	case constants.VolatileTormentTimer:
		return uint32(v.TormentTimer)
	case constants.VolatileLaserFocusTimer:
		return uint32(v.LaserFocusTimer)
	case constants.VolatileThroatChopTimer:
		return uint32(v.ThroatChopTimer)
	case constants.VolatileWrapTurns:
		return uint32(v.WrapTurns)
	case constants.VolatileSyrupBombTimer:
		return uint32(v.SyrupBombTimer)
	case constants.VolatileUsedMoves:
		return uint32(v.UsedMoves)
	case constants.VolatileTruantCounter:
		return boolToU32(v.TruantCounter)
	case constants.VolatileTruantSwitchInHack:
		return boolToU32(v.TruantSwitchInHack)
	case constants.VolatileTarShot:
		return boolToU32(v.TarShot)
	case constants.VolatileOctolock:
		return boolToU32(v.Octolock)
	case constants.VolatileCudChew:
		return boolToU32(v.CudChew)
	case constants.VolatileWeatherAbilityDone:
		return boolToU32(v.WeatherAbilityDone)
	case constants.VolatileTerrainAbilityDone:
		return boolToU32(v.TerrainAbilityDone)
	case constants.VolatileSyrupBombIsShiny:
		return boolToU32(v.SyrupBombIsShiny)
	case constants.VolatileUsedProteanLibero:
		return boolToU32(v.UsedProteanLibero)
	case constants.VolatileFlashFireBoosted:
		return boolToU32(v.FlashFireBoosted)
	case constants.VolatileRoostActive:
		return boolToU32(v.RoostActive)
	case constants.VolatileUnburdenActive:
		return boolToU32(v.UnburdenActive)
	case constants.VolatileNeutralizingGas:
		return boolToU32(v.NeutralizingGas)
	case constants.VolatileBoosterEnergyActivated:
		return boolToU32(v.BoosterEnergyActivated)
	case constants.VolatileActivateDancer:
		return boolToU32(v.ActivateDancer)
	case constants.VolatileParadoxBoostedStat:
		return uint32(v.ParadoxBoostedStat)
	case constants.VolatileOctolockedBy:
		return uint32(v.OctolockedBy)
	case constants.VolatileEndured:
		return boolToU32(v.Endured)
	case constants.VolatileTryEjectPack:
		return boolToU32(v.TryEjectPack)
	default:
		return 0
	}
}

// SetMonVolatile escribe dinámicamente el campo de Volatiles correspondiente a vol (PBH: SetMonVolatile).
func (e *Engine) SetMonVolatile(battler constants.BattlerID, vol constants.Volatile, val uint32) {
	if int(battler) >= len(e.S.BattleMons) {
		return
	}
	v := &e.S.BattleMons[battler].Volatiles
	switch vol {
	case constants.VolatileConfusion:
		v.ConfusionTurns = uint8(val)
	case constants.VolatileFlinched:
		v.Flinched = val != 0
	case constants.VolatileUproar:
		v.UproarTurns = uint8(val)
	case constants.VolatileTorment:
		v.Torment = val != 0
	case constants.VolatileBide:
		v.BideTurns = uint8(val)
	case constants.VolatileRampageTurns:
		v.RampageTurns = uint8(val)
	case constants.VolatileMultipleTurns:
		v.MultipleTurns = val != 0
	case constants.VolatileWrapped:
		v.Wrapped = val != 0
	case constants.VolatileWrappedBy:
		v.WrappedBy = constants.BattlerID(val)
	case constants.VolatileWrappedMove:
		v.WrappedMove = constants.Move(val)
	case constants.VolatilePowder:
		v.Powder = val != 0
	case constants.VolatileInfatuation:
		v.Infatuation = constants.BattlerID(val)
	case constants.VolatileDefenseCurl:
		v.DefenseCurl = val != 0
	case constants.VolatileTransformed:
		v.Transformed = val != 0
	case constants.VolatileRage:
		v.Rage = val != 0
	case constants.VolatileSubstitute:
		v.Substitute = val != 0
	case constants.VolatileDestinyBond:
		v.DestinyBond = uint8(val)
	case constants.VolatileEscapePrevention:
		v.EscapePrevention = val != 0
	case constants.VolatileNightmare:
		v.Nightmare = val != 0
	case constants.VolatileCursed:
		v.Cursed = val != 0
	case constants.VolatileForesight:
		v.Foresight = val != 0
	case constants.VolatileDragonCheer:
		v.DragonCheer = val != 0
	case constants.VolatileFocusEnergy:
		v.FocusEnergy = val != 0
	case constants.VolatileBonusCritStages:
		v.BonusCritStages = uint8(val)
	case constants.VolatileSemiInvulnerable:
		v.SemiInvulnerable = constants.SemiInvulnerableState(val)
	case constants.VolatileElectrified:
		v.Electrified = val != 0
	case constants.VolatileMudSport:
		v.MudSport = val != 0
	case constants.VolatileWaterSport:
		v.WaterSport = val != 0
	case constants.VolatileInfiniteConfusion:
		v.InfiniteConfusion = val != 0
	case constants.VolatileSaltCure:
		v.SaltCure = val != 0
	case constants.VolatileSyrupBomb:
		v.SyrupBomb = val != 0
	case constants.VolatileStickySyrupedBy:
		v.StickySyrupedBy = constants.BattlerID(val)
	case constants.VolatileGlaiveRush:
		v.GlaiveRush = val != 0
	case constants.VolatileLeechSeed:
		v.LeechSeed = constants.BattlerID(val)
	case constants.VolatileLockOn:
		v.LockOn = uint8(val)
	case constants.VolatilePerishSong:
		v.PerishSong = val != 0
	case constants.VolatileMinimize:
		v.Minimize = val != 0
	case constants.VolatileChargeTimer:
		v.ChargeTimer = uint8(val)
	case constants.VolatileRoot:
		v.Root = val != 0
	case constants.VolatileYawn:
		v.Yawn = uint8(val)
	case constants.VolatileImprison:
		v.Imprison = val != 0
	case constants.VolatileGrudge:
		v.Grudge = val != 0
	case constants.VolatileGastroAcid:
		v.GastroAcid = val != 0
	case constants.VolatileEmbargo:
		v.Embargo = val != 0
	case constants.VolatileSmackDown:
		v.SmackDown = val != 0
	case constants.VolatileTelekinesis:
		v.Telekinesis = val != 0
	case constants.VolatileMiracleEye:
		v.MiracleEye = val != 0
	case constants.VolatileMagnetRise:
		v.MagnetRise = val != 0
	case constants.VolatileHealBlock:
		v.HealBlock = val != 0
	case constants.VolatileAquaRing:
		v.AquaRing = val != 0
	case constants.VolatileLaserFocus:
		v.LaserFocus = val != 0
	case constants.VolatilePowerTrick:
		v.PowerTrick = val != 0
	case constants.VolatileNoRetreat:
		v.NoRetreat = val != 0
	case constants.VolatileVesselOfRuin:
		v.VesselOfRuin = val != 0
	case constants.VolatileSwordOfRuin:
		v.SwordOfRuin = val != 0
	case constants.VolatileTabletsOfRuin:
		v.TabletsOfRuin = val != 0
	case constants.VolatileBeadsOfRuin:
		v.BeadsOfRuin = val != 0
	case constants.VolatileIsTransformedMonShiny:
		v.IsTransformedMonShiny = val != 0
	case constants.VolatileTransformedMonPID:
		v.TransformedMonPID = val
	case constants.VolatileTransformedMonSpecies:
		v.TransformedMonSpecies = constants.SpeciesID(val)
	case constants.VolatileDisabledMove:
		v.DisabledMove = constants.Move(val)
	case constants.VolatileEncoredMove:
		v.EncoredMove = constants.Move(val)
	case constants.VolatileProtectUses:
		v.ConsecutiveMoveUses = uint8(val)
	case constants.VolatileStockpileCounter:
		v.StockpileCounter = uint8(val)
	case constants.VolatileStockpileDef:
		v.StockpileDef = uint8(val)
	case constants.VolatileStockpileSpDef:
		v.StockpileSpDef = uint8(val)
	case constants.VolatileStockpileBeforeDef:
		v.StockpileBeforeDef = uint8(val)
	case constants.VolatileStockpileBeforeSpDef:
		v.StockpileBeforeSpDef = uint8(val)
	case constants.VolatileSubstituteHP:
		v.SubstituteHP = uint8(val)
	case constants.VolatileEncoredMovePos:
		v.EncoredMovePos = uint8(val)
	case constants.VolatileDisableTimer:
		v.DisableTimer = uint8(val)
	case constants.VolatileEncoreTimer:
		v.EncoreTimer = uint8(val)
	case constants.VolatilePerishSongTimer:
		v.PerishSongTimer = uint8(val)
	case constants.VolatileRolloutTimer:
		v.RolloutTimer = uint8(val)
	case constants.VolatileFuryCutterCounter:
		v.FuryCutterCounter = uint8(val)
	case constants.VolatileMetronomeItemCounter:
		v.MetronomeItemCounter = uint8(val)
	case constants.VolatileBattlerPreventingEscape:
		v.BattlerPreventingEscape = constants.BattlerID(val)
	case constants.VolatileBattlerWithSureHit:
		v.BattlerWithSureHit = constants.BattlerID(val)
	case constants.VolatileMimickedMoves:
		v.MimickedMoves = uint8(val)
	case constants.VolatileRechargeTimer:
		v.RechargeTimer = uint8(val)
	case constants.VolatileAutotomizeCount:
		v.AutotomizeCount = uint8(val)
	case constants.VolatileSlowStartTimer:
		v.SlowStartTimer = uint8(val)
	case constants.VolatileEmbargoTimer:
		v.EmbargoTimer = uint8(val)
	case constants.VolatileMagnetRiseTimer:
		v.MagnetRiseTimer = uint8(val)
	case constants.VolatileTelekinesisTimer:
		v.TelekinesisTimer = uint8(val)
	case constants.VolatileHealBlockTimer:
		v.HealBlockTimer = uint8(val)
	case constants.VolatileTauntTimer:
		v.TauntTimer = uint8(val)
	case constants.VolatileTormentTimer:
		v.TormentTimer = uint8(val)
	case constants.VolatileLaserFocusTimer:
		v.LaserFocusTimer = uint8(val)
	case constants.VolatileThroatChopTimer:
		v.ThroatChopTimer = uint8(val)
	case constants.VolatileWrapTurns:
		v.WrapTurns = uint8(val)
	case constants.VolatileSyrupBombTimer:
		v.SyrupBombTimer = uint8(val)
	case constants.VolatileUsedMoves:
		v.UsedMoves = uint8(val)
	case constants.VolatileTruantCounter:
		v.TruantCounter = val != 0
	case constants.VolatileTruantSwitchInHack:
		v.TruantSwitchInHack = val != 0
	case constants.VolatileTarShot:
		v.TarShot = val != 0
	case constants.VolatileOctolock:
		v.Octolock = val != 0
	case constants.VolatileCudChew:
		v.CudChew = val != 0
	case constants.VolatileWeatherAbilityDone:
		v.WeatherAbilityDone = val != 0
	case constants.VolatileTerrainAbilityDone:
		v.TerrainAbilityDone = val != 0
	case constants.VolatileSyrupBombIsShiny:
		v.SyrupBombIsShiny = val != 0
	case constants.VolatileUsedProteanLibero:
		v.UsedProteanLibero = val != 0
	case constants.VolatileFlashFireBoosted:
		v.FlashFireBoosted = val != 0
	case constants.VolatileRoostActive:
		v.RoostActive = val != 0
	case constants.VolatileUnburdenActive:
		v.UnburdenActive = val != 0
	case constants.VolatileNeutralizingGas:
		v.NeutralizingGas = val != 0
	case constants.VolatileBoosterEnergyActivated:
		v.BoosterEnergyActivated = val != 0
	case constants.VolatileActivateDancer:
		v.ActivateDancer = val != 0
	case constants.VolatileParadoxBoostedStat:
		v.ParadoxBoostedStat = constants.Stat(val)
	case constants.VolatileOctolockedBy:
		v.OctolockedBy = constants.BattlerID(val)
	case constants.VolatileEndured:
		v.Endured = val != 0
	case constants.VolatileTryEjectPack:
		v.TryEjectPack = val != 0
	}
}
