package battle

import (
	"fmt"
	"math/rand"

	"github.com/F4nk1/pokemno/backend/source/gamedata"
)

func applyMovePrimaryEffect(cat *gamedata.Catalog, atk, def *Combatant, atkSide, defSide string, mv gamedata.Move, rng *rand.Rand) []Event {
	var out []Event
	switch mv.Effect {
	case "EFFECT_NON_VOLATILE_STATUS":
		if ev := applyMoveEffectToken(def, atk, defSide, atkSide, mv.StatusEffect, rng); ev != nil {
			out = append(out, *ev)
		} else {
			out = append(out, Event{Kind: "status", Side: defSide, Text: "No tuvo efecto."})
		}
	case "EFFECT_CONFUSE", "EFFECT_SWAGGER", "EFFECT_FLATTER":
		if ev := applyMoveEffectToken(def, atk, defSide, atkSide, "MOVE_EFFECT_CONFUSION", rng); ev != nil {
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
		out = append(out, changeStat(def, defSide, "atk", -1))
	case "EFFECT_ATTACK_DOWN_2":
		out = append(out, changeStat(def, defSide, "atk", -2))
	case "EFFECT_DEFENSE_DOWN":
		out = append(out, changeStat(def, defSide, "def", -1))
	case "EFFECT_DEFENSE_DOWN_2":
		out = append(out, changeStat(def, defSide, "def", -2))
	case "EFFECT_SPEED_DOWN":
		out = append(out, changeStat(def, defSide, "spd", -1))
	case "EFFECT_SPEED_DOWN_2":
		out = append(out, changeStat(def, defSide, "spd", -2))
	case "EFFECT_SPECIAL_ATTACK_DOWN":
		out = append(out, changeStat(def, defSide, "spAtk", -1))
	case "EFFECT_SPECIAL_ATTACK_DOWN_2":
		out = append(out, changeStat(def, defSide, "spAtk", -2))
	case "EFFECT_SPECIAL_DEFENSE_DOWN":
		out = append(out, changeStat(def, defSide, "spDef", -1))
	case "EFFECT_SPECIAL_DEFENSE_DOWN_2":
		out = append(out, changeStat(def, defSide, "spDef", -2))
	case "EFFECT_ACCURACY_DOWN":
		out = append(out, changeStat(def, defSide, "acc", -1))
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
			if ev := applyMoveEffectToken(def, atk, defSide, atkSide, mv.StatusEffect, rng); ev != nil {
				out = append(out, *ev)
			}
		} else if mv.AdditionalEffect != "" {
			tgt, tSide := def, defSide
			if mv.AdditionalSelf {
				tgt, tSide = atk, atkSide
			}
			if ev := applyMoveEffectToken(tgt, atk, tSide, atkSide, mv.AdditionalEffect, rng); ev != nil {
				out = append(out, *ev)
			}
		}
		_ = cat
	}
	return out
}

func applyMoveEffectToken(target, self *Combatant, tSide, sSide, token string, rng *rand.Rand) *Event {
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
		ev := changeStat(target, tSide, "atk", -1)
		return &ev
	case "MOVE_EFFECT_ATK_MINUS_2":
		ev := changeStat(target, tSide, "atk", -2)
		return &ev
	case "MOVE_EFFECT_DEF_MINUS_1":
		ev := changeStat(target, tSide, "def", -1)
		return &ev
	case "MOVE_EFFECT_DEF_MINUS_2":
		ev := changeStat(target, tSide, "def", -2)
		return &ev
	case "MOVE_EFFECT_SPD_MINUS_1":
		ev := changeStat(target, tSide, "spd", -1)
		return &ev
	case "MOVE_EFFECT_SP_ATK_MINUS_1":
		ev := changeStat(target, tSide, "spAtk", -1)
		return &ev
	case "MOVE_EFFECT_SP_DEF_MINUS_1":
		ev := changeStat(target, tSide, "spDef", -1)
		return &ev
	case "MOVE_EFFECT_ACC_MINUS_1":
		ev := changeStat(target, tSide, "acc", -1)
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

// ApplyEndOfTurnEffects handles Leftovers, healing berries, Leech Seed, burn, poison, and escalating Toxic.
func ApplyEndOfTurnEffects(cat *gamedata.Catalog, c, opp *Combatant, side, oppSide string) []Event {
	var out []Event
	if c.HP <= 0 {
		return out
	}
	if c.TauntTurns > 0 {
		c.TauntTurns--
	}
	if c.EffectiveAbility() == "ABILITY_SPEED_BOOST" && c.Stages.Spd < 6 {
		out = append(out, changeStat(c, side, "spd", 1))
	}
	if cat != nil && c.HeldItemID != "" {
		if it, ok := cat.Items[c.HeldItemID]; ok {
			out = append(out, applyEndOfTurnHeldItem(c, it, side)...)
		}
	}
	if c.LeechSeeded && c.HP > 0 && opp != nil && opp.HP > 0 {
		drain := max(1, c.MaxHP/8)
		c.HP = max(0, c.HP-drain)
		opp.HP = min(opp.MaxHP, opp.HP+drain)
		out = append(out, Event{Kind: "status_dmg", Side: side, HPAfter: c.HP, Text: fmt.Sprintf("¡Las drenadoras robaron PS a %s!", c.EffectiveName())})
	}
	if c.HP <= 0 {
		return out
	}
	switch c.Status {
	case "brn":
		dmg := max(1, c.MaxHP/16)
		c.HP = max(0, c.HP-dmg)
		out = append(out, Event{Kind: "status_dmg", Side: side, HPAfter: c.HP, Text: fmt.Sprintf("¡%s se resiente de la quemadura!", c.EffectiveName())})
	case "psn":
		dmg := max(1, c.MaxHP/8)
		c.HP = max(0, c.HP-dmg)
		out = append(out, Event{Kind: "status_dmg", Side: side, HPAfter: c.HP, Text: fmt.Sprintf("¡El veneno resta PS a %s!", c.EffectiveName())})
	case "tox":
		if c.ToxicTurns < 1 {
			c.ToxicTurns = 1
		}
		dmg := max(1, (c.MaxHP*c.ToxicTurns)/16)
		c.ToxicTurns++
		c.HP = max(0, c.HP-dmg)
		out = append(out, Event{Kind: "status_dmg", Side: side, HPAfter: c.HP, Text: fmt.Sprintf("¡El veneno grave daña a %s!", c.EffectiveName())})
	}
	return out
}

func applyEndOfTurnHeldItem(c *Combatant, it gamedata.Item, side string) []Event {
	var out []Event
	if it.HoldEffect == "HOLD_EFFECT_LEFTOVERS" && c.HP < c.MaxHP {
		heal := max(1, c.MaxHP/16)
		c.HP = min(c.MaxHP, c.HP+heal)
		out = append(out, Event{Kind: "heal", Side: side, HPAfter: c.HP, Text: fmt.Sprintf("¡%s recuperó PS con sus Restos!", c.EffectiveName())})
	} else if it.HoldEffect == "HOLD_EFFECT_BLACK_SLUDGE" {
		if hasType(c, "TYPE_POISON") && c.HP < c.MaxHP {
			heal := max(1, c.MaxHP/16)
			c.HP = min(c.MaxHP, c.HP+heal)
			out = append(out, Event{Kind: "heal", Side: side, HPAfter: c.HP, Text: fmt.Sprintf("¡%s recuperó PS con Lodo Negro!", c.EffectiveName())})
		} else if !hasType(c, "TYPE_POISON") {
			dmg := max(1, c.MaxHP/8)
			c.HP = max(0, c.HP-dmg)
			out = append(out, Event{Kind: "status_dmg", Side: side, HPAfter: c.HP, Text: fmt.Sprintf("¡El Lodo Negro dañó a %s!", c.EffectiveName())})
		}
	} else if it.HoldEffect == "HOLD_EFFECT_RESTORE_HP" && c.HP*2 <= c.MaxHP {
		heal := it.HoldEffectParam
		if heal <= 0 {
			heal = max(1, c.MaxHP/4)
		}
		c.HP = min(c.MaxHP, c.HP+heal)
		c.HeldItemID = ""
		out = append(out, Event{Kind: "heal", Side: side, HPAfter: c.HP, Text: fmt.Sprintf("¡%s comió su %s y recuperó PS!", c.EffectiveName(), it.Name)})
	} else if c.Status != "none" && (it.HoldEffect == "HOLD_EFFECT_CURE_STATUS" ||
		(it.HoldEffect == "HOLD_EFFECT_CURE_PAR" && c.Status == "par") ||
		(it.HoldEffect == "HOLD_EFFECT_CURE_PSN" && (c.Status == "psn" || c.Status == "tox")) ||
		(it.HoldEffect == "HOLD_EFFECT_CURE_BRN" && c.Status == "brn") ||
		(it.HoldEffect == "HOLD_EFFECT_CURE_SLP" && c.Status == "slp") ||
		(it.HoldEffect == "HOLD_EFFECT_CURE_FRZ" && c.Status == "frz")) {
		c.Status = "none"
		c.HeldItemID = ""
		out = append(out, Event{Kind: "heal", Side: side, HPAfter: c.HP, Text: fmt.Sprintf("¡%s comió su %s y se curó!", c.EffectiveName(), it.Name)})
	} else if it.HoldEffect == "HOLD_EFFECT_FLAME_ORB" && c.Status == "none" && !hasType(c, "TYPE_FIRE") {
		c.Status = "brn"
		out = append(out, Event{Kind: "status", Side: side, Text: fmt.Sprintf("¡La Llamasfera quemó a %s!", c.EffectiveName())})
	} else if it.HoldEffect == "HOLD_EFFECT_TOXIC_ORB" && c.Status == "none" && !hasType(c, "TYPE_POISON") && !hasType(c, "TYPE_STEEL") {
		c.Status = "tox"
		c.ToxicTurns = 1
		out = append(out, Event{Kind: "status", Side: side, Text: fmt.Sprintf("¡La Toxisfera intoxicó a %s!", c.EffectiveName())})
	}
	return out
}

// ApplyEndOfTurnStatus retained for unit test compatibility.
func ApplyEndOfTurnStatus(c *Combatant, side string) *Event {
	evs := ApplyEndOfTurnEffects(nil, c, nil, side, "")
	if len(evs) == 0 {
		return nil
	}
	return &evs[0]
}
