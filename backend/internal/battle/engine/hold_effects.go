// PBH Ref: src/battle_hold_effects.c, include/battle_hold_effects.h, src/data/hold_effects.h
package engine

import (
	"github.com/F4nk1/pokemno/backend/internal/battle/state"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/model"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
)

// PBH Ref: include/battle_anim.h:228-229 (STAT_ANIM_PLUS1 / STAT_ANIM_PLUS2).
const (
	statAnimPlus1 = uint8(constants.MoveEffectAtkPlus1 - 1)
	statAnimPlus2 = uint8(constants.MoveEffectAtkPlus2 - 1)
)

// ActivationTiming identifica la ventana de activación en ItemBattleEffects (PBH: ActivationTiming en include/battle_hold_effects.h).
type ActivationTiming uint8

const (
	TimingOnSwitchIn ActivationTiming = iota
	TimingMirrorHerb
	TimingWhiteHerb
	TimingWhiteHerbEndTurn
	TimingOnStatusChange
	TimingOnHPThreshold
	TimingKeeMarangaBerry
	TimingOnTargetHit
	TimingOnAttackerAfterHit
	TimingLifeOrbShellBell
	TimingLeftovers
	TimingOrbs
	TimingOnEffect
	TimingForceTriggerItem
	TimingOnBerry
	TimingOnFling
	TimingBoosterEnergy
)

// defaultHoldEffectsInfo encapsula la tabla gHoldEffectsInfo de src/data/hold_effects.h
// como respaldo inmutable cuando un CatalogSnapshot no carga hold_effects.json.
func defaultHoldEffectInfo(he constants.HoldEffect) model.HoldEffectInfo {
	switch he {
	case constants.HoldEffectRestoreHP,
		constants.HoldEffectRestorePctHP,
		constants.HoldEffectConfuseSpicy,
		constants.HoldEffectConfuseDry,
		constants.HoldEffectConfuseSweet,
		constants.HoldEffectConfuseBitter,
		constants.HoldEffectConfuseSour,
		constants.HoldEffectAttackUp,
		constants.HoldEffectDefenseUp,
		constants.HoldEffectSpeedUp,
		constants.HoldEffectSpAttackUp,
		constants.HoldEffectSpDefenseUp,
		constants.HoldEffectCriticalUp,
		constants.HoldEffectRandomStatUp,
		constants.HoldEffectEvasionUp,
		constants.HoldEffectMicleBerry:
		return model.HoldEffectInfo{OnSwitchIn: true, OnHPThreshold: true}
	case constants.HoldEffectCurePar,
		constants.HoldEffectCureSlp,
		constants.HoldEffectCurePsn,
		constants.HoldEffectCureBrn,
		constants.HoldEffectCureFrz,
		constants.HoldEffectCureConfusion,
		constants.HoldEffectCureStatus:
		return model.HoldEffectInfo{OnSwitchIn: true, OnStatusChange: true}
	case constants.HoldEffectRestorePP:
		return model.HoldEffectInfo{OnSwitchIn: true, OnAttackerAfterHit: true}
	case constants.HoldEffectWhiteHerb:
		return model.HoldEffectInfo{WhiteHerb: true, WhiteHerbEndTurn: true, OnFling: true}
	case constants.HoldEffectMentalHerb:
		return model.HoldEffectInfo{OnTargetAfterHit: true, OnAttackerAfterHit: true, OnFling: true}
	case constants.HoldEffectFlinch,
		constants.HoldEffectBlunderPolicy,
		constants.HoldEffectThroatSpray:
		return model.HoldEffectInfo{OnAttackerAfterHit: true}
	case constants.HoldEffectDoublePrize,
		constants.HoldEffectBerserkGene:
		return model.HoldEffectInfo{OnSwitchIn: true}
	case constants.HoldEffectLeftovers,
		constants.HoldEffectBlackSludge:
		return model.HoldEffectInfo{Leftovers: true}
	case constants.HoldEffectShellBell,
		constants.HoldEffectLifeOrb:
		return model.HoldEffectInfo{LifeOrbShellBell: true}
	case constants.HoldEffectFlameOrb,
		constants.HoldEffectToxicOrb:
		return model.HoldEffectInfo{Orbs: true}
	case constants.HoldEffectStickyBarb:
		return model.HoldEffectInfo{OnTargetAfterHit: true, Orbs: true}
	case constants.HoldEffectEnigmaBerry,
		constants.HoldEffectJabocaBerry,
		constants.HoldEffectRowapBerry,
		constants.HoldEffectRockyHelmet,
		constants.HoldEffectAbsorbBulb,
		constants.HoldEffectCellBattery,
		constants.HoldEffectLuminousMoss,
		constants.HoldEffectSnowball,
		constants.HoldEffectWeaknessPolicy:
		return model.HoldEffectInfo{OnTargetAfterHit: true}
	case constants.HoldEffectAirBalloon:
		return model.HoldEffectInfo{OnTargetAfterHit: true, OnSwitchIn: true}
	case constants.HoldEffectKeeBerry,
		constants.HoldEffectMarangaBerry:
		return model.HoldEffectInfo{KeeMarangaBerry: true}
	case constants.HoldEffectTerrainSeed,
		constants.HoldEffectRoomService:
		return model.HoldEffectInfo{OnSwitchIn: true, OnEffect: true}
	case constants.HoldEffectMirrorHerb:
		return model.HoldEffectInfo{MirrorHerb: true}
	case constants.HoldEffectBoosterEnergy:
		return model.HoldEffectInfo{OnEffect: true, BoosterEnergy: true}
	default:
		return model.HoldEffectInfo{}
	}
}

func (e *Engine) holdEffectInfo(he constants.HoldEffect) model.HoldEffectInfo {
	if e.S.Snap != nil {
		if info, ok := e.S.Snap.HoldEffects[he]; ok {
			return info
		}
	}
	return defaultHoldEffectInfo(he)
}

// Predicados de ventana de activación (PBH: Is*Activation en src/battle_hold_effects.c:13-37).
func (e *Engine) IsOnSwitchInActivation(he constants.HoldEffect) bool {
	return e.holdEffectInfo(he).OnSwitchIn
}
func (e *Engine) IsMirrorHerbActivation(he constants.HoldEffect) bool {
	return e.holdEffectInfo(he).MirrorHerb
}
func (e *Engine) IsWhiteHerbActivation(he constants.HoldEffect) bool {
	return e.holdEffectInfo(he).WhiteHerb
}
func (e *Engine) IsWhiteHerbEndTurnActivation(he constants.HoldEffect) bool {
	return e.holdEffectInfo(he).WhiteHerbEndTurn
}
func (e *Engine) IsOnStatusChangeActivation(he constants.HoldEffect) bool {
	return e.holdEffectInfo(he).OnStatusChange
}
func (e *Engine) IsOnHpThresholdActivation(he constants.HoldEffect) bool {
	return e.holdEffectInfo(he).OnHPThreshold
}
func (e *Engine) IsKeeMarangaBerryActivation(he constants.HoldEffect) bool {
	return e.holdEffectInfo(he).KeeMarangaBerry
}
func (e *Engine) IsOnTargetHitActivation(he constants.HoldEffect) bool {
	return e.holdEffectInfo(he).OnTargetAfterHit
}
func (e *Engine) IsOnAttackerAfterHitActivation(he constants.HoldEffect) bool {
	return e.holdEffectInfo(he).OnAttackerAfterHit
}
func (e *Engine) IsLifeOrbShellBellActivation(he constants.HoldEffect) bool {
	return e.holdEffectInfo(he).LifeOrbShellBell
}
func (e *Engine) IsLeftoversActivation(he constants.HoldEffect) bool {
	return e.holdEffectInfo(he).Leftovers
}
func (e *Engine) IsOrbsActivation(he constants.HoldEffect) bool {
	return e.holdEffectInfo(he).Orbs
}
func (e *Engine) IsOnEffectActivation(he constants.HoldEffect) bool {
	return e.holdEffectInfo(he).OnEffect
}
func (e *Engine) IsOnBerryActivation(_ constants.HoldEffect) bool {
	return e.getItemPocket(e.S.LastUsedItem) == constants.PocketBerries
}
func (e *Engine) IsOnFlingActivation(he constants.HoldEffect) bool {
	return e.holdEffectInfo(he).OnFling
}
func (e *Engine) IsBoosterEnergyActivation(he constants.HoldEffect) bool {
	return e.holdEffectInfo(he).BoosterEnergy
}
func (e *Engine) IsForceTriggerItemActivation(he constants.HoldEffect) bool {
	info := e.holdEffectInfo(he)
	return info.OnSwitchIn || info.WhiteHerb || info.OnStatusChange || info.OnHPThreshold
}

func (e *Engine) matchesActivationTiming(he constants.HoldEffect, timing ActivationTiming) bool {
	switch timing {
	case TimingOnSwitchIn:
		return e.IsOnSwitchInActivation(he)
	case TimingMirrorHerb:
		return e.IsMirrorHerbActivation(he)
	case TimingWhiteHerb:
		return e.IsWhiteHerbActivation(he)
	case TimingWhiteHerbEndTurn:
		return e.IsWhiteHerbEndTurnActivation(he)
	case TimingOnStatusChange:
		return e.IsOnStatusChangeActivation(he)
	case TimingOnHPThreshold:
		return e.IsOnHpThresholdActivation(he)
	case TimingKeeMarangaBerry:
		return e.IsKeeMarangaBerryActivation(he)
	case TimingOnTargetHit:
		return e.IsOnTargetHitActivation(he)
	case TimingOnAttackerAfterHit:
		return e.IsOnAttackerAfterHitActivation(he)
	case TimingLifeOrbShellBell:
		return e.IsLifeOrbShellBellActivation(he)
	case TimingLeftovers:
		return e.IsLeftoversActivation(he)
	case TimingOrbs:
		return e.IsOrbsActivation(he)
	case TimingOnEffect:
		return e.IsOnEffectActivation(he)
	case TimingForceTriggerItem:
		return e.IsForceTriggerItemActivation(he)
	case TimingOnBerry:
		return e.IsOnBerryActivation(he)
	case TimingOnFling:
		return e.IsOnFlingActivation(he)
	case TimingBoosterEnergy:
		return e.IsBoosterEnergyActivation(he)
	default:
		return false
	}
}

func (e *Engine) getItemHoldEffectParam(item constants.Item) uint8 {
	if e.S.Snap == nil {
		return 0
	}
	return e.S.Snap.Items[item].HoldEffectParam
}

func (e *Engine) isAnyTargetTurnDamaged(battlerAtk constants.BattlerID) bool {
	for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
		if b != battlerAtk && e.S.IsBattlerTurnDamaged(b) {
			return true
		}
	}
	return false
}

func (e *Engine) canBattlerAvoidContactEffects(battlerAtk, battlerDef constants.BattlerID, abilityAtk constants.Ability, holdEffectAtk constants.HoldEffect, move constants.Move) bool {
	return !e.IsMoveMakingContact(battlerAtk, battlerDef, abilityAtk, holdEffectAtk, move)
}

func (e *Engine) tryDoublePrize(battler constants.BattlerID) state.ItemEffect {
	if e.S.IsOnPlayerSide(battler) && !e.S.Struct.MoneyMultiplierItem {
		e.S.Struct.MoneyMultiplier *= 2
		e.S.Struct.MoneyMultiplierItem = true
	}
	return state.ItemNoEffect
}

// TryBoosterEnergy activa Energía Potenciadora para Protosíntesis / Carga Cuark (PBH: TryBoosterEnergy en src/battle_hold_effects.c:52-72).
func (e *Engine) TryBoosterEnergy(battler constants.BattlerID, ability constants.Ability) state.ItemEffect {
	bm := &e.S.BattleMons[battler]
	if bm.Volatiles.BoosterEnergyActivated || bm.Volatiles.Transformed {
		return state.ItemNoEffect
	}
	if (ability == constants.AbilityProtosynthesis && !((e.S.BattleWeather&constants.BWeatherSun != 0) && e.HasWeatherEffect())) ||
		(ability == constants.AbilityQuarkDrive && e.S.FieldStatuses&constants.StatusFieldElectricTerrain == 0) {
		bm.Volatiles.ParadoxBoostedStat = e.GetParadoxHighestStatID(battler)
		e.S.TextBuffs[0] = state.TextBuffValue{Kind: state.TextBuffStat, StatID: uint8(bm.Volatiles.ParadoxBoostedStat)}
		e.S.BattlerAbility = battler
		e.S.Scripting.Battler = battler
		bm.Volatiles.BoosterEnergyActivated = true
		e.S.RecordAbilityBattle(battler, ability)
		e.BattleScriptCall(state.Script_BattleScript_BoosterEnergyRet)
		return state.ItemEffectOther
	}
	return state.ItemNoEffect
}

func (e *Engine) tryRoomService(battler constants.BattlerID) state.ItemEffect {
	if e.S.FieldStatuses&constants.StatusFieldTrickRoom != 0 &&
		e.CompareStat(battler, constants.StatSpeed, constants.MinStatStage, constants.CmpGreaterThan, e.GetBattlerAbility(battler)) {
		e.S.EffectBattler = battler
		e.S.Scripting.Battler = battler
		e.S.Scripting.StatChanger = state.EncodeStatChanger(uint8(constants.StatSpeed), 1, true)
		e.S.Scripting.AnimArg1 = uint8(statAnimPlus1) + uint8(constants.StatSpeed)
		e.S.Scripting.AnimArg2 = 0
		e.S.LastUsedItem = e.S.BattleMons[battler].Item
		e.BattleScriptCall(state.Script_BattleScript_ConsumableStatRaiseRet)
		return state.ItemStatsChange
	}
	return state.ItemNoEffect
}

// TryHandleSeed aplica una Semilla de terreno si coincide con FieldStatuses (PBH: TryHandleSeed en src/battle_hold_effects.c:89-101).
func (e *Engine) TryHandleSeed(battler constants.BattlerID, terrainFlag constants.FieldStatus, statID constants.Stat) state.ItemEffect {
	if e.S.FieldStatuses&terrainFlag != 0 &&
		e.CompareStat(battler, statID, constants.MaxStatStage, constants.CmpLessThan, e.GetBattlerAbility(battler)) {
		e.S.EffectBattler = battler
		e.S.Scripting.Battler = battler
		e.S.Scripting.StatChanger = state.EncodeStatChanger(uint8(statID), 1, false)
		e.S.Scripting.AnimArg1 = uint8(statAnimPlus1) + uint8(statID)
		e.S.Scripting.AnimArg2 = 0
		e.BattleScriptCall(state.Script_BattleScript_ConsumableStatRaiseRet)
		return state.ItemStatsChange
	}
	return state.ItemNoEffect
}

func (e *Engine) tryTerrainSeeds(battler constants.BattlerID, item constants.Item) state.ItemEffect {
	switch constants.HoldEffectTerrainSeedParam(e.getItemHoldEffectParam(item)) {
	case constants.HoldEffectParamElectricTerrain:
		return e.TryHandleSeed(battler, constants.StatusFieldElectricTerrain, constants.StatDef)
	case constants.HoldEffectParamGrassyTerrain:
		return e.TryHandleSeed(battler, constants.StatusFieldGrassyTerrain, constants.StatDef)
	case constants.HoldEffectParamMistyTerrain:
		return e.TryHandleSeed(battler, constants.StatusFieldMistyTerrain, constants.StatSpDef)
	case constants.HoldEffectParamPsychicTerrain:
		return e.TryHandleSeed(battler, constants.StatusFieldPsychicTerrain, constants.StatSpDef)
	default:
		return state.ItemNoEffect
	}
}

func (e *Engine) canBeInfinitelyConfused(battler constants.BattlerID) bool {
	ab := e.GetBattlerAbility(battler)
	if ab == constants.AbilityOwnTempo ||
		e.IsMistyTerrainAffected(battler, ab, e.GetBattlerHoldEffect(battler), e.S.FieldStatuses) ||
		e.S.SideStatuses[e.S.GetBattlerSide(battler)]&constants.SideStatusSafeguard != 0 {
		return false
	}
	return true
}

func (e *Engine) tryBerserkGene(battler constants.BattlerID) state.ItemEffect {
	if e.canBeInfinitelyConfused(battler) {
		e.S.BattleMons[battler].Volatiles.InfiniteConfusion = true
	}
	e.S.Scripting.StatChanger = state.EncodeStatChanger(uint8(constants.StatAtk), 2, false)
	e.S.Scripting.AnimArg1 = uint8(statAnimPlus1) + uint8(constants.StatAtk)
	e.S.Scripting.AnimArg2 = 0
	e.BattleScriptCall(state.Script_BattleScript_BerserkGeneRet)
	return state.ItemStatsChange
}

func (e *Engine) restoreWhiteHerbStats(battler constants.BattlerID, timing ActivationTiming) state.ItemEffect {
	effect := state.ItemNoEffect
	for i := 0; i < int(constants.NumBattleStats); i++ {
		if e.S.BattleMons[battler].StatStages[i] < constants.DefaultStatStage {
			e.S.BattleMons[battler].StatStages[i] = constants.DefaultStatStage
			effect = state.ItemStatsChange
		}
	}
	if effect != state.ItemNoEffect {
		if timing == TimingWhiteHerb || timing == TimingOnFling {
			e.BattleScriptCall(state.Script_BattleScript_WhiteHerbRet)
		} else {
			e.BattleScriptExecute(state.Script_BattleScript_WhiteHerbEnd2)
		}
	}
	return effect
}

func (e *Engine) tryConsumeMirrorHerb(battler constants.BattlerID) state.ItemEffect {
	if e.S.ProtectStructs[battler].EatMirrorHerb {
		e.S.ProtectStructs[battler].EatMirrorHerb = false
		e.S.Scripting.Battler = battler
		e.BattleScriptCall(state.Script_BattleScript_MirrorHerbCopyStatChange)
		return state.ItemStatsChange
	}
	return state.ItemNoEffect
}

func (e *Engine) tryKingsRock(battlerAtk, battlerDef constants.BattlerID, item constants.Item) state.ItemEffect {
	if !e.S.IsBattlerAlive(battlerDef) || !e.S.IsBattlerTurnDamaged(battlerDef) {
		return state.ItemNoEffect
	}
	if e.S.Snap != nil {
		if m, ok := e.S.Snap.Moves[e.S.CurrentMove]; ok {
			if m.IgnoresKingsRock || m.Category == constants.DamageCategoryStatus {
				return state.ItemNoEffect
			}
			for _, ae := range m.AdditionalEffects {
				if ae.MoveEffect == constants.MoveEffectFlinch {
					return state.ItemNoEffect
				}
			}
		}
	}
	ab := e.GetBattlerAbility(battlerAtk)
	chance := int(e.getItemHoldEffectParam(item))
	if chance == 0 {
		chance = 10
	}
	if e.S.BattleCfg.SereneGraceBoost >= constants.Gen5 && ab == constants.AbilitySereneGrace {
		chance *= 2
	}
	if e.S.SideStatuses[e.S.GetBattlerSide(battlerAtk)]&constants.SideStatusRainbow != 0 && e.S.CurrentMove != constants.MoveSecretPower {
		chance *= 2
	}
	if ab != constants.AbilityStench && e.S.RNG.RandomPercentage(rng.RNGHoldEffectFlinch, chance) {
		pc, _ := e.resolveCursorPC()
		e.SetMoveEffect(battlerAtk, battlerDef, constants.MoveEffectFlinch, pc, 0)
		return state.ItemEffectOther
	}
	return state.ItemNoEffect
}

func (e *Engine) tryAirBalloon(battler constants.BattlerID, timing ActivationTiming) state.ItemEffect {
	if timing == TimingOnTargetHit {
		if e.S.IsBattlerTurnDamaged(battler) {
			e.BattleScriptCall(state.Script_BattleScript_AirBalloonMsgPop)
			return state.ItemEffectOther
		}
	} else if e.S.Struct.BattlerState[battler].SwitchIn {
		e.BattleScriptCall(state.Script_BattleScript_AirBalloonMsgInRet)
		e.S.RecordItemEffectBattle(battler, constants.HoldEffectAirBalloon)
		return state.ItemEffectOther
	}
	return state.ItemNoEffect
}

func (e *Engine) tryRockyHelmet(battlerDef, battlerAtk constants.BattlerID, item constants.Item) state.ItemEffect {
	abAtk := e.GetBattlerAbility(battlerAtk)
	if e.S.IsBattlerTurnDamaged(battlerDef) && e.S.IsBattlerAlive(battlerAtk) &&
		!e.canBattlerAvoidContactEffects(battlerAtk, battlerDef, abAtk, e.GetBattlerHoldEffect(battlerAtk), e.S.CurrentMove) &&
		!e.IsAbilityAndRecord(battlerAtk, abAtk, constants.AbilityMagicGuard) {
		e.S.SetPassiveDamageAmount(battlerAtk, int32(e.GetNonDynamaxMaxHP(battlerAtk)/6))
		e.S.TextBuffs[0] = state.TextBuffValue{Kind: state.TextBuffItem, ItemID: item}
		e.BattleScriptCall(state.Script_BattleScript_RockyHelmetActivates)
		return state.ItemHPChange
	}
	return state.ItemNoEffect
}

func (e *Engine) tryWeaknessPolicy(battlerDef constants.BattlerID) state.ItemEffect {
	if e.S.IsBattlerAlive(battlerDef) && e.S.IsBattlerTurnDamaged(battlerDef) &&
		e.S.Struct.MoveResultFlags[battlerDef]&constants.MoveResultSuperEffective != 0 {
		e.BattleScriptCall(state.Script_BattleScript_WeaknessPolicy)
		return state.ItemStatsChange
	}
	return state.ItemNoEffect
}

func (e *Engine) tryTypeAbsorbStatItem(battlerDef constants.BattlerID, reqType constants.Type, stat constants.Stat) state.ItemEffect {
	if e.S.IsBattlerAlive(battlerDef) && e.S.IsBattlerTurnDamaged(battlerDef) &&
		e.GetBattleMoveType(e.S.CurrentMove) == reqType {
		e.S.Scripting.StatChanger = state.EncodeStatChanger(uint8(stat), 1, false)
		e.BattleScriptCall(state.Script_BattleScript_TargetItemStatRaise)
		return state.ItemStatsChange
	}
	return state.ItemNoEffect
}

func (e *Engine) tryJabocaRowapBerry(battlerDef, battlerAtk constants.BattlerID, item constants.Item, physical bool) state.ItemEffect {
	catOK := (physical && e.IsBattleMovePhysical(e.S.CurrentMove)) || (!physical && e.IsBattleMoveSpecial(e.S.CurrentMove))
	if e.S.IsBattlerAlive(battlerAtk) && e.S.IsBattlerTurnDamaged(battlerDef) &&
		!e.DoesSubstituteBlockMove(battlerAtk, battlerDef, e.S.CurrentMove) && catOK &&
		!e.IsAbilityAndRecord(battlerAtk, e.GetBattlerAbility(battlerAtk), constants.AbilityMagicGuard) {
		dmg := int32(e.GetNonDynamaxMaxHP(battlerAtk) / 8)
		if e.GetBattlerAbility(battlerDef) == constants.AbilityRipen {
			dmg *= 2
		}
		e.S.SetPassiveDamageAmount(battlerAtk, dmg)
		e.S.TextBuffs[0] = state.TextBuffValue{Kind: state.TextBuffItem, ItemID: item}
		e.BattleScriptCall(state.Script_BattleScript_JabocaRowapBerryActivates)
		return state.ItemHPChange
	}
	return state.ItemNoEffect
}

func (e *Engine) trySetEnigmaBerry(battlerDef, battlerAtk constants.BattlerID) state.ItemEffect {
	override := e.S.Scripting.OverrideBerryReqs
	if e.S.IsBattlerAlive(battlerDef) && !e.DoesSubstituteBlockMove(battlerAtk, battlerDef, e.S.CurrentMove) &&
		((e.S.IsBattlerTurnDamaged(battlerDef) && e.S.Struct.MoveResultFlags[battlerDef]&constants.MoveResultSuperEffective != 0) || override) &&
		!(override && e.S.BattleMons[battlerDef].HP == e.S.BattleMons[battlerDef].MaxHP) &&
		!(e.S.BattleCfg.HealBlocking >= constants.Gen5 && e.S.BattleMons[battlerDef].Volatiles.HealBlock) {
		heal := int32(e.S.BattleMons[battlerDef].MaxHP) * 25 / 100
		if e.GetBattlerAbility(battlerDef) == constants.AbilityRipen {
			heal *= 2
		}
		e.S.SetHealAmount(battlerDef, heal)
		e.BattleScriptCall(state.Script_BattleScript_ItemHealHP_RemoveItem)
		return state.ItemHPChange
	}
	return state.ItemNoEffect
}

func (e *Engine) tryBlunderPolicy(battlerAtk constants.BattlerID) state.ItemEffect {
	if e.S.Struct.BlunderPolicy && e.S.IsBattlerAlive(battlerAtk) &&
		e.CompareStat(battlerAtk, constants.StatSpeed, constants.MaxStatStage, constants.CmpLessThan, e.GetBattlerAbility(battlerAtk)) {
		e.S.Struct.BlunderPolicy = false
		e.S.Scripting.StatChanger = state.EncodeStatChanger(uint8(constants.StatSpeed), 2, false)
		e.BattleScriptCall(state.Script_BattleScript_AttackerItemStatRaise)
		return state.ItemStatsChange
	}
	return state.ItemNoEffect
}

func (e *Engine) tryMentalHerb(battler constants.BattlerID) state.ItemEffect {
	effect := state.ItemNoEffect
	vol := &e.S.BattleMons[battler].Volatiles
	if vol.Infatuation != 0 {
		vol.Infatuation = 0
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgMentalherbcureInfatuation)
		effect = state.ItemEffectOther
	}
	if e.S.BattleCfg.MentalHerb >= constants.Gen5 {
		if vol.TauntTimer != 0 {
			vol.TauntTimer = 0
			e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgMentalherbcureTaunt)
			e.S.TextBuffs[0] = state.TextBuffValue{Kind: state.TextBuffMove, MoveID: constants.MoveTaunt}
			effect = state.ItemEffectOther
		}
		if vol.EncoreTimer != 0 {
			vol.EncoredMove = constants.MoveNone
			vol.EncoreTimer = 0
			e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgMentalherbcureEncore)
			effect = state.ItemEffectOther
		}
		if vol.Torment {
			vol.Torment = false
			vol.TormentTimer = 0
			e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgMentalherbcureTorment)
			effect = state.ItemEffectOther
		}
		if vol.HealBlock {
			vol.HealBlock = false
			vol.HealBlockTimer = 0
			e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgMentalherbcureHealblock)
			effect = state.ItemEffectOther
		}
		if vol.DisableTimer != 0 {
			vol.DisableTimer = 0
			vol.DisabledMove = constants.MoveNone
			e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgMentalherbcureDisable)
			effect = state.ItemEffectOther
		}
	}
	if effect != state.ItemNoEffect {
		e.BattleScriptCall(state.Script_BattleScript_MentalHerbCureRet)
	}
	return effect
}

func (e *Engine) tryThroatSpray(battlerAtk constants.BattlerID) state.ItemEffect {
	if e.S.Snap.IsSoundMove(e.S.CurrentMove) && e.S.MultiHitCounter == 0 &&
		e.S.IsBattlerAlive(battlerAtk) && e.isAnyTargetTurnDamaged(battlerAtk) &&
		e.CompareStat(battlerAtk, constants.StatSpAtk, constants.MaxStatStage, constants.CmpLessThan, e.GetBattlerAbility(battlerAtk)) &&
		!e.NoAliveMonsForEitherParty() {
		e.S.Scripting.StatChanger = state.EncodeStatChanger(uint8(constants.StatSpAtk), 1, false)
		e.BattleScriptCall(state.Script_BattleScript_AttackerItemStatRaise)
		return state.ItemStatsChange
	}
	return state.ItemNoEffect
}

func (e *Engine) damagedStatBoostBerryEffect(battlerDef, battlerAtk constants.BattlerID, statID constants.Stat, cat constants.DamageCategory) state.ItemEffect {
	ab := e.GetBattlerAbility(battlerDef)
	if !e.S.IsBattlerAlive(battlerDef) || !e.CompareStat(battlerDef, statID, constants.MaxStatStage, constants.CmpLessThan, ab) {
		return state.ItemNoEffect
	}
	if e.S.Scripting.OverrideBerryReqs ||
		(!e.DoesSubstituteBlockMove(battlerAtk, battlerDef, e.S.CurrentMove) &&
			e.GetBattleMoveCategory(e.S.CurrentMove) == cat &&
			e.S.IsBattlerTurnDamaged(battlerDef)) {
		stages := uint8(1)
		if ab == constants.AbilityRipen {
			stages = 2
		}
		e.S.Scripting.StatChanger = state.EncodeStatChanger(uint8(statID), stages, false)
		e.S.Scripting.AnimArg1 = uint8(statAnimPlus1) + uint8(statID)
		e.S.Scripting.AnimArg2 = 0
		e.BattleScriptCall(state.Script_BattleScript_ConsumableStatRaiseRet)
		return state.ItemStatsChange
	}
	return state.ItemNoEffect
}

func (e *Engine) tryShellBell(battlerAtk constants.BattlerID) state.ItemEffect {
	if e.S.Scripting.SavedDmg > 0 && !e.S.Struct.UnableToUseMove &&
		!e.S.IsBattlerAtMaxHP(battlerAtk) && e.S.IsBattlerAlive(battlerAtk) &&
		e.S.Snap.GetMoveEffect(e.S.CurrentMove) != constants.EffectPainSplit &&
		!e.IsFutureSightAttackerInParty(battlerAtk, e.S.BattlerTarget, e.S.CurrentMove) &&
		!(e.S.BattleCfg.HealBlocking >= constants.Gen5 && e.S.BattleMons[battlerAtk].Volatiles.HealBlock) {
		div := int32(e.GetBattlerHoldEffectParam(battlerAtk))
		if div == 0 {
			div = 8
		}
		e.S.SetHealAmount(battlerAtk, e.S.Scripting.SavedDmg/div)
		e.BattleScriptCall(state.Script_BattleScript_ItemHealHP_Ret)
		return state.ItemHPChange
	}
	return state.ItemNoEffect
}

func (e *Engine) tryLifeOrb(battlerAtk constants.BattlerID) state.ItemEffect {
	if e.S.IsBattlerAlive(battlerAtk) && !e.S.Struct.UnableToUseMove &&
		(e.isAnyTargetTurnDamaged(battlerAtk) || e.S.Scripting.SavedDmg > 0) &&
		!e.IsAbilityAndRecord(battlerAtk, e.GetBattlerAbility(battlerAtk), constants.AbilityMagicGuard) &&
		e.S.Snap.GetMoveEffect(e.S.CurrentMove) != constants.EffectPainSplit &&
		!e.IsFutureSightAttackerInParty(battlerAtk, e.S.BattlerTarget, e.S.CurrentMove) {
		e.S.SetPassiveDamageAmount(battlerAtk, int32(e.GetNonDynamaxMaxHP(battlerAtk)/10))
		e.BattleScriptCall(state.Script_BattleScript_ItemHurtRet)
		return state.ItemHPChange
	}
	return state.ItemNoEffect
}

func (e *Engine) tryStickyBarbOnTargetHit(battlerDef, battlerAtk constants.BattlerID, item constants.Item) state.ItemEffect {
	if e.S.IsBattlerTurnDamaged(battlerDef) &&
		!e.canBattlerAvoidContactEffects(battlerAtk, battlerDef, e.GetBattlerAbility(battlerAtk), e.GetBattlerHoldEffect(battlerAtk), e.S.CurrentMove) &&
		!e.DoesSubstituteBlockMove(battlerAtk, battlerDef, e.S.CurrentMove) &&
		e.S.IsBattlerAlive(battlerAtk) &&
		e.CanBattlerGetOrLoseItem(battlerAtk, battlerDef, item) &&
		e.S.BattleMons[battlerAtk].Item == constants.ItemNone {
		e.S.EffectBattler = battlerDef
		e.bestowItem(battlerDef, battlerAtk)
		e.BattleScriptCall(state.Script_BattleScript_StickyBarbTransfer)
		return state.ItemEffectOther
	}
	return state.ItemNoEffect
}

func (e *Engine) tryStickyBarbOnEndTurn(battler constants.BattlerID, item constants.Item) state.ItemEffect {
	if !e.IsAbilityAndRecord(battler, e.GetBattlerAbility(battler), constants.AbilityMagicGuard) {
		e.S.SetPassiveDamageAmount(battler, int32(e.GetNonDynamaxMaxHP(battler)/8))
		e.S.TextBuffs[0] = state.TextBuffValue{Kind: state.TextBuffItem, ItemID: item}
		e.BattleScriptExecute(state.Script_BattleScript_ItemHurtEnd2)
		return state.ItemHPChange
	}
	return state.ItemNoEffect
}

func (e *Engine) tryToxicOrb(battler constants.BattlerID) state.ItemEffect {
	ab := e.GetBattlerAbility(battler)
	if e.CanBePoisoned(battler, battler, ab, ab) {
		e.S.BattleMons[battler].Status1 = constants.Status1ToxicPoison
		e.BattleScriptExecute(state.Script_BattleScript_ToxicOrb)
		return state.ItemStatusChange
	}
	return state.ItemNoEffect
}

func (e *Engine) tryFlameOrb(battler constants.BattlerID) state.ItemEffect {
	ab := e.GetBattlerAbility(battler)
	if e.CanBeBurned(battler, battler, ab) {
		e.S.BattleMons[battler].Status1 = constants.Status1Burn
		e.BattleScriptExecute(state.Script_BattleScript_FlameOrb)
		return state.ItemStatusChange
	}
	return state.ItemNoEffect
}

func (e *Engine) tryLeftovers(battler constants.BattlerID, he constants.HoldEffect) state.ItemEffect {
	if e.S.BattleMons[battler].HP < e.S.BattleMons[battler].MaxHP &&
		!(e.S.BattleCfg.HealBlocking >= constants.Gen5 && e.S.BattleMons[battler].Volatiles.HealBlock) {
		e.S.SetHealAmount(battler, int32(e.GetNonDynamaxMaxHP(battler)/16))
		e.S.RecordItemEffectBattle(battler, he)
		e.BattleScriptExecute(state.Script_BattleScript_ItemHealHP_End2)
		return state.ItemHPChange
	}
	return state.ItemNoEffect
}

func (e *Engine) tryBlackSludgeDamage(battler constants.BattlerID, he constants.HoldEffect) state.ItemEffect {
	if !e.IsAbilityAndRecord(battler, e.GetBattlerAbility(battler), constants.AbilityMagicGuard) {
		e.S.SetPassiveDamageAmount(battler, int32(e.GetNonDynamaxMaxHP(battler)/8))
		e.S.RecordItemEffectBattle(battler, he)
		e.BattleScriptExecute(state.Script_BattleScript_ItemHurtEnd2)
		return state.ItemHPChange
	}
	return state.ItemNoEffect
}

func (e *Engine) tryCureParalysis(battler constants.BattlerID) state.ItemEffect {
	if e.S.BattleMons[battler].Status1&constants.Status1Paralysis != 0 {
		e.S.BattleMons[battler].Status1 &^= constants.Status1Paralysis
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgCuredParalysis)
		e.BattleScriptCall(state.Script_BattleScript_BerryCureStatusRet)
		return state.ItemStatusChange
	}
	return state.ItemNoEffect
}

func (e *Engine) tryCurePoison(battler constants.BattlerID) state.ItemEffect {
	if e.S.BattleMons[battler].Status1&constants.Status1PsnAny != 0 {
		e.S.BattleMons[battler].Status1 &^= constants.Status1PsnAny | constants.Status1ToxicCounter
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgCuredPoison)
		e.BattleScriptCall(state.Script_BattleScript_BerryCureStatusRet)
		return state.ItemStatusChange
	}
	return state.ItemNoEffect
}

func (e *Engine) tryCureBurn(battler constants.BattlerID) state.ItemEffect {
	if e.S.BattleMons[battler].Status1&constants.Status1Burn != 0 {
		e.S.BattleMons[battler].Status1 &^= constants.Status1Burn
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgCuredBurn)
		e.BattleScriptCall(state.Script_BattleScript_BerryCureStatusRet)
		return state.ItemStatusChange
	}
	return state.ItemNoEffect
}

func (e *Engine) tryCureFreezeOrFrostbite(battler constants.BattlerID) state.ItemEffect {
	if e.S.BattleMons[battler].Status1&constants.Status1Freeze != 0 {
		e.S.BattleMons[battler].Status1 &^= constants.Status1Freeze
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgCuredFreeeze)
		e.BattleScriptCall(state.Script_BattleScript_BerryCureStatusRet)
		return state.ItemStatusChange
	}
	if e.S.BattleMons[battler].Status1&constants.Status1Frostbite != 0 {
		e.S.BattleMons[battler].Status1 &^= constants.Status1Frostbite
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgCuredFrostbite)
		e.BattleScriptCall(state.Script_BattleScript_BerryCureStatusRet)
		return state.ItemStatusChange
	}
	return state.ItemNoEffect
}

func (e *Engine) tryCureSleep(battler constants.BattlerID) state.ItemEffect {
	if e.S.BattleMons[battler].Status1&constants.Status1Sleep != 0 {
		e.S.BattleMons[battler].Status1 &^= constants.Status1Sleep
		e.S.BattleMons[battler].Volatiles.Nightmare = false
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgCuredSleep)
		e.tryDeactivateSleepClause(e.S.GetBattlerSide(battler), e.S.BattlerPartyIndexes[battler])
		e.BattleScriptCall(state.Script_BattleScript_BerryCureStatusRet)
		return state.ItemStatusChange
	}
	return state.ItemNoEffect
}

func (e *Engine) tryCureConfusion(battler constants.BattlerID) state.ItemEffect {
	if e.S.BattleMons[battler].Volatiles.ConfusionTurns > 0 {
		e.RemoveConfusionStatus(battler)
		e.BattleScriptCall(state.Script_BattleScript_BerryCureConfusionRet)
		return state.ItemEffectOther
	}
	return state.ItemNoEffect
}

func (e *Engine) tryCureAnyStatus(battler constants.BattlerID) state.ItemEffect {
	bm := &e.S.BattleMons[battler]
	if bm.Status1&constants.Status1Any == 0 && bm.Volatiles.ConfusionTurns == 0 {
		return state.ItemNoEffect
	}
	count := 0
	if bm.Status1&constants.Status1PsnAny != 0 {
		count++
	}
	if bm.Status1&constants.Status1Sleep != 0 {
		bm.Volatiles.Nightmare = false
		e.tryDeactivateSleepClause(e.S.GetBattlerSide(battler), e.S.BattlerPartyIndexes[battler])
		count++
	}
	if bm.Status1&constants.Status1Paralysis != 0 {
		count++
	}
	if bm.Status1&constants.Status1Burn != 0 {
		count++
	}
	if bm.Status1&(constants.Status1Freeze|constants.Status1Frostbite) != 0 {
		count++
	}
	if bm.Volatiles.ConfusionTurns > 0 {
		count++
	}
	if count <= 1 {
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgCuredProblem)
	} else {
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgNormalizedStatus)
	}
	bm.Status1 = 0
	e.RemoveConfusionStatus(battler)
	e.BattleScriptCall(state.Script_BattleScript_BerryCureStatusRet)
	return state.ItemStatusChange
}

func (e *Engine) itemHealHP(battler constants.BattlerID, itemID constants.Item, percent bool) state.ItemEffect {
	ab := e.GetBattlerAbility(battler)
	if !(e.S.Scripting.OverrideBerryReqs && e.S.BattleMons[battler].HP == e.S.BattleMons[battler].MaxHP) &&
		!(e.S.BattleCfg.HealBlocking >= constants.Gen5 && e.S.BattleMons[battler].Volatiles.HealBlock) &&
		e.HasEnoughHpToEatBerry(battler, ab, 2, itemID) {
		param := int32(e.getItemHoldEffectParam(itemID))
		var heal int32
		if percent {
			if param == 0 {
				param = 25
			}
			heal = int32(e.GetNonDynamaxMaxHP(battler)) * param / 100
		} else {
			if param == 0 {
				param = 10
			}
			heal = param
		}
		if ab == constants.AbilityRipen && e.getItemPocket(itemID) == constants.PocketBerries {
			heal *= 2
		}
		e.S.SetHealAmount(battler, heal)
		e.BattleScriptCall(state.Script_BattleScript_ItemHealHP_RemoveItem)
		return state.ItemHPChange
	}
	return state.ItemNoEffect
}

func (e *Engine) itemRestorePP(battler constants.BattlerID, itemID constants.Item) state.ItemEffect {
	mon := e.S.GetBattlerMon(battler)
	if mon == nil {
		return state.ItemNoEffect
	}
	override := e.S.Scripting.OverrideBerryReqs
	ab := e.GetBattlerAbility(battler)
	restoreMove := -1
	missingMove := -1
	for i := 0; i < constants.MaxMonMoves; i++ {
		mv := mon.Box.Moves[i]
		if mv == constants.MoveNone {
			continue
		}
		if mon.Box.PP[i] == 0 {
			restoreMove = i
			break
		}
		if override && missingMove < 0 {
			maxPP := entity.CalculatePPWithBonus(e.S.Snap, mv, mon.Box.PPBonuses, uint8(i))
			if mon.Box.PP[i] < maxPP {
				missingMove = i
			}
		}
	}
	if restoreMove < 0 && override {
		restoreMove = missingMove
	}
	if restoreMove < 0 {
		return state.ItemNoEffect
	}
	mv := mon.Box.Moves[restoreMove]
	maxPP := entity.CalculatePPWithBonus(e.S.Snap, mv, mon.Box.PPBonuses, uint8(restoreMove))
	ppRestored := e.getItemHoldEffectParam(itemID)
	if ppRestored == 0 {
		ppRestored = 10
	}
	if ab == constants.AbilityRipen {
		ppRestored *= 2
		e.S.BattlerAbility = battler
	}
	newPP := uint16(mon.Box.PP[restoreMove]) + uint16(ppRestored)
	if newPP > uint16(maxPP) {
		newPP = uint16(maxPP)
	}
	mon.Box.PP[restoreMove] = uint8(newPP)
	if e.S.MoveIsPermanent(battler, uint8(restoreMove)) {
		e.S.BattleMons[battler].PP[restoreMove] = uint8(newPP)
	}
	e.S.TextBuffs[0] = state.TextBuffValue{Kind: state.TextBuffMove, MoveID: mv}
	e.S.Scripting.Battler = battler
	e.BattleScriptCall(state.Script_BattleScript_BerryPPHeal)
	return state.ItemPPChange
}

func (e *Engine) healConfuseBerry(battler constants.BattlerID, itemID constants.Item, flavor constants.Flavor) state.ItemEffect {
	hpFraction := uint32(2)
	if e.S.BattleCfg.ConfuseBerriesHeal >= constants.Gen7 {
		hpFraction = 4
	}
	ab := e.GetBattlerAbility(battler)
	if e.HasEnoughHpToEatBerry(battler, ab, hpFraction, itemID) &&
		!(e.S.BattleCfg.HealBlocking >= constants.Gen5 && e.S.BattleMons[battler].Volatiles.HealBlock) {
		div := int32(e.getItemHoldEffectParam(itemID))
		if div == 0 {
			if e.S.BattleCfg.ConfuseBerriesHeal >= constants.Gen8 {
				div = 3
			} else if e.S.BattleCfg.ConfuseBerriesHeal >= constants.Gen7 {
				div = 2
			} else {
				div = 8
			}
		}
		heal := int32(e.GetNonDynamaxMaxHP(battler)) / div
		if ab == constants.AbilityRipen {
			heal *= 2
		}
		e.S.SetHealAmount(battler, heal)
		if entity.GetFlavorRelationByPersonality(e.S.BattleMons[battler].Personality, flavor) < 0 {
			e.BattleScriptCall(state.Script_BattleScript_BerryConfuseHeal)
		} else {
			e.BattleScriptCall(state.Script_BattleScript_ItemHealHP_RemoveItem)
		}
		return state.ItemHPChange
	}
	return state.ItemNoEffect
}

func (e *Engine) statRaiseBerry(battler constants.BattlerID, itemID constants.Item, statID constants.Stat) state.ItemEffect {
	ab := e.GetBattlerAbility(battler)
	frac := uint32(e.getItemHoldEffectParam(itemID))
	if frac == 0 {
		frac = 4
	}
	if e.CompareStat(battler, statID, constants.MaxStatStage, constants.CmpLessThan, ab) &&
		e.HasEnoughHpToEatBerry(battler, ab, frac, itemID) {
		e.S.EffectBattler = battler
		e.S.Scripting.Battler = battler
		stages := uint8(1)
		if ab == constants.AbilityRipen {
			stages = 2
		}
		e.S.Scripting.StatChanger = state.EncodeStatChanger(uint8(statID), stages, false)
		e.S.Scripting.AnimArg1 = uint8(statAnimPlus1) + uint8(statID)
		e.S.Scripting.AnimArg2 = 0
		e.BattleScriptCall(state.Script_BattleScript_ConsumableStatRaiseRet)
		return state.ItemStatsChange
	}
	return state.ItemNoEffect
}

func (e *Engine) criticalHitRatioUpBerry(battler constants.BattlerID, itemID constants.Item) state.ItemEffect {
	frac := uint32(e.getItemHoldEffectParam(itemID))
	if frac == 0 {
		frac = 4
	}
	if !e.S.BattleMons[battler].Volatiles.FocusEnergy && !e.S.BattleMons[battler].Volatiles.DragonCheer &&
		e.HasEnoughHpToEatBerry(battler, e.GetBattlerAbility(battler), frac, itemID) {
		e.S.BattleMons[battler].Volatiles.FocusEnergy = true
		e.BattleScriptCall(state.Script_BattleScript_BerryFocusEnergy)
		return state.ItemEffectOther
	}
	return state.ItemNoEffect
}

func (e *Engine) randomStatRaiseBerry(battler constants.BattlerID, itemID constants.Item) state.ItemEffect {
	ab := e.GetBattlerAbility(battler)
	var eligible []constants.Stat
	for stat := constants.StatAtk; stat < constants.NumStats; stat++ {
		if e.CompareStat(battler, stat, constants.MaxStatStage, constants.CmpLessThan, ab) {
			eligible = append(eligible, stat)
		}
	}
	if len(eligible) == 0 {
		return state.ItemNoEffect
	}
	frac := uint32(e.getItemHoldEffectParam(itemID))
	if frac == 0 {
		frac = 4
	}
	if !e.HasEnoughHpToEatBerry(battler, ab, frac, itemID) {
		return state.ItemNoEffect
	}
	idx := e.S.RNG.RandomUniform(rng.RNGRandomStatUp, 0, uint32(len(eligible)-1))
	stat := eligible[idx]
	e.S.TextBuffs[0] = state.TextBuffValue{Kind: state.TextBuffStat, StatID: uint8(stat)}
	stages := uint8(2)
	if ab == constants.AbilityRipen {
		stages = 4
	}
	e.S.Scripting.StatChanger = state.EncodeStatChanger(uint8(stat), stages, false)
	e.S.Scripting.AnimArg1 = uint8(statAnimPlus2) + uint8(stat)
	e.S.Scripting.AnimArg2 = 0
	e.BattleScriptCall(state.Script_BattleScript_ConsumableStatRaiseRet)
	return state.ItemStatsChange
}

func (e *Engine) trySetMicleBerry(battler constants.BattlerID, itemID constants.Item) state.ItemEffect {
	if e.HasEnoughHpToEatBerry(battler, e.GetBattlerAbility(battler), 4, itemID) {
		e.S.Struct.BattlerState[battler].UsedMicleBerry = true
		e.BattleScriptCall(state.Script_BattleScript_MicleBerryActivate)
		return state.ItemEffectOther
	}
	return state.ItemNoEffect
}

// ItemBattleEffects evalúa y dispara el efecto del objeto equipado de itemBattler en la ventana timing
// (PBH: ItemBattleEffects en src/battle_hold_effects.c:1007-1221).
func (e *Engine) ItemBattleEffects(itemBattler, battler constants.BattlerID, holdEffect constants.HoldEffect, timing ActivationTiming) state.ItemEffect {
	var item constants.Item
	if timing == TimingOnBerry || timing == TimingOnFling {
		item = e.S.LastUsedItem
	} else {
		item = e.S.BattleMons[itemBattler].Item
	}

	if holdEffect == constants.HoldEffectNone || !e.matchesActivationTiming(holdEffect, timing) || e.IsUnnerveBlocked(itemBattler, item) {
		return state.ItemNoEffect
	}

	if !e.S.IsBattlerAlive(itemBattler) &&
		holdEffect != constants.HoldEffectRowapBerry &&
		holdEffect != constants.HoldEffectJabocaBerry &&
		holdEffect != constants.HoldEffectRockyHelmet {
		return state.ItemNoEffect
	}

	var effect state.ItemEffect
	switch holdEffect {
	case constants.HoldEffectDoublePrize:
		effect = e.tryDoublePrize(itemBattler)
	case constants.HoldEffectRoomService:
		effect = e.tryRoomService(itemBattler)
	case constants.HoldEffectTerrainSeed:
		effect = e.tryTerrainSeeds(itemBattler, item)
	case constants.HoldEffectBerserkGene:
		effect = e.tryBerserkGene(itemBattler)
	case constants.HoldEffectBoosterEnergy:
		effect = e.TryBoosterEnergy(itemBattler, e.GetBattlerAbility(itemBattler))
	case constants.HoldEffectWhiteHerb:
		effect = e.restoreWhiteHerbStats(itemBattler, timing)
	case constants.HoldEffectMirrorHerb:
		effect = e.tryConsumeMirrorHerb(itemBattler)
	case constants.HoldEffectFlinch:
		effect = e.tryKingsRock(itemBattler, battler, item)
	case constants.HoldEffectAirBalloon:
		effect = e.tryAirBalloon(itemBattler, timing)
	case constants.HoldEffectRockyHelmet:
		effect = e.tryRockyHelmet(itemBattler, battler, item)
	case constants.HoldEffectWeaknessPolicy:
		effect = e.tryWeaknessPolicy(itemBattler)
	case constants.HoldEffectSnowball:
		effect = e.tryTypeAbsorbStatItem(itemBattler, constants.TypeIce, constants.StatAtk)
	case constants.HoldEffectLuminousMoss:
		effect = e.tryTypeAbsorbStatItem(itemBattler, constants.TypeWater, constants.StatSpDef)
	case constants.HoldEffectCellBattery:
		effect = e.tryTypeAbsorbStatItem(itemBattler, constants.TypeElectric, constants.StatAtk)
	case constants.HoldEffectAbsorbBulb:
		effect = e.tryTypeAbsorbStatItem(itemBattler, constants.TypeWater, constants.StatSpAtk)
	case constants.HoldEffectJabocaBerry:
		effect = e.tryJabocaRowapBerry(itemBattler, battler, item, true)
	case constants.HoldEffectRowapBerry:
		effect = e.tryJabocaRowapBerry(itemBattler, battler, item, false)
	case constants.HoldEffectEnigmaBerry:
		effect = e.trySetEnigmaBerry(itemBattler, battler)
	case constants.HoldEffectBlunderPolicy:
		effect = e.tryBlunderPolicy(itemBattler)
	case constants.HoldEffectMentalHerb:
		effect = e.tryMentalHerb(itemBattler)
	case constants.HoldEffectThroatSpray:
		effect = e.tryThroatSpray(itemBattler)
	case constants.HoldEffectKeeBerry:
		effect = e.damagedStatBoostBerryEffect(itemBattler, battler, constants.StatDef, constants.DamageCategoryPhysical)
	case constants.HoldEffectMarangaBerry:
		effect = e.damagedStatBoostBerryEffect(itemBattler, battler, constants.StatSpDef, constants.DamageCategorySpecial)
	case constants.HoldEffectShellBell:
		effect = e.tryShellBell(itemBattler)
	case constants.HoldEffectLifeOrb:
		effect = e.tryLifeOrb(itemBattler)
	case constants.HoldEffectStickyBarb:
		if timing == TimingOnTargetHit {
			effect = e.tryStickyBarbOnTargetHit(itemBattler, battler, item)
		} else {
			effect = e.tryStickyBarbOnEndTurn(itemBattler, item)
		}
	case constants.HoldEffectToxicOrb:
		effect = e.tryToxicOrb(itemBattler)
	case constants.HoldEffectFlameOrb:
		effect = e.tryFlameOrb(itemBattler)
	case constants.HoldEffectLeftovers:
		effect = e.tryLeftovers(itemBattler, holdEffect)
	case constants.HoldEffectBlackSludge:
		if e.HasAnyType(itemBattler, false, constants.TypePoison) {
			effect = e.tryLeftovers(itemBattler, holdEffect)
		} else {
			effect = e.tryBlackSludgeDamage(itemBattler, holdEffect)
		}
	case constants.HoldEffectCurePar:
		effect = e.tryCureParalysis(itemBattler)
	case constants.HoldEffectCurePsn:
		effect = e.tryCurePoison(itemBattler)
	case constants.HoldEffectCureBrn:
		effect = e.tryCureBurn(itemBattler)
	case constants.HoldEffectCureFrz:
		effect = e.tryCureFreezeOrFrostbite(itemBattler)
	case constants.HoldEffectCureSlp:
		effect = e.tryCureSleep(itemBattler)
	case constants.HoldEffectCureConfusion:
		effect = e.tryCureConfusion(itemBattler)
	case constants.HoldEffectCureStatus:
		effect = e.tryCureAnyStatus(itemBattler)
	case constants.HoldEffectRestoreHP:
		effect = e.itemHealHP(itemBattler, item, false)
	case constants.HoldEffectRestorePctHP:
		effect = e.itemHealHP(itemBattler, item, true)
	case constants.HoldEffectRestorePP:
		effect = e.itemRestorePP(itemBattler, item)
	case constants.HoldEffectConfuseSpicy:
		effect = e.healConfuseBerry(itemBattler, item, constants.FlavorSpicy)
	case constants.HoldEffectConfuseDry:
		effect = e.healConfuseBerry(itemBattler, item, constants.FlavorDry)
	case constants.HoldEffectConfuseSweet:
		effect = e.healConfuseBerry(itemBattler, item, constants.FlavorSweet)
	case constants.HoldEffectConfuseBitter:
		effect = e.healConfuseBerry(itemBattler, item, constants.FlavorBitter)
	case constants.HoldEffectConfuseSour:
		effect = e.healConfuseBerry(itemBattler, item, constants.FlavorSour)
	case constants.HoldEffectAttackUp:
		effect = e.statRaiseBerry(itemBattler, item, constants.StatAtk)
	case constants.HoldEffectDefenseUp:
		effect = e.statRaiseBerry(itemBattler, item, constants.StatDef)
	case constants.HoldEffectSpeedUp:
		effect = e.statRaiseBerry(itemBattler, item, constants.StatSpeed)
	case constants.HoldEffectSpAttackUp:
		effect = e.statRaiseBerry(itemBattler, item, constants.StatSpAtk)
	case constants.HoldEffectSpDefenseUp:
		effect = e.statRaiseBerry(itemBattler, item, constants.StatSpDef)
	case constants.HoldEffectCriticalUp:
		effect = e.criticalHitRatioUpBerry(itemBattler, item)
	case constants.HoldEffectRandomStatUp:
		effect = e.randomStatRaiseBerry(itemBattler, item)
	case constants.HoldEffectMicleBerry:
		effect = e.trySetMicleBerry(itemBattler, item)
	}

	if effect == state.ItemStatusChange {
		if mon := e.S.GetBattlerMon(itemBattler); mon != nil {
			mon.Status = e.S.BattleMons[itemBattler].Status1
		}
		e.S.EmitEvent(state.BattleEvent{
			Kind:    state.EventStatusUpdate,
			Battler: itemBattler,
			Status:  e.S.BattleMons[itemBattler].Status1,
		})
	}

	if effect != state.ItemNoEffect {
		e.S.LastUsedItem = item
		e.S.Scripting.Battler = itemBattler
		e.S.PotentialItemEffectTarget = itemBattler
		if e.getItemPocket(item) == constants.PocketBerries {
			e.S.GetBattlerPartyState(itemBattler).AteBerry = true
		}
	}

	return effect
}
