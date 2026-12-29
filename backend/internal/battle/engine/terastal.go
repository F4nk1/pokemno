// PBH Ref: include/battle_terastal.h, src/battle_terastal.c
// Nota de portado: los blends de paleta RGB GBA (ApplyBattlerVisualsForTeraAnim, GetTeraTypeRGB) pertenecen al cliente y se omiten.
package engine

import (
	"github.com/F4nk1/pokemno/backend/internal/battle/state"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/mathutil"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
)

// ActivateTera activa Teracristalización, descarga el Orbe Teracristal si aplica y despacha el script correspondiente
// (PBH: ActivateTera en src/battle_terastal.c:19-42).
func (e *Engine) ActivateTera(battler constants.BattlerID) {
	s := e.S
	e.SetActiveGimmick(battler, state.GimmickTera)
	e.SetGimmickAsActivated(battler, state.GimmickTera)

	if s.BattleCfg.FlagTeraOrbCharged != 0 &&
		(s.BattleCfg.FlagTeraOrbNoCost == 0 || !e.worldFlagGet(s.BattleCfg.FlagTeraOrbNoCost)) &&
		s.IsOnPlayerSide(battler) &&
		!(s.IsDoubleBattle() && !e.IsPartnerMonFromSameTrainer(battler)) {
		e.worldFlagClear(s.BattleCfg.FlagTeraOrbCharged)
	}

	s.TextBuffs[0] = state.TextBuffValue{
		Kind:   state.TextBuffType,
		TypeID: e.GetBattlerTeraType(battler),
	}
	s.EmitEvent(state.BattleEvent{
		Kind:    state.EventGimmickActivate,
		Battler: battler,
		Gimmick: state.GimmickTera,
		Value:   int32(e.GetBattlerTeraType(battler)),
	})

	atk := s.BattlerAttacker
	if e.TryBattleFormChange(atk, constants.FormChangeBattleTerastallization, e.GetBattlerAbility(atk)) {
		e.BattleScriptPushCursorAndCallback(state.ScriptTeraFormChange)
	} else if s.Struct.Illusion[atk].State == state.IllusionOn &&
		entity.DoesSpeciesHaveFormChangeMethod(s.Snap, e.GetIllusionMonSpecies(atk), constants.FormChangeBattleTerastallization) {
		e.BattleScriptPushCursorAndCallback(state.ScriptIllusionOffAndTerastallization)
	} else {
		e.BattleScriptPushCursorAndCallback(state.ScriptTerastallization)
	}
}

// CanTerastallize comprueba si battler cumple todas las condiciones para Teracristalizar
// (PBH: CanTerastallize en src/battle_terastal.c:60-106).
func (e *Engine) CanTerastallize(battler constants.BattlerID) bool {
	s := e.S
	holdEffect := e.GetBattlerHoldEffectIgnoreNegation(battler)

	if s.BattleMons[battler].Volatiles.Transformed &&
		entity.GetBaseSpeciesID(s.Snap, s.BattleMons[battler].Species) == constants.SpeciesTerapagos {
		return false
	}
	if (s.BattleTypeFlags&constants.BattleTypeFirstBattle) != 0 && !s.IsOnPlayerSide(battler) {
		return false
	}

	if !e.BypassPlayerBagChecks && s.IsOnPlayerSide(battler) {
		if s.PlayerBag == nil || !s.PlayerBag.CheckHasItem(constants.ItemTeraOrb, 1, s.BagCtx) {
			return false
		}
		if !e.worldFlagGet(s.BattleCfg.FlagTeraOrbNoCost) && !e.worldFlagGet(s.BattleCfg.FlagTeraOrbCharged) {
			return false
		}
	}

	if e.HasTrainerUsedGimmick(battler, state.GimmickTera) {
		return false
	}
	if !e.ShouldTrainerBattlerUseGimmick(battler, state.GimmickTera) {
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

// GetBattlerTeraType devuelve el Teratipo del Pokémon de equipo asociado a battler (PBH: GetBattlerTeraType).
func (e *Engine) GetBattlerTeraType(battler constants.BattlerID) constants.Type {
	mon := e.S.GetBattlerMon(battler)
	if mon == nil {
		return constants.TypeNone
	}
	return mon.Box.TeraType
}

// ExpendTypeStellarBoost marca como consumido el potenciamiento Astral para type en el bando de battler
// (salvo Terapagos Forma Astral; PBH: ExpendTypeStellarBoost en src/battle_terastal.c:115-119).
func (e *Engine) ExpendTypeStellarBoost(battler constants.BattlerID, t constants.Type) {
	if t < 32 && e.S.BattleMons[battler].Species != constants.SpeciesTerapagosStellar {
		e.S.Struct.StellarBoostFlags[e.S.GetBattlerSide(battler)] |= 1 << t
	}
}

// IsTypeStellarBoosted devuelve true si el tipo aún conserva el impulso Astral (PBH: IsTypeStellarBoosted).
func (e *Engine) IsTypeStellarBoosted(battler constants.BattlerID, t constants.Type) bool {
	if t < 32 {
		return (e.S.Struct.StellarBoostFlags[e.S.GetBattlerSide(battler)] & (1 << t)) == 0
	}
	return false
}

// GetTeraMultiplier devuelve el multiplicador STAB UQ4.12 de Teracristalización
// replicando exactamente GetTeraMultiplier en src/battle_terastal.c:132-182.
func (e *Engine) GetTeraMultiplier(ctx *state.BattleContext) mathutil.UQ4_12 {
	teraType := e.GetBattlerTeraType(ctx.BattlerAtk)
	if e.GetActiveGimmick(ctx.BattlerAtk) != state.GimmickTera {
		return mathutil.UQ4_12One
	}

	baseTypes := e.GetBattlerTypes(ctx.BattlerAtk, true)
	isBaseType := state.HasAnyType(baseTypes, ctx.MoveType)

	if teraType == constants.TypeStellar {
		shouldBoost := e.IsTypeStellarBoosted(ctx.BattlerAtk, ctx.MoveType)
		if isBaseType {
			if shouldBoost {
				return mathutil.ToUQ4_12(2.0)
			}
			return mathutil.ToUQ4_12(1.5)
		}
		if shouldBoost {
			return mathutil.ToUQ4_12(1.2)
		}
		return mathutil.UQ4_12One
	}

	if ctx.MoveType == teraType && isBaseType {
		if ctx.AbilityAtk == constants.AbilityAdaptability {
			return mathutil.ToUQ4_12(2.25)
		}
		return mathutil.ToUQ4_12(2.0)
	}
	if ctx.MoveType == teraType && !isBaseType {
		if ctx.AbilityAtk == constants.AbilityAdaptability {
			return mathutil.ToUQ4_12(2.0)
		}
		return mathutil.ToUQ4_12(1.5)
	}
	if ctx.MoveType != teraType && isBaseType {
		return mathutil.ToUQ4_12(1.5)
	}
	return mathutil.UQ4_12One
}
