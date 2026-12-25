package battle

import (
	"fmt"
	"math/rand"

	"github.com/F4nk1/pokemno/backend/internal/gamedata"
)

func applyMovePrimaryEffect(cat *gamedata.Catalog, field *BattleField, atk, def *Combatant, atkSide, defSide string, mv gamedata.Move, rng *rand.Rand) []Event {
	var out []Event
	switch mv.Effect {
	case "EFFECT_NON_VOLATILE_STATUS":
		if ev := applyMoveEffectToken(field, def, atk, defSide, atkSide, mv.StatusEffect, true, rng); ev != nil {
			out = append(out, *ev)
		} else {
			out = append(out, Event{Kind: "status", Side: defSide, Text: "No tuvo efecto."})
		}
	case "EFFECT_CONFUSE", "EFFECT_SWAGGER", "EFFECT_FLATTER":
		if ev := applyMoveEffectToken(field, def, atk, defSide, atkSide, "MOVE_EFFECT_CONFUSION", true, rng); ev != nil {
			out = append(out, *ev)
		}
		if mv.Effect == "EFFECT_SWAGGER" {
			out = append(out, changeStat(def, defSide, "atk", 2))
		} else if mv.Effect == "EFFECT_FLATTER" {
			out = append(out, changeStat(def, defSide, "spAtk", 1))
		}
	case "EFFECT_LEECH_SEED":
		if hasType(def, "TYPE_GRASS") || def.LeechSeeded {
			out = append(out, Event{Kind: "status", Side: defSide, Text: "No tuvo efecto."})
		} else {
			def.LeechSeeded = true
			out = append(out, Event{Kind: "status", Side: defSide, Text: fmt.Sprintf("¡%s fue infectado con drenadoras!", def.EffectiveName())})
		}
	case "EFFECT_ATTACK_DOWN":
		out = append(out, changeStatWithField(field, def, defSide, "atk", -1, true))
	case "EFFECT_ATTACK_DOWN_2":
		out = append(out, changeStatWithField(field, def, defSide, "atk", -2, true))
	case "EFFECT_DEFENSE_DOWN":
		out = append(out, changeStatWithField(field, def, defSide, "def", -1, true))
	case "EFFECT_DEFENSE_DOWN_2":
		out = append(out, changeStatWithField(field, def, defSide, "def", -2, true))
	case "EFFECT_SPEED_DOWN":
		out = append(out, changeStatWithField(field, def, defSide, "spd", -1, true))
	case "EFFECT_SPEED_DOWN_2":
		out = append(out, changeStatWithField(field, def, defSide, "spd", -2, true))
	case "EFFECT_SPECIAL_ATTACK_DOWN":
		out = append(out, changeStatWithField(field, def, defSide, "spAtk", -1, true))
	case "EFFECT_SPECIAL_ATTACK_DOWN_2":
		out = append(out, changeStatWithField(field, def, defSide, "spAtk", -2, true))
	case "EFFECT_SPECIAL_DEFENSE_DOWN":
		out = append(out, changeStatWithField(field, def, defSide, "spDef", -1, true))
	case "EFFECT_SPECIAL_DEFENSE_DOWN_2":
		out = append(out, changeStatWithField(field, def, defSide, "spDef", -2, true))
	case "EFFECT_ACCURACY_DOWN":
		out = append(out, changeStatWithField(field, def, defSide, "acc", -1, true))
	case "EFFECT_EVASION_UP":
		out = append(out, changeStat(atk, atkSide, "eva", 1))
	case "EFFECT_EVASION_UP_2":
		out = append(out, changeStat(atk, atkSide, "eva", 2))
	case "EFFECT_ATTACK_UP":
		out = append(out, changeStat(atk, atkSide, "atk", 1))
	case "EFFECT_DEFENSE_UP", "EFFECT_DEFENSE_CURL":
		out = append(out, changeStat(atk, atkSide, "def", 1))
	case "EFFECT_SPEED_UP":
		out = append(out, changeStat(atk, atkSide, "spd", 1))
	case "EFFECT_SPECIAL_ATTACK_UP":
		out = append(out, changeStat(atk, atkSide, "spAtk", 1))
	case "EFFECT_SPECIAL_DEFENSE_UP":
		out = append(out, changeStat(atk, atkSide, "spDef", 1))
	case "EFFECT_ATTACK_UP_2":
		out = append(out, changeStat(atk, atkSide, "atk", 2))
	case "EFFECT_DEFENSE_UP_2":
		out = append(out, changeStat(atk, atkSide, "def", 2))
	case "EFFECT_SPEED_UP_2":
		out = append(out, changeStat(atk, atkSide, "spd", 2))
	case "EFFECT_SPECIAL_ATTACK_UP_2":
		out = append(out, changeStat(atk, atkSide, "spAtk", 2))
	case "EFFECT_SPECIAL_DEFENSE_UP_2":
		out = append(out, changeStat(atk, atkSide, "spDef", 2))
	case "EFFECT_BULK_UP":
		out = append(out, changeStat(atk, atkSide, "atk", 1), changeStat(atk, atkSide, "def", 1))
	case "EFFECT_CALM_MIND":
		out = append(out, changeStat(atk, atkSide, "spAtk", 1), changeStat(atk, atkSide, "spDef", 1))
	case "EFFECT_DRAGON_DANCE":
		out = append(out, changeStat(atk, atkSide, "atk", 1), changeStat(atk, atkSide, "spd", 1))
	case "EFFECT_GROWTH", "EFFECT_ATTACK_SPATK_UP":
		out = append(out, changeStat(atk, atkSide, "atk", 1), changeStat(atk, atkSide, "spAtk", 1))
	case "EFFECT_COSMIC_POWER":
		out = append(out, changeStat(atk, atkSide, "def", 1), changeStat(atk, atkSide, "spDef", 1))
	case "EFFECT_QUIVER_DANCE":
		out = append(out, changeStat(atk, atkSide, "spAtk", 1), changeStat(atk, atkSide, "spDef", 1), changeStat(atk, atkSide, "spd", 1))
	case "EFFECT_SHELL_SMASH":
		out = append(out, changeStat(atk, atkSide, "def", -1), changeStat(atk, atkSide, "spDef", -1), changeStat(atk, atkSide, "atk", 2), changeStat(atk, atkSide, "spAtk", 2), changeStat(atk, atkSide, "spd", 2))
	case "EFFECT_RESTORE_HP", "EFFECT_SOFTBOILED", "EFFECT_MORNING_SUN", "EFFECT_SYNTHESIS", "EFFECT_MOONLIGHT", "EFFECT_ROOST":
		if atk.HP >= atk.MaxHP {
			out = append(out, Event{Kind: "heal", Side: atkSide, HPAfter: atk.HP, Text: fmt.Sprintf("¡%s ya tiene todos sus PS!", atk.EffectiveName())})
		} else {
			atk.HP = min(atk.MaxHP, atk.HP+max(1, atk.MaxHP/2))
			out = append(out, Event{Kind: "heal", Side: atkSide, HPAfter: atk.HP, Text: fmt.Sprintf("¡%s recuperó PS!", atk.EffectiveName())})
		}
	case "EFFECT_REST":
		atk.HP = atk.MaxHP
		atk.Status = "slp"
		atk.SleepTurns = 2
		out = append(out, Event{Kind: "heal", Side: atkSide, HPAfter: atk.HP, Text: fmt.Sprintf("¡%s se durmió y recuperó todos sus PS!", atk.EffectiveName())})
	default:
		if mv.StatusEffect != "" {
			if ev := applyMoveEffectToken(field, def, atk, defSide, atkSide, mv.StatusEffect, true, rng); ev != nil {
				out = append(out, *ev)
			}
		} else if mv.AdditionalEffect != "" {
			tgt, tSide := def, defSide
			fromOpp := true
			if mv.AdditionalSelf {
				tgt, tSide = atk, atkSide
				fromOpp = false
			}
			if ev := applyMoveEffectToken(field, tgt, atk, tSide, atkSide, mv.AdditionalEffect, fromOpp, rng); ev != nil {
				out = append(out, *ev)
			}
		}
		_ = cat
	}
	return out
}

func resolvePostHitEffects(cat *gamedata.Catalog, field *BattleField, atk, def *Combatant, atkSide, defSide string, mv gamedata.Move, totalDmg int, rng *rand.Rand) []Event {
	var events []Event

	if mv.Effect == "EFFECT_KNOCK_OFF" && CanKnockOffItem(cat, def) {
		itName := def.HeldItemID
		if cat != nil {
			if it, ok := cat.Items[def.HeldItemID]; ok && it.Name != "" {
				itName = it.Name
			}
		}
		def.HeldItemID = ""
		def.LockedMoveID = ""
		events = append(events, Event{Kind: "status", Side: defSide, Text: fmt.Sprintf("¡%s dejó caer su %s!", def.EffectiveName(), itName)})
	}
	if mv.Effect == "EFFECT_RAPID_SPIN" && atk.HP > 0 {
		if sc := field.Side(atkSide); sc != nil {
			sc.StealthRock, sc.Spikes, sc.ToxicSpikes, sc.StickyWeb = false, 0, 0, false
		}
		atk.LeechSeeded = false
		events = append(events, changeStat(atk, atkSide, "spd", 1))
	}

	if mv.MakesContact && totalDmg > 0 && atk.HP > 0 {
		defAb := def.EffectiveAbility()
		if defAb == "ABILITY_ROUGH_SKIN" || defAb == "ABILITY_IRON_BARBS" {
			chip := max(1, atk.MaxHP/8)
			atk.HP = max(0, atk.HP-chip)
			events = append(events, Event{Kind: "damage", Side: atkSide, HPAfter: atk.HP, Text: fmt.Sprintf("¡%s se hirió con %s de %s!", atk.EffectiveName(), cat.AbilityName(defAb), def.EffectiveName())})
		}
		if atk.HP > 0 && cat != nil && def.HeldItemID != "" {
			if it, ok := cat.Items[def.HeldItemID]; ok && it.HoldEffect == "HOLD_EFFECT_ROCKY_HELMET" {
				chip := max(1, atk.MaxHP/6)
				atk.HP = max(0, atk.HP-chip)
				events = append(events, Event{Kind: "damage", Side: atkSide, HPAfter: atk.HP, Text: fmt.Sprintf("¡%s se dañó con el Casco Dentado!", atk.EffectiveName())})
			}
		}
		if atk.HP > 0 && def.HP > 0 {
			switch defAb {
			case "ABILITY_STATIC":
				if rng.Intn(100) < 30 {
					if ev := applyMoveEffectToken(field, atk, def, atkSide, defSide, "MOVE_EFFECT_PARALYSIS", true, rng); ev != nil {
						events = append(events, *ev)
					}
				}
			case "ABILITY_FLAME_BODY":
				if rng.Intn(100) < 30 {
					if ev := applyMoveEffectToken(field, atk, def, atkSide, defSide, "MOVE_EFFECT_BURN", true, rng); ev != nil {
						events = append(events, *ev)
					}
				}
			case "ABILITY_POISON_POINT":
				if rng.Intn(100) < 30 {
					if ev := applyMoveEffectToken(field, atk, def, atkSide, defSide, "MOVE_EFFECT_POISON", true, rng); ev != nil {
						events = append(events, *ev)
					}
				}
			}
		}
	}

	if mv.Effect == "EFFECT_EXPLOSION" {
		atk.HP = 0
		events = append(events, Event{Kind: "damage", Side: atkSide, HPAfter: 0, Text: fmt.Sprintf("¡%s se debilitó por la explosión!", atk.EffectiveName())})
	}
	if mv.Effect == "EFFECT_ABSORB" && totalDmg > 0 && atk.HP > 0 && atk.HP < atk.MaxHP {
		pct := mv.AbsorbPct
		if pct <= 0 {
			pct = 50
		}
		heal := max(1, (totalDmg*pct)/100)
		atk.HP = min(atk.MaxHP, atk.HP+heal)
		events = append(events, Event{Kind: "heal", Side: atkSide, HPAfter: atk.HP, Text: fmt.Sprintf("¡%s absorbió energía!", atk.EffectiveName())})
	}
	if mv.Effect == "EFFECT_STRUGGLE" && atk.HP > 0 {
		recoil := max(1, atk.MaxHP/4)
		atk.HP = max(0, atk.HP-recoil)
		events = append(events, Event{Kind: "damage", Side: atkSide, HPAfter: atk.HP, Text: fmt.Sprintf("¡%s se dañó por el retroceso!", atk.EffectiveName())})
	} else if (mv.Effect == "EFFECT_RECOIL" || mv.RecoilPct > 0) && totalDmg > 0 && atk.HP > 0 && atk.EffectiveAbility() != "ABILITY_ROCK_HEAD" {
		pct := mv.RecoilPct
		if pct <= 0 {
			pct = 25
		}
		recoil := max(1, (totalDmg*pct)/100)
		atk.HP = max(0, atk.HP-recoil)
		events = append(events, Event{Kind: "damage", Side: atkSide, HPAfter: atk.HP, Text: fmt.Sprintf("¡%s también se hirió por el retroceso!", atk.EffectiveName())})
	}
	if cat != nil && atk.HP > 0 && totalDmg > 0 && atk.HeldItemID != "" {
		if it, ok := cat.Items[atk.HeldItemID]; ok && it.HoldEffect == "HOLD_EFFECT_LIFE_ORB" {
			orbDmg := max(1, atk.MaxHP/10)
			atk.HP = max(0, atk.HP-orbDmg)
			events = append(events, Event{Kind: "damage", Side: atkSide, HPAfter: atk.HP, Text: fmt.Sprintf("¡%s perdió PS por la Vidasfera!", atk.EffectiveName())})
		}
	}

	if mv.AdditionalEffect != "" && mv.AdditionalChance > 0 && rng.Intn(100) < mv.AdditionalChance {
		if mv.AdditionalSelf {
			if atk.HP > 0 {
				if ev := applyMoveEffectToken(field, atk, def, atkSide, defSide, mv.AdditionalEffect, false, rng); ev != nil {
					events = append(events, *ev)
				}
			}
		} else if def.HP > 0 {
			if ev := applyMoveEffectToken(field, def, atk, defSide, atkSide, mv.AdditionalEffect, true, rng); ev != nil {
				events = append(events, *ev)
			}
		}
	}
	return events
}

func applyMoveEffectToken(field *BattleField, target, self *Combatant, tSide, sSide, token string, fromOpponent bool, rng *rand.Rand) *Event {
	switch token {
	case "MOVE_EFFECT_BURN":
		if target.Status != "none" || hasType(target, "TYPE_FIRE") {
			return nil
		}
		target.Status = "brn"
		return &Event{Kind: "status", Side: tSide, Text: fmt.Sprintf("¡%s se ha quemado!", target.EffectiveName())}
	case "MOVE_EFFECT_PARALYSIS":
		if target.Status != "none" || hasType(target, "TYPE_ELECTRIC") {
			return nil
		}
		target.Status = "par"
		return &Event{Kind: "status", Side: tSide, Text: fmt.Sprintf("¡%s está paralizado!", target.EffectiveName())}
	case "MOVE_EFFECT_POISON":
		if target.Status != "none" || hasType(target, "TYPE_POISON") || hasType(target, "TYPE_STEEL") {
			return nil
		}
		target.Status = "psn"
		return &Event{Kind: "status", Side: tSide, Text: fmt.Sprintf("¡%s fue envenenado!", target.EffectiveName())}
	case "MOVE_EFFECT_TOXIC":
		if target.Status != "none" || hasType(target, "TYPE_POISON") || hasType(target, "TYPE_STEEL") {
			return nil
		}
		target.Status = "tox"
		target.ToxicTurns = 1
		return &Event{Kind: "status", Side: tSide, Text: fmt.Sprintf("¡%s fue gravemente envenenado!", target.EffectiveName())}
	case "MOVE_EFFECT_FREEZE":
		if target.Status != "none" || hasType(target, "TYPE_ICE") {
			return nil
		}
		target.Status = "frz"
		return &Event{Kind: "status", Side: tSide, Text: fmt.Sprintf("¡%s se ha congelado!", target.EffectiveName())}
	case "MOVE_EFFECT_SLEEP":
		if target.Status != "none" || target.EffectiveAbility() == "ABILITY_INSOMNIA" || target.EffectiveAbility() == "ABILITY_VITAL_SPIRIT" {
			return nil
		}
		target.Status = "slp"
		target.SleepTurns = 1 + rng.Intn(3)
		return &Event{Kind: "status", Side: tSide, Text: fmt.Sprintf("¡%s se ha quedado dormido!", target.EffectiveName())}
	case "MOVE_EFFECT_FLINCH":
		if target.EffectiveAbility() == "ABILITY_INNER_FOCUS" {
			return nil
		}
		target.Flinched = true
		return nil
	case "MOVE_EFFECT_CONFUSION":
		if target.ConfusionTurns > 0 || target.EffectiveAbility() == "ABILITY_OWN_TEMPO" {
			return nil
		}
		target.ConfusionTurns = 2 + rng.Intn(3)
		return &Event{Kind: "status", Side: tSide, Text: fmt.Sprintf("¡%s se confundió!", target.EffectiveName())}
	case "MOVE_EFFECT_ATK_MINUS_1":
		ev := changeStatWithField(field, target, tSide, "atk", -1, fromOpponent)
		return &ev
	case "MOVE_EFFECT_ATK_MINUS_2":
		ev := changeStatWithField(field, target, tSide, "atk", -2, fromOpponent)
		return &ev
	case "MOVE_EFFECT_DEF_MINUS_1":
		ev := changeStatWithField(field, target, tSide, "def", -1, fromOpponent)
		return &ev
	case "MOVE_EFFECT_DEF_MINUS_2":
		ev := changeStatWithField(field, target, tSide, "def", -2, fromOpponent)
		return &ev
	case "MOVE_EFFECT_SPD_MINUS_1":
		ev := changeStatWithField(field, target, tSide, "spd", -1, fromOpponent)
		return &ev
	case "MOVE_EFFECT_SP_ATK_MINUS_1":
		ev := changeStatWithField(field, target, tSide, "spAtk", -1, fromOpponent)
		return &ev
	case "MOVE_EFFECT_SP_DEF_MINUS_1":
		ev := changeStatWithField(field, target, tSide, "spDef", -1, fromOpponent)
		return &ev
	case "MOVE_EFFECT_ACC_MINUS_1":
		ev := changeStatWithField(field, target, tSide, "acc", -1, fromOpponent)
		return &ev
	case "MOVE_EFFECT_ATK_PLUS_1":
		ev := changeStat(self, sSide, "atk", 1)
		return &ev
	case "MOVE_EFFECT_DEF_PLUS_1":
		ev := changeStat(self, sSide, "def", 1)
		return &ev
	case "MOVE_EFFECT_SPD_PLUS_1":
		ev := changeStat(self, sSide, "spd", 1)
		return &ev
	case "MOVE_EFFECT_SP_ATK_PLUS_1":
		ev := changeStat(self, sSide, "spAtk", 1)
		return &ev
	}
	return nil
}

func changeStatWithField(field *BattleField, c *Combatant, side, stat string, delta int, fromOpponent bool) Event {
	if fromOpponent && delta < 0 && field != nil {
		if sc := field.Side(side); sc != nil && sc.MistTurns > 0 {
			return Event{Kind: "stat", Side: side, Text: fmt.Sprintf("¡La Neblina protegió las estadísticas de %s!", c.EffectiveName())}
		}
	}
	return changeStat(c, side, stat, delta)
}

func changeStat(c *Combatant, side, stat string, delta int) Event {
	label := ""
	switch stat {
	case "atk":
		c.Stages.Atk += delta
		label = "el Ataque"
	case "def":
		c.Stages.Def += delta
		label = "la Defensa"
	case "spAtk":
		c.Stages.SpAtk += delta
		label = "el Ataque Especial"
	case "spDef":
		c.Stages.SpDef += delta
		label = "la Defensa Especial"
	case "spd":
		c.Stages.Spd += delta
		label = "la Velocidad"
	case "acc":
		c.Stages.Acc += delta
		label = "la Precisión"
	case "eva":
		c.Stages.Eva += delta
		label = "la Evasión"
	}
	c.Stages.ClampAll()
	verb := "bajó"
	if delta >= 2 {
		verb = "subió mucho"
	} else if delta > 0 {
		verb = "subió"
	} else if delta <= -2 {
		verb = "bajó mucho"
	}
	return Event{Kind: "stat", Side: side, Text: fmt.Sprintf("¡%s de %s %s!", capitalizeUTF8(label), c.EffectiveName(), verb)}
}
