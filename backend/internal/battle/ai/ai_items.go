// PBH Ref: src/battle_ai_items.c, include/battle_ai_items.h
package ai

import (
	"github.com/F4nk1/pokemno/backend/internal/battle/engine"
	"github.com/F4nk1/pokemno/backend/internal/battle/state"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
)

// ShouldUseItem evalúa los objetos del entrenador en BattleHistory.TrainerItems y devuelve
// (item, partyIndex, true) si la IA decide usar un objeto este turno (consumiéndolo del historial)
// (PBH: ShouldUseItem en src/battle_ai_items.c:28-193).
func ShouldUseItem(eng *engine.Engine, battler constants.BattlerID) (constants.Item, uint8, bool) {
	s := eng.S
	if IsAIVsAIBattle(s) {
		return constants.ItemNone, constants.PartySize, false
	}
	if (s.BattleTypeFlags&constants.BattleTypeIngamePartner != 0 && s.GetBattlerPosition(battler) == constants.BPositionPlayerRight) ||
		s.BattleMons[battler].Volatiles.SemiInvulnerable == constants.StateSkyDrop ||
		s.BattleMons[battler].Volatiles.Embargo {
		return constants.ItemNone, constants.PartySize, false
	}
	if AIExpectsToFaintPlayer(eng, battler) {
		return constants.ItemNone, constants.PartySize, false
	}

	s.Struct.ItemPartyIndex[battler] = constants.PartySize

	for idx := 0; idx < len(s.History.TrainerItems); idx++ {
		item := s.History.TrainerItems[idx]
		if item == constants.ItemNone || s.Snap == nil {
			continue
		}
		info, ok := s.Snap.Items[item]
		if !ok {
			continue
		}
		shouldUse := false
		switch constants.EffectItem(info.BattleUsage) {
		case constants.EffectItemHealAndCureStatus, constants.EffectItemRestoreHP:
			healAmt := GetHPHealAmount(s, info.HoldEffectParam, s.GetBattlerMon(battler))
			if healAmt == 0 {
				healAmt = defaultHealAmountForItem(item, s.GetBattlerMon(battler))
			}
			shouldUse = AIShouldHeal(eng, battler, healAmt)
		case constants.EffectItemCureStatus:
			if itemCanCureBattlerStatus(s, battler, item) {
				shouldUse = ShouldCureStatusWithItem(s, battler, &s.AILogic)
			}
		case constants.EffectItemIncreaseStat:
			if s.Struct.BattlerState[battler].IsFirstTurn != 0 || !AIOpponentCanFaintAIWithMod(eng, battler, 0) {
				if IsAIFlagPresent(s, battler, constants.AIFlagForceSetupFirstTurn) {
					shouldUse = true
					break
				}
				sc := xItemStatChange(s, item)
				if s.IsBattlerAlive(leftFoe(battler)) && IncreaseStatUpScore(eng, battler, leftFoe(battler), sc) > NoIncrease {
					shouldUse = true
				}
				if s.IsDoubleBattle() && s.IsBattlerAlive(rightFoe(battler)) && IncreaseStatUpScore(eng, battler, rightFoe(battler), sc) > NoIncrease {
					shouldUse = true
				}
			}
		case constants.EffectItemIncreaseAllStats:
			if s.AILogic.Abilities[battler] == constants.AbilityContrary {
				break
			}
			if s.Struct.BattlerState[battler].IsFirstTurn != 0 || !AIOpponentCanFaintAIWithMod(eng, battler, 0) {
				if IsAIFlagPresent(s, battler, constants.AIFlagForceSetupFirstTurn) {
					shouldUse = true
					break
				}
				okLeft := !s.IsBattlerAlive(leftFoe(battler)) || ShouldRaiseAnyStat(eng, battler, leftFoe(battler))
				okRight := !s.IsDoubleBattle() || !s.IsBattlerAlive(rightFoe(battler)) || ShouldRaiseAnyStat(eng, battler, rightFoe(battler))
				if okLeft && okRight {
					shouldUse = true
				}
			}
		case constants.EffectItemSetFocusEnergy:
			if s.Struct.BattlerState[battler].IsFirstTurn != 0 &&
				!s.BattleMons[battler].Volatiles.DragonCheer &&
				!s.BattleMons[battler].Volatiles.FocusEnergy &&
				!AIOpponentCanFaintAIWithMod(eng, battler, 0) {
				if IsAIFlagPresent(s, battler, constants.AIFlagForceSetupFirstTurn) ||
					s.AILogic.Abilities[battler] == constants.AbilitySuperLuck ||
					s.AILogic.Abilities[battler] == constants.AbilitySniper ||
					s.AILogic.HoldEffects[battler] == constants.HoldEffectScopeLens ||
					HasMoveWithFlag(s, battler, func(m constants.Move) bool { return s.Snap.GetMoveInfo(m).CriticalHitStage > 0 }) {
					shouldUse = true
				}
			}
		case constants.EffectItemSetMist:
			side := s.GetBattlerSide(battler)
			if s.Struct.BattlerState[battler].IsFirstTurn != 0 && s.SideStatuses[side]&constants.SideStatusMist == 0 {
				shouldUse = true
			}
		case constants.EffectItemRevive:
			faintedIdx := GetFirstFaintedPartyIndex(s, battler)
			s.Struct.ItemPartyIndex[battler] = faintedIdx
			if faintedIdx < constants.PartySize {
				shouldUse = true
			}
		case constants.EffectItemUsePokeFlute:
			if s.BattleMons[battler].Status1&constants.Status1Sleep != 0 {
				shouldUse = true
			}
		default:
			continue
		}

		if shouldUse {
			partyIdx := s.Struct.ItemPartyIndex[battler]
			if partyIdx >= constants.PartySize {
				partyIdx = uint8(s.BattlerPartyIndexes[battler])
				s.Struct.ItemPartyIndex[battler] = partyIdx
			}
			s.Struct.ChosenItem[battler] = item
			s.History.TrainerItems[idx] = constants.ItemNone
			return item, partyIdx, true
		}
	}
	return constants.ItemNone, constants.PartySize, false
}

// AIShouldHeal determina si conviene curar healAmount PS a battler (PBH: AI_ShouldHeal en src/battle_ai_items.c:195-240).
func AIShouldHeal(eng *engine.Engine, battler constants.BattlerID, healAmount uint32) bool {
	s := eng.S
	bm := &s.BattleMons[battler]
	shouldHeal := false
	if uint32(bm.HP) < uint32(bm.MaxHP)/4 || bm.HP == 0 ||
		(healAmount != 0 && uint32(bm.MaxHP-bm.HP) > healAmount) {
		shouldHeal = !AIOpponentCanFaintAIWithMod(eng, battler, healAmount)
	}

	var maxDmg uint32
	for b := constants.BattlerID(0); uint8(b) < s.BattlersCount; b++ {
		if !s.IsBattlerAlly(battler, b) && s.IsBattlerAlive(b) {
			if d := GetBestDmgFromBattler(s, b, battler, AIDefending); d > maxDmg {
				maxDmg = d
			}
		}
	}

	canDieNow := AIOpponentCanFaintAIWithMod(eng, battler, 0)
	canDieAfterHeal := AIOpponentCanFaintAIWithMod(eng, battler, healAmount)
	if canDieNow && !canDieAfterHeal && healAmount > 2*maxDmg {
		return true
	}
	if canDieNow && !canDieAfterHeal && CountUsablePartyMons(s, battler) == 0 {
		return true
	}
	return shouldHeal
}

// GetHPHealAmount traduce los códigos ITEM6_HEAL_HP_* a PS restaurados (PBH: GetHPHealAmount).
func GetHPHealAmount(s *state.BattleState, param uint8, mon *entity.Pokemon) uint32 {
	if mon == nil {
		return uint32(param)
	}
	switch param {
	case constants.Item6HealHPFull:
		if mon.MaxHP > mon.HP {
			return uint32(mon.MaxHP - mon.HP)
		}
		return 0
	case constants.Item6HealHPHalf:
		return max(1, uint32(mon.MaxHP)/2)
	case constants.Item6HealHPLvlUp:
		return uint32(s.Scripting.LevelUpHP)
	case constants.Item6HealHPQuarter:
		return max(1, uint32(mon.MaxHP)/4)
	default:
		return uint32(param)
	}
}

func defaultHealAmountForItem(item constants.Item, mon *entity.Pokemon) uint32 {
	if mon == nil {
		return 20
	}
	switch item {
	case constants.ItemFullRestore, constants.ItemMaxPotion:
		if mon.MaxHP > mon.HP {
			return uint32(mon.MaxHP - mon.HP)
		}
		return 0
	case constants.ItemHyperPotion:
		return 120
	case constants.ItemSuperPotion:
		return 60
	case constants.ItemPotion:
		return 20
	default:
		return 20
	}
}

func itemCanCureBattlerStatus(s *state.BattleState, battler constants.BattlerID, item constants.Item) bool {
	st := s.BattleMons[battler].Status1
	conf := s.BattleMons[battler].Volatiles.ConfusionTurns > 0
	switch item {
	case constants.ItemFullHeal, constants.ItemLavaCookie, constants.ItemOldGateau,
		constants.ItemCasteliacone, constants.ItemLumioseGalette, constants.ItemShalourSable,
		constants.ItemBigMalasada, constants.ItemPewterCrunchies, constants.ItemRageCandyBar,
		constants.ItemHealPowder:
		return st != 0 || conf
	case constants.ItemAntidote:
		return st&constants.Status1PsnAny != 0
	case constants.ItemBurnHeal:
		return st&constants.Status1Burn != 0
	case constants.ItemIceHeal:
		return st&constants.Status1IcyAny != 0
	case constants.ItemAwakening:
		return st&constants.Status1Sleep != 0
	case constants.ItemParalyzeHeal:
		return st&constants.Status1Paralysis != 0
	default:
		return st != 0
	}
}

func xItemStatChange(s *state.BattleState, item constants.Item) StatChange {
	base := StatChangeAtk
	if s.BattleCfg.XItemsBuff >= constants.Gen7 {
		base = StatChangeAtk2
	}
	switch item {
	case constants.ItemXAttack:
		return base
	case constants.ItemXDefense:
		return base + 1
	case constants.ItemXSpeed:
		return base + 2
	case constants.ItemXSpAtk:
		return base + 3
	case constants.ItemXSpDef:
		return base + 4
	case constants.ItemXAccuracy:
		return StatChangeAcc
	default:
		return base
	}
}
