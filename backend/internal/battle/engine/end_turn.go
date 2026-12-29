// PBH Ref: src/battle_end_turn.c, include/battle_end_turn.h
package engine

import (
	"github.com/F4nk1/pokemno/backend/internal/battle/state"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
)

func (e *Engine) getBattlerSideForMessage(side constants.BattleSide) constants.BattlerID {
	for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
		if e.S.GetBattlerSide(b) == side {
			return b
		}
	}
	return 0
}

// DoEndTurnEffects ejecuta las 50 etapas exactas de fin de turno en orden estricto PBH
// (PBH: DoEndTurnEffects y sEndTurnEffectHandlers en src/battle_end_turn.c:1461-1524).
func (e *Engine) DoEndTurnEffects() bool {
	for {
		if uint8(e.S.Struct.EventState.EndTurnBattler) >= e.S.BattlersCount ||
			e.S.Struct.EventState.BattlerSide >= constants.NumBattleSides {
			e.S.Struct.EventState.EndTurnBattler = 0
			e.S.Struct.EventState.BattlerSide = 0
			e.S.Struct.EventState.EndTurnBlock = 0
			e.S.Struct.EventState.EndTurn++
		}

		if e.S.Struct.EventState.EndTurn >= constants.EndTurnCount {
			return false
		}

		battler := e.S.BattlerByTurnOrder[e.S.Struct.EventState.EndTurnBattler]
		e.S.BattlerAttacker = battler

		if e.dispatchEndTurnStage(e.S.Struct.EventState.EndTurn, battler) {
			return true
		}
	}
}

func (e *Engine) dispatchEndTurnStage(stage constants.EndTurnResolutionOrder, battler constants.BattlerID) bool {
	switch stage {
	case constants.EndTurnOrder:
		return e.handleEndTurnOrder(battler)
	case constants.EndTurnVarious:
		return e.handleEndTurnVarious(battler)
	case constants.EndTurnWeather:
		return e.handleEndTurnWeather(battler)
	case constants.EndTurnWeatherDamage:
		return e.handleEndTurnWeatherDamage(battler)
	case constants.EndTurnEmergencyExit1, constants.EndTurnEmergencyExit2,
		constants.EndTurnEmergencyExit3, constants.EndTurnEmergencyExit4:
		return e.handleEndTurnEmergencyExit(battler)
	case constants.EndTurnAffection:
		return e.handleEndTurnAffection(battler)
	case constants.EndTurnFutureSight:
		return e.handleEndTurnFutureSight(battler)
	case constants.EndTurnWish:
		return e.handleEndTurnWish(battler)
	case constants.EndTurnFirstEventBlock:
		return e.handleEndTurnFirstEventBlock(battler)
	case constants.EndTurnAquaRing:
		return e.handleEndTurnAquaRing(battler)
	case constants.EndTurnIngrain:
		return e.handleEndTurnIngrain(battler)
	case constants.EndTurnLeechSeed:
		return e.handleEndTurnLeechSeed(battler)
	case constants.EndTurnPoison:
		return e.handleEndTurnPoison(battler)
	case constants.EndTurnBurn:
		return e.handleEndTurnBurn(battler)
	case constants.EndTurnFrostbite:
		return e.handleEndTurnFrostbite(battler)
	case constants.EndTurnNightmare:
		return e.handleEndTurnNightmare(battler)
	case constants.EndTurnCurse:
		return e.handleEndTurnCurse(battler)
	case constants.EndTurnWrap:
		return e.handleEndTurnWrap(battler)
	case constants.EndTurnSaltCure:
		return e.handleEndTurnSaltCure(battler)
	case constants.EndTurnOctolock:
		return e.handleEndTurnOctolock(battler)
	case constants.EndTurnSyrupBomb:
		return e.handleEndTurnSyrupBomb(battler)
	case constants.EndTurnTaunt:
		return e.handleEndTurnTaunt(battler)
	case constants.EndTurnTorment:
		return e.handleEndTurnTorment(battler)
	case constants.EndTurnEncore:
		return e.handleEndTurnEncore(battler)
	case constants.EndTurnDisable:
		return e.handleEndTurnDisable(battler)
	case constants.EndTurnMagnetRise:
		return e.handleEndTurnMagnetRise(battler)
	case constants.EndTurnTelekinesis:
		return e.handleEndTurnTelekinesis(battler)
	case constants.EndTurnHealBlock:
		return e.handleEndTurnHealBlock(battler)
	case constants.EndTurnEmbargo:
		return e.handleEndTurnEmbargo(battler)
	case constants.EndTurnYawn:
		return e.handleEndTurnYawn(battler)
	case constants.EndTurnPerishSong:
		return e.handleEndTurnPerishSong(battler)
	case constants.EndTurnRoost:
		return e.handleEndTurnRoost(battler)
	case constants.EndTurnSecondEventBlock:
		return e.handleEndTurnSecondEventBlock(battler)
	case constants.EndTurnTrickRoom:
		return e.handleEndTurnTrickRoom()
	case constants.EndTurnGravity:
		return e.handleEndTurnGravity()
	case constants.EndTurnWaterSport:
		return e.handleEndTurnWaterSport()
	case constants.EndTurnMudSport:
		return e.handleEndTurnMudSport()
	case constants.EndTurnWonderRoom:
		return e.handleEndTurnWonderRoom()
	case constants.EndTurnMagicRoom:
		return e.handleEndTurnMagicRoom()
	case constants.EndTurnTerrain:
		return e.handleEndTurnTerrain()
	case constants.EndTurnThirdEventBlock:
		return e.handleEndTurnThirdEventBlock(battler)
	case constants.EndTurnFormChange:
		return e.handleEndTurnFormChange(battler)
	case constants.EndTurnEjectPack:
		e.S.Struct.EventState.EndTurn++
		return e.TrySwitchInEjectPack(EjectPackEndTurn)
	case constants.EndTurnDynamax:
		return e.handleEndTurnDynamax(battler)
	case constants.EndTurnTrainerASlides, constants.EndTurnTrainerBSlides, constants.EndTurnTrainerPartnerSlides:
		e.S.Struct.EventState.EndTurn++
		return false
	default:
		e.S.Struct.EventState.EndTurn++
		return false
	}
}

func (e *Engine) handleEndTurnOrder(_ constants.BattlerID) bool {
	e.S.BattleTurnCounter++
	e.S.Struct.EventState.EndTurn++
	for i := constants.BattlerID(0); uint8(i) < e.S.BattlersCount; i++ {
		e.S.BattlerByTurnOrder[i] = i
	}
	e.SortBattlersBySpeed(e.S.BattlerByTurnOrder[:e.S.BattlersCount], false)
	return false
}

func (e *Engine) handleEndTurnVarious(_ constants.BattlerID) bool {
	e.S.Struct.EventState.EndTurn++

	if e.S.FieldTimers.FairyLockTimer > 0 {
		e.S.FieldTimers.FairyLockTimer--
		if e.S.FieldTimers.FairyLockTimer == 0 {
			e.S.FieldStatuses &^= constants.StatusFieldFairyLock
		}
	}

	for side := constants.BattleSide(0); side < constants.NumBattleSides; side++ {
		if e.S.SideTimers[side].DamageNonTypesTimer > 0 {
			e.S.SideTimers[side].DamageNonTypesTimer--
			if e.S.SideTimers[side].DamageNonTypesTimer == 0 {
				e.S.SideStatuses[side] &^= constants.SideStatusDamageNonTypes
			}
		}
	}

	for i := constants.BattlerID(0); uint8(i) < e.S.BattlersCount; i++ {
		vol := &e.S.BattleMons[i].Volatiles
		if vol.ThroatChopTimer > 0 {
			vol.ThroatChopTimer--
		}
		if vol.LockOn > 0 {
			vol.LockOn--
		}
		if e.S.BattleCfg.Charge < constants.Gen9 && vol.ChargeTimer > 0 {
			vol.ChargeTimer--
		}
		if vol.LaserFocusTimer > 0 {
			vol.LaserFocusTimer--
			if vol.LaserFocusTimer == 0 {
				vol.LaserFocus = false
			}
		}
		e.S.Struct.BattlerState[i].WasAboveHalfHP = e.S.BattleMons[i].HP > e.S.BattleMons[i].MaxHP/2
	}

	if e.S.Struct.IncrementEchoedVoice {
		if e.S.Struct.EchoedVoiceCounter < 4 {
			e.S.Struct.EchoedVoiceCounter++
		}
		e.S.Struct.IncrementEchoedVoice = false
	} else {
		e.S.Struct.EchoedVoiceCounter = 0
	}

	return false
}

func (e *Engine) handleEndTurnWeather(_ constants.BattlerID) bool {
	e.S.Struct.EventState.EndTurn++
	return e.EndOrContinueWeather()
}

func (e *Engine) handleEndTurnWeatherDamage(battler constants.BattlerID) bool {
	curr := e.GetCurrentBattleWeather()
	if curr == 0xFF {
		e.S.Struct.EventState.EndTurnBattler = 0
		e.S.Struct.EventState.EndTurn++
		return false
	}
	e.S.Struct.EventState.EndTurnBattler++
	if !e.S.IsBattlerAlive(battler) || !e.HasWeatherEffect() {
		return false
	}
	ab := e.GetBattlerAbility(battler)
	switch constants.BattleWeather(curr) {
	case constants.BattleWeatherRain, constants.BattleWeatherRainPrimal, constants.BattleWeatherRainDownpour:
		if ab == constants.AbilityDrySkin || ab == constants.AbilityRainDish {
			return e.AbilityBattleEffects(state.AbilityEffectEndTurn, battler, ab, constants.MoveNone, true)
		}
	case constants.BattleWeatherSun, constants.BattleWeatherSunPrimal:
		if ab == constants.AbilityDrySkin || ab == constants.AbilitySolarPower {
			return e.AbilityBattleEffects(state.AbilityEffectEndTurn, battler, ab, constants.MoveNone, true)
		}
	case constants.BattleWeatherSandstorm:
		if ab != constants.AbilitySandVeil && ab != constants.AbilitySandForce &&
			ab != constants.AbilitySandRush && ab != constants.AbilityOvercoat &&
			!e.HasAnyType(battler, false, constants.TypeRock, constants.TypeGround, constants.TypeSteel) &&
			e.S.BattleMons[battler].Volatiles.SemiInvulnerable != constants.StateUnderground &&
			e.S.BattleMons[battler].Volatiles.SemiInvulnerable != constants.StateUnderwater &&
			e.GetBattlerHoldEffect(battler) != constants.HoldEffectSafetyGoggles &&
			!e.IsAbilityAndRecord(battler, ab, constants.AbilityMagicGuard) {
			e.S.SetPassiveDamageAmount(battler, int32(e.GetNonDynamaxMaxHP(battler)/16))
			e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgSandstorm)
			e.BattleScriptExecute(state.Script_BattleScript_DamagingWeather)
			return true
		}
	case constants.BattleWeatherHail, constants.BattleWeatherSnow:
		if ab == constants.AbilityIceBody {
			return e.AbilityBattleEffects(state.AbilityEffectEndTurn, battler, ab, constants.MoveNone, true)
		}
		if constants.BattleWeather(curr) == constants.BattleWeatherHail {
			if ab != constants.AbilitySnowCloak && ab != constants.AbilityOvercoat &&
				!e.HasAnyType(battler, false, constants.TypeIce) &&
				e.S.BattleMons[battler].Volatiles.SemiInvulnerable != constants.StateUnderground &&
				e.S.BattleMons[battler].Volatiles.SemiInvulnerable != constants.StateUnderwater &&
				e.GetBattlerHoldEffect(battler) != constants.HoldEffectSafetyGoggles &&
				!e.IsAbilityAndRecord(battler, ab, constants.AbilityMagicGuard) {
				e.S.SetPassiveDamageAmount(battler, int32(e.GetNonDynamaxMaxHP(battler)/16))
				e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgHail)
				e.BattleScriptExecute(state.Script_BattleScript_DamagingWeather)
				return true
			}
		}
	}
	return false
}

func (e *Engine) handleEndTurnEmergencyExit(battler constants.BattlerID) bool {
	e.S.Struct.EventState.EndTurnBattler++
	if e.EmergencyExitCanBeTriggered(battler) {
		ab := e.GetBattlerAbility(battler)
		e.S.BattlerAbility = battler
		e.S.LastUsedAbility = ab
		e.S.Scripting.Battler = battler
		e.BattleScriptExecute(state.Script_BattleScript_EmergencyExitEnd2)
		return true
	}
	return false
}

func (e *Engine) handleEndTurnAffection(battler constants.BattlerID) bool {
	e.S.Struct.EventState.EndTurnBattler++
	if !e.S.BattleCfg.AffectionMechanics || !e.S.IsBattlerAlive(battler) || !e.S.IsOnPlayerSide(battler) {
		return false
	}
	if e.S.BattleMons[battler].Status1 != 0 && e.S.BattleMons[battler].Friendship == 255 && e.S.RNG.Random()%100 < 20 {
		e.S.BattleCommunication[constants.MultistringChooser] = 1
		e.BattleScriptExecute(state.Script_BattleScript_AffectionBasedStatusHeal)
		return true
	}
	return false
}

func (e *Engine) handleEndTurnFutureSight(battler constants.BattlerID) bool {
	e.S.Struct.EventState.EndTurnBattler++
	fs := &e.S.Struct.FutureSight[battler]
	if fs.Counter > 0 {
		fs.Counter--
		if fs.Counter == 0 && e.S.IsBattlerAlive(battler) {
			if fs.Move == constants.MoveFutureSight {
				e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgFutureSight)
			} else {
				e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgDoomDesire)
			}
			e.S.TextBuffs[0] = state.TextBuffValue{Kind: state.TextBuffMove, MoveID: fs.Move}
			e.S.BattlerTarget = battler
			e.S.BattlerAttacker = fs.BattlerIndex
			e.S.CurrentMove = fs.Move
			e.S.Struct.EventState.AtkCanceler = constants.CancelerTargetFailure
			if !e.IsFutureSightAttackerInParty(e.S.BattlerAttacker, e.S.BattlerTarget, e.S.CurrentMove) {
				e.SetTypeBeforeUsingMove(e.S.CurrentMove, e.S.BattlerAttacker)
			}
			e.BattleScriptExecute(state.Script_BattleScript_MonTookFutureAttack)
			return true
		}
	}
	return false
}

func (e *Engine) handleEndTurnWish(battler constants.BattlerID) bool {
	e.S.Struct.EventState.EndTurnBattler++
	w := &e.S.Struct.Wish[battler]
	if w.Counter > 0 {
		w.Counter--
		if w.Counter == 0 && e.S.IsBattlerAlive(battler) {
			var wishHeal int32
			e.S.BattlerTarget = battler
			e.S.TextBuffs[0] = state.TextBuffValue{Kind: state.TextBuffMonNickWithPrefix, BattlerID: battler, PartyIdx: w.PartyID}
			party := e.S.GetBattlerParty(battler)
			if e.S.BattleCfg.WishHPSource >= constants.Gen5 && party != nil && int(w.PartyID) < constants.PartySize {
				wishHeal = int32(party[w.PartyID].MaxHP / 2)
			} else {
				wishHeal = int32(e.GetNonDynamaxMaxHP(battler) / 2)
			}
			e.S.SetHealAmount(battler, wishHeal)
			if e.S.BattleMons[battler].Volatiles.HealBlock {
				e.BattleScriptExecute(state.Script_BattleScript_WishButHealBlocked)
			} else if e.S.BattleMons[battler].HP == e.S.BattleMons[battler].MaxHP {
				e.BattleScriptExecute(state.Script_BattleScript_WishButFullHp)
			} else {
				e.BattleScriptExecute(state.Script_BattleScript_WishComesTrue)
			}
			return true
		}
	}
	return false
}

func (e *Engine) handleEndTurnFirstEventBlock(battler constants.BattlerID) bool {
	if !e.S.IsBattlerAlive(battler) {
		e.S.Struct.EventState.EndTurnBlock = 0
		e.S.Struct.EventState.EndTurnBattler++
		return false
	}
	effect := false
	switch constants.FirstEventBlock(e.S.Struct.EventState.EndTurnBlock) {
	case constants.FirstEventBlockGMaxMoveResidual:
		side := e.S.GetBattlerSide(battler)
		if e.S.SideStatuses[side]&constants.SideStatusDamageNonTypes != 0 {
			if !e.HasAnyType(battler, false, e.S.SideTimers[side].DamageNonTypesType) &&
				!e.IsAbilityAndRecord(battler, e.GetBattlerAbility(battler), constants.AbilityMagicGuard) {
				e.S.SetPassiveDamageAmount(battler, int32(e.GetNonDynamaxMaxHP(battler)/6))
				e.ChooseDamageNonTypesString(e.S.SideTimers[side].DamageNonTypesType)
				e.BattleScriptExecute(state.Script_BattleScript_DamageNonTypesContinues)
				effect = true
			}
		}
		e.S.Struct.EventState.EndTurnBlock++

	case constants.FirstEventBlockSeaOfFireDamage:
		if e.S.SideStatuses[e.S.GetBattlerSide(battler)]&constants.SideStatusSeaOfFire != 0 {
			e.S.BattlerAttacker = battler
			e.S.SetPassiveDamageAmount(battler, int32(e.GetNonDynamaxMaxHP(battler)/8))
			e.BattleScriptExecute(state.Script_BattleScript_HurtByTheSeaOfFire)
			effect = true
		}
		e.S.Struct.EventState.EndTurnBlock++

	case constants.FirstEventBlockThrash:
		vol := &e.S.BattleMons[battler].Volatiles
		if vol.RampageTurns > 0 && vol.SemiInvulnerable != constants.StateSkyDrop {
			vol.RampageTurns--
			if vol.UnableToUseMove {
				vol.MultipleTurns = false
				vol.RampageTurns = 0
			} else if vol.RampageTurns == 0 && vol.MultipleTurns {
				vol.MultipleTurns = false
				if vol.ConfusionTurns == 0 && e.CanBeConfused(battler) {
					maxTurns := uint32(e.S.BattleCfg.ConfusionTurns)
					if maxTurns < 2 {
						maxTurns = 4
					}
					vol.ConfusionTurns = uint8(e.S.RNG.RandomUniform(rng.RNGConfusionTurns, 2, maxTurns))
					e.BattleScriptExecute(state.Script_BattleScript_ThrashConfuses)
					effect = true
				}
			}
		}
		e.S.Struct.EventState.EndTurnBlock++

	case constants.FirstEventBlockGrassyTerrainHeal:
		if e.S.FieldStatuses&constants.StatusFieldGrassyTerrain != 0 &&
			!e.S.IsBattlerAtMaxHP(battler) &&
			!e.S.BattleMons[battler].Volatiles.HealBlock &&
			!e.IsSemiInvulnerable(battler, constants.CheckAll) &&
			e.IsBattlerGrounded(battler, e.GetBattlerAbility(battler), e.GetBattlerHoldEffect(battler)) {
			e.S.SetHealAmount(battler, int32(e.GetNonDynamaxMaxHP(battler)/16))
			e.BattleScriptExecute(state.Script_BattleScript_GrassyTerrainHeals)
			effect = true
		}
		e.S.Struct.EventState.EndTurnBlock++

	case constants.FirstEventBlockAbilities:
		ab := e.GetBattlerAbility(battler)
		switch ab {
		case constants.AbilityHealer, constants.AbilityHydration, constants.AbilityShedSkin:
			effect = e.AbilityBattleEffects(state.AbilityEffectEndTurn, battler, ab, constants.MoveNone, true)
		}
		e.S.Struct.EventState.EndTurnBlock++

	case constants.FirstEventBlockHealItems:
		if e.ItemBattleEffects(battler, 0, e.GetBattlerHoldEffect(battler), TimingLeftovers) != state.ItemNoEffect {
			effect = true
		}
		e.S.Struct.EventState.EndTurnBlock = 0
		e.S.Struct.EventState.EndTurnBattler++
	}
	return effect
}

func (e *Engine) handleEndTurnAquaRing(battler constants.BattlerID) bool {
	e.S.Struct.EventState.EndTurnBattler++
	if e.S.BattleMons[battler].Volatiles.AquaRing &&
		!e.S.BattleMons[battler].Volatiles.HealBlock &&
		!e.S.IsBattlerAtMaxHP(battler) &&
		e.S.IsBattlerAlive(battler) {
		e.S.SetHealAmount(battler, e.GetDrainedBigRootHP(battler, int32(e.GetNonDynamaxMaxHP(battler)/16)))
		e.BattleScriptExecute(state.Script_BattleScript_AquaRingHeal)
		return true
	}
	return false
}

func (e *Engine) handleEndTurnIngrain(battler constants.BattlerID) bool {
	e.S.Struct.EventState.EndTurnBattler++
	if e.S.BattleMons[battler].Volatiles.Root &&
		!e.S.BattleMons[battler].Volatiles.HealBlock &&
		!e.S.IsBattlerAtMaxHP(battler) &&
		e.S.IsBattlerAlive(battler) {
		e.S.SetHealAmount(battler, e.GetDrainedBigRootHP(battler, int32(e.GetNonDynamaxMaxHP(battler)/16)))
		e.BattleScriptExecute(state.Script_BattleScript_IngrainTurnHeal)
		return true
	}
	return false
}

func (e *Engine) handleEndTurnLeechSeed(battler constants.BattlerID) bool {
	e.S.Struct.EventState.EndTurnBattler++
	ls := e.S.BattleMons[battler].Volatiles.LeechSeed
	if ls == 0 || !e.S.IsBattlerAlive(battler) {
		return false
	}
	receiver := ls - 1
	if !e.S.IsBattlerAlive(receiver) || e.IsAbilityAndRecord(battler, e.GetBattlerAbility(battler), constants.AbilityMagicGuard) {
		return false
	}
	e.S.BattlerTarget = receiver
	e.S.Scripting.AnimArg1 = uint8(receiver)
	e.S.Scripting.AnimArg2 = uint8(battler)
	drainAmount := int32(e.GetNonDynamaxMaxHP(battler) / 8)
	healAmount := e.GetDrainedBigRootHP(receiver, drainAmount)
	if e.GetBattlerAbility(battler) == constants.AbilityLiquidOoze {
		e.S.SetPassiveDamageAmount(battler, drainAmount)
		e.S.SetPassiveDamageAmount(receiver, healAmount)
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgLeechSeedOoze)
		e.BattleScriptExecute(state.Script_BattleScript_LeechSeedTurnDrainLiquidOoze)
	} else if e.S.BattleMons[receiver].Volatiles.HealBlock {
		e.BattleScriptExecute(state.Script_BattleScript_LeechSeedTurnDrainHealBlock)
	} else {
		e.S.SetPassiveDamageAmount(battler, drainAmount)
		e.S.SetHealAmount(receiver, healAmount)
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgLeechSeedDrain)
		e.BattleScriptExecute(state.Script_BattleScript_LeechSeedTurnDrainRecovery)
	}
	return true
}

func (e *Engine) handleEndTurnPoison(battler constants.BattlerID) bool {
	e.S.Struct.EventState.EndTurnBattler++
	ab := e.GetBattlerAbility(battler)
	st := e.S.BattleMons[battler].Status1
	if st&constants.Status1PsnAny == 0 || !e.S.IsBattlerAlive(battler) || e.IsAbilityAndRecord(battler, ab, constants.AbilityMagicGuard) {
		return false
	}
	if ab == constants.AbilityPoisonHeal {
		if !e.S.IsBattlerAtMaxHP(battler) && !e.S.BattleMons[battler].Volatiles.HealBlock {
			e.S.SetHealAmount(battler, int32(e.GetNonDynamaxMaxHP(battler)/8))
			e.BattleScriptExecute(state.Script_BattleScript_PoisonHealActivates)
			return true
		}
		return false
	}
	if st&constants.Status1ToxicPoison != 0 {
		base := int32(e.GetNonDynamaxMaxHP(battler) / 16)
		if base < 1 {
			base = 1
		}
		if st&constants.Status1ToxicCounter != constants.Status1ToxicTurn(15) {
			e.S.BattleMons[battler].Status1 += constants.Status1ToxicTurn(1)
		}
		mult := int32((e.S.BattleMons[battler].Status1 & constants.Status1ToxicCounter) >> 8)
		if mult < 1 {
			mult = 1
		}
		e.S.SetPassiveDamageAmount(battler, base*mult)
		e.BattleScriptExecute(state.Script_BattleScript_PoisonTurnDmg)
		return true
	}
	e.S.SetPassiveDamageAmount(battler, int32(e.GetNonDynamaxMaxHP(battler)/8))
	e.BattleScriptExecute(state.Script_BattleScript_PoisonTurnDmg)
	return true
}

func (e *Engine) handleEndTurnBurn(battler constants.BattlerID) bool {
	e.S.Struct.EventState.EndTurnBattler++
	ab := e.GetBattlerAbility(battler)
	if e.S.BattleMons[battler].Status1&constants.Status1Burn == 0 || !e.S.IsBattlerAlive(battler) ||
		e.IsAbilityAndRecord(battler, ab, constants.AbilityMagicGuard) {
		return false
	}
	div := uint32(8)
	if e.S.BattleCfg.BurnDamage >= constants.Gen7 || e.S.BattleCfg.BurnDamage == constants.Gen1 {
		div = 16
	}
	burnDmg := int32(e.GetNonDynamaxMaxHP(battler) / div)
	if ab == constants.AbilityHeatproof {
		if burnDmg > (burnDmg/2)+1 {
			e.S.RecordAbilityBattle(battler, constants.AbilityHeatproof)
		}
		burnDmg /= 2
	}
	e.S.SetPassiveDamageAmount(battler, burnDmg)
	e.BattleScriptExecute(state.Script_BattleScript_BurnTurnDmg)
	return true
}

func (e *Engine) handleEndTurnFrostbite(battler constants.BattlerID) bool {
	e.S.Struct.EventState.EndTurnBattler++
	if e.S.BattleMons[battler].Status1&constants.Status1Frostbite == 0 || !e.S.IsBattlerAlive(battler) ||
		e.IsAbilityAndRecord(battler, e.GetBattlerAbility(battler), constants.AbilityMagicGuard) {
		return false
	}
	div := uint32(8)
	if e.S.BattleCfg.BurnDamage >= constants.Gen7 || e.S.BattleCfg.BurnDamage == constants.Gen1 {
		div = 16
	}
	e.S.SetPassiveDamageAmount(battler, int32(e.GetNonDynamaxMaxHP(battler)/div))
	e.BattleScriptExecute(state.Script_BattleScript_FrostbiteTurnDmg)
	return true
}

func (e *Engine) handleEndTurnNightmare(battler constants.BattlerID) bool {
	e.S.Struct.EventState.EndTurnBattler++
	if !e.S.BattleMons[battler].Volatiles.Nightmare || !e.S.IsBattlerAlive(battler) ||
		e.IsAbilityAndRecord(battler, e.GetBattlerAbility(battler), constants.AbilityMagicGuard) {
		return false
	}
	if e.S.BattleMons[battler].Status1&constants.Status1Sleep != 0 || e.GetBattlerAbility(battler) == constants.AbilityComatose {
		e.S.SetPassiveDamageAmount(battler, int32(e.GetNonDynamaxMaxHP(battler)/4))
		e.BattleScriptExecute(state.Script_BattleScript_NightmareTurnDmg)
		return true
	}
	e.S.BattleMons[battler].Volatiles.Nightmare = false
	return false
}

func (e *Engine) handleEndTurnCurse(battler constants.BattlerID) bool {
	e.S.Struct.EventState.EndTurnBattler++
	if e.S.BattleMons[battler].Volatiles.Cursed && e.S.IsBattlerAlive(battler) &&
		!e.IsAbilityAndRecord(battler, e.GetBattlerAbility(battler), constants.AbilityMagicGuard) {
		e.S.SetPassiveDamageAmount(battler, int32(e.GetNonDynamaxMaxHP(battler)/4))
		e.BattleScriptExecute(state.Script_BattleScript_CurseTurnDmg)
		return true
	}
	return false
}

func (e *Engine) handleEndTurnWrap(battler constants.BattlerID) bool {
	e.S.Struct.EventState.EndTurnBattler++
	vol := &e.S.BattleMons[battler].Volatiles
	if !vol.Wrapped || !e.S.IsBattlerAlive(battler) {
		return false
	}
	if vol.WrapTurns != 0 {
		vol.WrapTurns--
		if e.IsAbilityAndRecord(battler, e.GetBattlerAbility(battler), constants.AbilityMagicGuard) {
			return false
		}
		e.S.Scripting.AnimArg1 = uint8(vol.WrappedMove)
		e.S.Scripting.AnimArg2 = uint8(vol.WrappedMove >> 8)
		e.S.TextBuffs[0] = state.TextBuffValue{Kind: state.TextBuffMove, MoveID: vol.WrappedMove}
		div := uint32(16)
		if e.GetBattlerHoldEffect(vol.WrappedBy) == constants.HoldEffectBindingBand {
			if e.S.BattleCfg.BindingDamage >= constants.Gen6 {
				div = 6
			} else {
				div = 8
			}
		} else if e.S.BattleCfg.BindingDamage >= constants.Gen6 {
			div = 8
		}
		e.S.SetPassiveDamageAmount(battler, int32(e.GetNonDynamaxMaxHP(battler)/div))
		e.BattleScriptExecute(state.Script_BattleScript_WrapTurnDmg)
		return true
	}
	vol.Wrapped = false
	e.S.TextBuffs[0] = state.TextBuffValue{Kind: state.TextBuffMove, MoveID: vol.WrappedMove}
	e.BattleScriptExecute(state.Script_BattleScript_WrapEnds)
	return true
}

func (e *Engine) handleEndTurnSaltCure(battler constants.BattlerID) bool {
	e.S.Struct.EventState.EndTurnBattler++
	if e.S.BattleMons[battler].Volatiles.SaltCure && e.S.IsBattlerAlive(battler) &&
		!e.IsAbilityAndRecord(battler, e.GetBattlerAbility(battler), constants.AbilityMagicGuard) {
		div := uint32(8)
		if e.HasAnyType(battler, false, constants.TypeSteel, constants.TypeWater) {
			div = 4
		}
		e.S.SetPassiveDamageAmount(battler, int32(e.GetNonDynamaxMaxHP(battler)/div))
		e.S.TextBuffs[0] = state.TextBuffValue{Kind: state.TextBuffMove, MoveID: constants.MoveSaltCure}
		e.BattleScriptExecute(state.Script_BattleScript_SaltCureExtraDamage)
		return true
	}
	return false
}

func (e *Engine) handleEndTurnOctolock(battler constants.BattlerID) bool {
	e.S.Struct.EventState.EndTurnBattler++
	if e.S.BattleMons[battler].Volatiles.Octolock {
		e.S.BattlerTarget = battler
		e.S.BattlerAttacker = e.S.BattleMons[battler].Volatiles.BattlerPreventingEscape
		e.BattleScriptExecute(state.Script_BattleScript_OctolockEndTurn)
		return true
	}
	return false
}

func (e *Engine) handleEndTurnSyrupBomb(battler constants.BattlerID) bool {
	e.S.Struct.EventState.EndTurnBattler++
	vol := &e.S.BattleMons[battler].Volatiles
	if vol.SyrupBomb && e.S.IsBattlerAlive(battler) {
		if vol.SyrupBombTimer > 0 {
			vol.SyrupBombTimer--
			if vol.SyrupBombTimer == 0 {
				vol.SyrupBomb = false
			}
		}
		e.S.TextBuffs[0] = state.TextBuffValue{Kind: state.TextBuffMove, MoveID: constants.MoveSyrupBomb}
		e.BattleScriptExecute(state.Script_BattleScript_SyrupBombEndTurn)
		return true
	}
	return false
}

func (e *Engine) handleEndTurnTaunt(battler constants.BattlerID) bool {
	e.S.Struct.EventState.EndTurnBattler++
	vol := &e.S.BattleMons[battler].Volatiles
	if vol.TauntTimer > 0 {
		vol.TauntTimer--
		if vol.TauntTimer == 0 {
			e.S.Scripting.Battler = battler
			e.S.TextBuffs[0] = state.TextBuffValue{Kind: state.TextBuffMove, MoveID: constants.MoveTaunt}
			e.BattleScriptExecute(state.Script_BattleScript_BufferEndTurn)
			return true
		}
	}
	return false
}

func (e *Engine) handleEndTurnTorment(battler constants.BattlerID) bool {
	e.S.Struct.EventState.EndTurnBattler++
	vol := &e.S.BattleMons[battler].Volatiles
	if vol.TormentTimer > 0 {
		vol.TormentTimer--
		if vol.TormentTimer == 0 {
			vol.Torment = false
			e.S.Scripting.Battler = battler
			e.BattleScriptExecute(state.Script_BattleScript_TormentEnds)
			return true
		}
	}
	return false
}

func (e *Engine) handleEndTurnEncore(battler constants.BattlerID) bool {
	e.S.Struct.EventState.EndTurnBattler++
	bm := &e.S.BattleMons[battler]
	if bm.Volatiles.EncoreTimer == 0 {
		return false
	}
	pos := bm.Volatiles.EncoredMovePos
	if pos >= constants.MaxMonMoves || bm.Moves[pos] != bm.Volatiles.EncoredMove {
		bm.Volatiles.EncoredMove = constants.MoveNone
		bm.Volatiles.EncoreTimer = 0
		return false
	}
	bm.Volatiles.EncoreTimer--
	if bm.Volatiles.EncoreTimer == 0 || bm.PP[pos] == 0 {
		bm.Volatiles.EncoredMove = constants.MoveNone
		bm.Volatiles.EncoreTimer = 0
		e.S.Scripting.Battler = battler
		e.BattleScriptExecute(state.Script_BattleScript_EncoredNoMore)
		return true
	}
	return false
}

func (e *Engine) handleEndTurnDisable(battler constants.BattlerID) bool {
	e.S.Struct.EventState.EndTurnBattler++
	bm := &e.S.BattleMons[battler]
	if bm.Volatiles.DisableTimer == 0 {
		return false
	}
	found := false
	for i := 0; i < constants.MaxMonMoves; i++ {
		if bm.Moves[i] == bm.Volatiles.DisabledMove {
			found = true
			break
		}
	}
	if !found {
		bm.Volatiles.DisabledMove = constants.MoveNone
		bm.Volatiles.DisableTimer = 0
		return false
	}
	bm.Volatiles.DisableTimer--
	if bm.Volatiles.DisableTimer == 0 {
		bm.Volatiles.DisabledMove = constants.MoveNone
		e.S.Scripting.Battler = battler
		e.BattleScriptExecute(state.Script_BattleScript_DisabledNoMore)
		return true
	}
	return false
}

func (e *Engine) handleEndTurnMagnetRise(battler constants.BattlerID) bool {
	e.S.Struct.EventState.EndTurnBattler++
	vol := &e.S.BattleMons[battler].Volatiles
	if vol.MagnetRiseTimer > 0 {
		vol.MagnetRiseTimer--
		if vol.MagnetRiseTimer == 0 {
			vol.MagnetRise = false
			e.S.TextBuffs[0] = state.TextBuffValue{Kind: state.TextBuffString, StringID: constants.StringIDElectromagnetism}
			e.BattleScriptExecute(state.Script_BattleScript_BufferEndTurn)
			return true
		}
	}
	return false
}

func (e *Engine) handleEndTurnTelekinesis(battler constants.BattlerID) bool {
	e.S.Struct.EventState.EndTurnBattler++
	vol := &e.S.BattleMons[battler].Volatiles
	if vol.TelekinesisTimer > 0 {
		vol.TelekinesisTimer--
		if vol.TelekinesisTimer == 0 {
			vol.Telekinesis = false
			e.BattleScriptExecute(state.Script_BattleScript_TelekinesisEndTurn)
			return true
		}
	}
	return false
}

func (e *Engine) handleEndTurnHealBlock(battler constants.BattlerID) bool {
	e.S.Struct.EventState.EndTurnBattler++
	vol := &e.S.BattleMons[battler].Volatiles
	if vol.HealBlockTimer > 0 {
		vol.HealBlockTimer--
		if vol.HealBlockTimer == 0 {
			vol.HealBlock = false
			e.S.Scripting.Battler = battler
			e.S.TextBuffs[0] = state.TextBuffValue{Kind: state.TextBuffMove, MoveID: constants.MoveHealBlock}
			e.BattleScriptExecute(state.Script_BattleScript_BufferEndTurn)
			return true
		}
	}
	return false
}

func (e *Engine) handleEndTurnEmbargo(battler constants.BattlerID) bool {
	e.S.Struct.EventState.EndTurnBattler++
	vol := &e.S.BattleMons[battler].Volatiles
	if vol.EmbargoTimer > 0 {
		vol.EmbargoTimer--
		if vol.EmbargoTimer == 0 {
			vol.Embargo = false
			e.BattleScriptExecute(state.Script_BattleScript_EmbargoEndTurn)
			return true
		}
	}
	return false
}

func (e *Engine) handleEndTurnYawn(battler constants.BattlerID) bool {
	e.S.Struct.EventState.EndTurnBattler++
	vol := &e.S.BattleMons[battler].Volatiles
	if vol.Yawn == 0 {
		return false
	}
	vol.Yawn--
	ab := e.GetBattlerAbility(battler)
	if vol.Yawn != 0 || e.S.BattleMons[battler].Status1&constants.Status1Any != 0 ||
		ab == constants.AbilityVitalSpirit || ab == constants.AbilityInsomnia ||
		e.UproarWakeUpCheck(battler) ||
		(ab == constants.AbilityLeafGuard && e.IsBattlerWeatherAffected(battler, constants.BWeatherSun)) {
		return false
	}
	e.S.EffectBattler = battler
	e.S.BattlerTarget = battler
	he := e.GetBattlerHoldEffect(battler)
	if e.IsElectricTerrainAffected(battler, ab, he, e.S.FieldStatuses) {
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgTerrainpreventsElectric)
		e.BattleScriptExecute(state.Script_BattleScript_TerrainPreventsEnd2)
		return true
	}
	if e.IsMistyTerrainAffected(battler, ab, he, e.S.FieldStatuses) {
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgTerrainpreventsMisty)
		e.BattleScriptExecute(state.Script_BattleScript_TerrainPreventsEnd2)
		return true
	}
	if sv := e.IsAbilityOnSide(battler, constants.AbilitySweetVeil); sv != 0 {
		e.S.Scripting.Battler = constants.BattlerID(sv - 1)
		e.S.BattlerAbility = e.S.Scripting.Battler
		e.S.LastUsedAbility = constants.AbilitySweetVeil
		e.S.RecordAbilityBattle(e.S.Scripting.Battler, constants.AbilitySweetVeil)
		e.BattleScriptExecute(state.Script_BattleScript_ImmunityProtectedEnd2)
		return true
	}
	var turns uint32
	switch {
	case e.S.BattleCfg.SleepTurns >= constants.Gen5:
		turns = e.S.RNG.RandomUniform(rng.RNGSleepTurns, 2, 4)
	case e.S.BattleCfg.SleepTurns >= constants.Gen3:
		turns = e.S.RNG.RandomUniform(rng.RNGSleepTurns, 2, 5)
	default:
		turns = e.S.RNG.RandomUniform(rng.RNGSleepTurns, 2, 8)
	}
	e.S.BattleMons[battler].Status1 |= constants.Status1(turns)
	if mon := e.S.GetBattlerMon(battler); mon != nil {
		mon.Status = e.S.BattleMons[battler].Status1
	}
	e.S.EmitEvent(state.BattleEvent{Kind: state.EventStatusUpdate, Battler: battler, Status: e.S.BattleMons[battler].Status1})
	e.BattleScriptExecute(state.Script_BattleScript_YawnMakesAsleepEnd2)
	return true
}

func (e *Engine) handleEndTurnPerishSong(battler constants.BattlerID) bool {
	e.S.Struct.EventState.EndTurnBattler++
	vol := &e.S.BattleMons[battler].Volatiles
	if !e.S.IsBattlerAlive(battler) || !vol.PerishSong {
		return false
	}
	e.S.TextBuffs[0] = state.TextBuffValue{Kind: state.TextBuffNumber, IntValue: int32(vol.PerishSongTimer)}
	if vol.PerishSongTimer == 0 {
		vol.PerishSong = false
		e.S.SetPassiveDamageAmount(battler, int32(e.S.BattleMons[battler].HP))
		e.BattleScriptExecute(state.Script_BattleScript_PerishSongTakesLife)
	} else {
		vol.PerishSongTimer--
		e.BattleScriptExecute(state.Script_BattleScript_PerishSongCountGoesDown)
	}
	return true
}

func (e *Engine) handleEndTurnRoost(battler constants.BattlerID) bool {
	e.S.Struct.EventState.EndTurnBattler++
	e.S.BattleMons[battler].Volatiles.RoostActive = false
	return false
}

func (e *Engine) handleEndTurnSecondEventBlock(_ constants.BattlerID) bool {
	side := e.S.Struct.EventState.BattlerSide
	st := &e.S.SideTimers[side]
	effect := false

	switch constants.SecondEventBlock(e.S.Struct.EventState.EndTurnBlock) {
	case constants.SecondEventBlockReflect:
		if st.ReflectTimer > 0 {
			st.ReflectTimer--
			if st.ReflectTimer == 0 {
				e.S.BattlerAttacker = e.getBattlerSideForMessage(side)
				e.S.SideStatuses[side] &^= constants.SideStatusReflect
				e.S.BattleCommunication[constants.MultistringChooser] = uint8(side)
				e.S.TextBuffs[0] = state.TextBuffValue{Kind: state.TextBuffMove, MoveID: constants.MoveReflect}
				e.BattleScriptExecute(state.Script_BattleScript_SideStatusWoreOff)
				effect = true
			}
		}
		e.S.Struct.EventState.EndTurnBlock++
	case constants.SecondEventBlockLightScreen:
		if st.LightScreenTimer > 0 {
			st.LightScreenTimer--
			if st.LightScreenTimer == 0 {
				e.S.BattlerAttacker = e.getBattlerSideForMessage(side)
				e.S.SideStatuses[side] &^= constants.SideStatusLightScreen
				e.S.BattleCommunication[constants.MultistringChooser] = uint8(side)
				e.S.TextBuffs[0] = state.TextBuffValue{Kind: state.TextBuffMove, MoveID: constants.MoveLightScreen}
				e.BattleScriptExecute(state.Script_BattleScript_SideStatusWoreOff)
				effect = true
			}
		}
		e.S.Struct.EventState.EndTurnBlock++
	case constants.SecondEventBlockSafeguard:
		if st.SafeguardTimer > 0 {
			st.SafeguardTimer--
			if st.SafeguardTimer == 0 {
				e.S.BattlerAttacker = e.getBattlerSideForMessage(side)
				e.S.SideStatuses[side] &^= constants.SideStatusSafeguard
				e.BattleScriptExecute(state.Script_BattleScript_SafeguardEnds)
				effect = true
			}
		}
		e.S.Struct.EventState.EndTurnBlock++
	case constants.SecondEventBlockMist:
		if st.MistTimer > 0 {
			st.MistTimer--
			if st.MistTimer == 0 {
				e.S.BattlerAttacker = e.getBattlerSideForMessage(side)
				e.S.SideStatuses[side] &^= constants.SideStatusMist
				e.S.BattleCommunication[constants.MultistringChooser] = uint8(side)
				e.S.TextBuffs[0] = state.TextBuffValue{Kind: state.TextBuffMove, MoveID: constants.MoveMist}
				e.BattleScriptExecute(state.Script_BattleScript_SideStatusWoreOff)
				effect = true
			}
		}
		e.S.Struct.EventState.EndTurnBlock++
	case constants.SecondEventBlockTailwind:
		if st.TailwindTimer > 0 {
			st.TailwindTimer--
			if st.TailwindTimer == 0 {
				e.S.BattlerAttacker = e.getBattlerSideForMessage(side)
				e.S.SideStatuses[side] &^= constants.SideStatusTailwind
				e.BattleScriptExecute(state.Script_BattleScript_TailwindEnds)
				effect = true
			}
		}
		e.S.Struct.EventState.EndTurnBlock++
	case constants.SecondEventBlockLuckyChant:
		if st.LuckyChantTimer > 0 {
			st.LuckyChantTimer--
			if st.LuckyChantTimer == 0 {
				e.S.BattlerAttacker = e.getBattlerSideForMessage(side)
				e.S.SideStatuses[side] &^= constants.SideStatusLuckyChant
				e.BattleScriptExecute(state.Script_BattleScript_LuckyChantEnds)
				effect = true
			}
		}
		e.S.Struct.EventState.EndTurnBlock++
	case constants.SecondEventBlockRainbow:
		e.S.BattlerAttacker = e.getBattlerSideForMessage(side)
		if st.RainbowTimer > 0 {
			st.RainbowTimer--
			if st.RainbowTimer == 0 {
				e.S.SideStatuses[side] &^= constants.SideStatusRainbow
				e.BattleScriptExecute(state.Script_BattleScript_TheRainbowDisappeared)
				effect = true
			}
		}
		e.S.Struct.EventState.EndTurnBlock++
	case constants.SecondEventBlockSeaOfFire:
		if st.SeaOfFireTimer > 0 {
			st.SeaOfFireTimer--
			if st.SeaOfFireTimer == 0 {
				e.S.SideStatuses[side] &^= constants.SideStatusSeaOfFire
				e.BattleScriptExecute(state.Script_BattleScript_TheSeaOfFireDisappeared)
				effect = true
			}
		}
		e.S.Struct.EventState.EndTurnBlock++
	case constants.SecondEventBlockSwamp:
		e.S.BattlerAttacker = e.getBattlerSideForMessage(side)
		if st.SwampTimer > 0 {
			st.SwampTimer--
			if st.SwampTimer == 0 {
				e.S.SideStatuses[side] &^= constants.SideStatusSwamp
				e.BattleScriptExecute(state.Script_BattleScript_TheSwampDisappeared)
				effect = true
			}
		}
		e.S.Struct.EventState.EndTurnBlock++
	case constants.SecondEventBlockAuroraVeil:
		if st.AuroraVeilTimer > 0 {
			st.AuroraVeilTimer--
			if st.AuroraVeilTimer == 0 {
				e.S.BattlerAttacker = e.getBattlerSideForMessage(side)
				e.S.SideStatuses[side] &^= constants.SideStatusAuroraVeil
				e.S.BattleCommunication[constants.MultistringChooser] = uint8(side)
				e.S.TextBuffs[0] = state.TextBuffValue{Kind: state.TextBuffMove, MoveID: constants.MoveAuroraVeil}
				e.BattleScriptExecute(state.Script_BattleScript_SideStatusWoreOff)
				effect = true
			}
		}
		e.S.Struct.EventState.BattlerSide++
		e.S.Struct.EventState.EndTurnBlock = 0
	}
	return effect
}

func (e *Engine) handleEndTurnTrickRoom() bool {
	e.S.Struct.EventState.EndTurn++
	if e.S.FieldTimers.TrickRoomTimer > 0 {
		e.S.FieldTimers.TrickRoomTimer--
		if e.S.FieldTimers.TrickRoomTimer == 0 {
			e.S.FieldStatuses &^= constants.StatusFieldTrickRoom
			e.BattleScriptExecute(state.Script_BattleScript_TrickRoomEnds)
			return true
		}
	}
	return false
}

func (e *Engine) handleEndTurnGravity() bool {
	e.S.Struct.EventState.EndTurn++
	if e.S.FieldTimers.GravityTimer > 0 {
		e.S.FieldTimers.GravityTimer--
		if e.S.FieldTimers.GravityTimer == 0 {
			e.S.FieldStatuses &^= constants.StatusFieldGravity
			e.BattleScriptExecute(state.Script_BattleScript_GravityEnds)
			return true
		}
	}
	return false
}

func (e *Engine) handleEndTurnWaterSport() bool {
	e.S.Struct.EventState.EndTurn++
	if e.S.FieldTimers.WaterSportTimer > 0 {
		e.S.FieldTimers.WaterSportTimer--
		if e.S.FieldTimers.WaterSportTimer == 0 {
			e.S.FieldStatuses &^= constants.StatusFieldWaterSport
			e.BattleScriptExecute(state.Script_BattleScript_WaterSportEnds)
			return true
		}
	}
	return false
}

func (e *Engine) handleEndTurnMudSport() bool {
	e.S.Struct.EventState.EndTurn++
	if e.S.FieldTimers.MudSportTimer > 0 {
		e.S.FieldTimers.MudSportTimer--
		if e.S.FieldTimers.MudSportTimer == 0 {
			e.S.FieldStatuses &^= constants.StatusFieldMudSport
			e.BattleScriptExecute(state.Script_BattleScript_MudSportEnds)
			return true
		}
	}
	return false
}

func (e *Engine) handleEndTurnWonderRoom() bool {
	e.S.Struct.EventState.EndTurn++
	if e.S.FieldTimers.WonderRoomTimer > 0 {
		e.S.FieldTimers.WonderRoomTimer--
		if e.S.FieldTimers.WonderRoomTimer == 0 {
			e.S.FieldStatuses &^= constants.StatusFieldWonderRoom
			e.BattleScriptExecute(state.Script_BattleScript_WonderRoomEnds)
			return true
		}
	}
	return false
}

func (e *Engine) handleEndTurnMagicRoom() bool {
	e.S.Struct.EventState.EndTurn++
	if e.S.FieldTimers.MagicRoomTimer > 0 {
		e.S.FieldTimers.MagicRoomTimer--
		if e.S.FieldTimers.MagicRoomTimer == 0 {
			e.S.FieldStatuses &^= constants.StatusFieldMagicRoom
			e.BattleScriptExecute(state.Script_BattleScript_MagicRoomEnds)
			return true
		}
	}
	return false
}

func (e *Engine) endTurnTerrain(flag constants.FieldStatus, msg constants.TerrainStringID) bool {
	if e.S.FieldTimers.TerrainTimer > 0 {
		e.S.FieldTimers.TerrainTimer--
		if e.S.FieldTimers.TerrainTimer == 0 {
			e.S.FieldStatuses &^= flag
			for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
				e.S.BattleMons[b].Volatiles.TerrainAbilityDone = false
				if e.GetBattlerAbility(b) == constants.AbilityQuarkDrive && !e.S.BattleMons[b].Volatiles.BoosterEnergyActivated {
					e.S.BattleMons[b].Volatiles.ParadoxBoostedStat = 0
				}
			}
			e.S.BattleCommunication[constants.MultistringChooser] = uint8(msg)
			e.BattleScriptExecute(state.Script_BattleScript_TerrainEnds)
			return true
		}
	}
	return false
}

func (e *Engine) handleEndTurnTerrain() bool {
	e.S.Struct.EventState.EndTurn++
	switch {
	case e.S.FieldStatuses&constants.StatusFieldElectricTerrain != 0:
		return e.endTurnTerrain(constants.StatusFieldElectricTerrain, constants.BMsgTerrainEndElectric)
	case e.S.FieldStatuses&constants.StatusFieldMistyTerrain != 0:
		return e.endTurnTerrain(constants.StatusFieldMistyTerrain, constants.BMsgTerrainEndMisty)
	case e.S.FieldStatuses&constants.StatusFieldGrassyTerrain != 0:
		return e.endTurnTerrain(constants.StatusFieldGrassyTerrain, constants.BMsgTerrainEndGrassy)
	case e.S.FieldStatuses&constants.StatusFieldPsychicTerrain != 0:
		return e.endTurnTerrain(constants.StatusFieldPsychicTerrain, constants.BMsgTerrainEndPsychic)
	}
	return false
}

func (e *Engine) handleEndTurnThirdEventBlock(battler constants.BattlerID) bool {
	if !e.S.IsBattlerAlive(battler) {
		e.S.Struct.EventState.EndTurnBattler++
		return false
	}
	effect := false
	switch constants.ThirdEventBlock(e.S.Struct.EventState.EndTurnBlock) {
	case constants.ThirdEventBlockUproar:
		vol := &e.S.BattleMons[battler].Volatiles
		if vol.UproarTurns > 0 {
			for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
				if e.S.BattleMons[b].Status1&constants.Status1Sleep != 0 && e.GetBattlerAbility(b) != constants.AbilitySoundproof {
					e.S.EffectBattler = b
					e.S.BattleMons[b].Status1 &^= constants.Status1Sleep
					e.S.BattleMons[b].Volatiles.Nightmare = false
					e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgWokeUpUproar)
					e.BattleScriptExecute(state.Script_BattleScript_MonWokeUpInUproar)
					effect = true
					break
				}
			}
			if !effect {
				e.S.BattlerAttacker = battler
				vol.UproarTurns--
				if vol.UnableToUseMove || vol.UproarTurns == 0 {
					vol.UproarTurns = 0
					vol.MultipleTurns = false
					e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgUproarEnds)
				} else {
					vol.MultipleTurns = true
					e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgUproarContinues)
				}
				e.BattleScriptExecute(state.Script_BattleScript_PrintUproarOverTurns)
				effect = true
			}
		}
		e.S.Struct.EventState.EndTurnBlock++

	case constants.ThirdEventBlockAbilities:
		ab := e.GetBattlerAbility(battler)
		switch ab {
		case constants.AbilityTruant, constants.AbilityCudChew, constants.AbilitySlowStart,
			constants.AbilityBadDreams, constants.AbilityBallFetch, constants.AbilityHarvest,
			constants.AbilityMoody, constants.AbilityPickup, constants.AbilitySpeedBoost:
			effect = e.AbilityBattleEffects(state.AbilityEffectEndTurn, battler, ab, constants.MoveNone, true)
		}
		e.S.Struct.EventState.EndTurnBlock++

	case constants.ThirdEventBlockItems:
		he := e.GetBattlerHoldEffect(battler)
		switch he {
		case constants.HoldEffectFlameOrb, constants.HoldEffectStickyBarb, constants.HoldEffectToxicOrb:
			if e.ItemBattleEffects(battler, 0, he, TimingOrbs) != state.ItemNoEffect {
				effect = true
			}
		case constants.HoldEffectWhiteHerb:
			if e.ItemBattleEffects(battler, 0, he, TimingWhiteHerbEndTurn) != state.ItemNoEffect {
				effect = true
			}
		}
		e.S.Struct.EventState.EndTurnBlock = 0
		e.S.Struct.EventState.EndTurnBattler++
	}
	return effect
}

func (e *Engine) handleEndTurnFormChange(battler constants.BattlerID) bool {
	e.S.Struct.EventState.EndTurnBattler++
	ab := e.GetBattlerAbility(battler)
	if e.TryBattleFormChange(battler, constants.FormChangeBattleTurnEnd, ab) ||
		e.TryBattleFormChange(battler, constants.FormChangeBattleHPPercentTurnEnd, ab) {
		e.S.Scripting.Battler = battler
		e.S.Scripting.AbilityOverwrite = ab
		switch ab {
		case constants.AbilityPowerConstruct:
			e.BattleScriptExecute(state.Script_BattleScript_PowerConstruct)
		case constants.AbilityHungerSwitch:
			e.BattleScriptExecute(state.Script_BattleScript_BattlerFormChangeEnd3NoPopup)
		case constants.AbilityZenMode:
			if e.S.BattleMons[battler].Species == constants.SpeciesDarmanitanZen ||
				e.S.BattleMons[battler].Species == constants.SpeciesDarmanitanGalarZen {
				e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgZenModeTriggered)
			} else {
				e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgZenModeEnded)
			}
			e.BattleScriptExecute(state.Script_BattleScript_ZenMode)
		default:
			e.BattleScriptExecute(state.Script_BattleScript_BattlerFormChangeEnd2)
		}
		return true
	}
	return false
}

func (e *Engine) handleEndTurnDynamax(battler constants.BattlerID) bool {
	e.S.Struct.EventState.EndTurnBattler++
	if e.GetActiveGimmick(battler) == state.GimmickDynamax && e.S.Struct.Dynamax.DynamaxTurns[battler] > 0 {
		e.S.Struct.Dynamax.DynamaxTurns[battler]--
		if e.S.Struct.Dynamax.DynamaxTurns[battler] == 0 {
			e.S.Scripting.Battler = battler
			e.UndoDynamax(battler)
			e.BattleScriptExecute(state.Script_BattleScript_DynamaxEnds)
			return true
		}
	}
	return false
}
