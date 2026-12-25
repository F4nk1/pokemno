package battle

import (
	"fmt"
	"math/rand"

	"github.com/F4nk1/pokemno/backend/internal/gamedata"
)

// CanActThisTurn handles flinch, sleep, freeze, paralysis, and confusion before a move.
func CanActThisTurn(c *Combatant, side string, rng *rand.Rand) (canAct bool, evs []Event) {
	if c.Flinched {
		c.Flinched = false
		return false, []Event{{Kind: "status", Side: side, Text: fmt.Sprintf("¡%s retrocedió y no pudo moverse!", c.EffectiveName())}}
	}
	switch c.Status {
	case "slp":
		if c.SleepTurns > 0 {
			c.SleepTurns--
			return false, []Event{{Kind: "status", Side: side, Text: fmt.Sprintf("¡%s está dormido!", c.EffectiveName())}}
		}
		c.Status = "none"
		evs = append(evs, Event{Kind: "status", Side: side, Text: fmt.Sprintf("¡%s se despertó!", c.EffectiveName())})
	case "frz":
		if rng.Intn(100) < 20 {
			c.Status = "none"
			evs = append(evs, Event{Kind: "status", Side: side, Text: fmt.Sprintf("¡%s se descongeló!", c.EffectiveName())})
		} else {
			return false, []Event{{Kind: "status", Side: side, Text: fmt.Sprintf("¡%s está congelado!", c.EffectiveName())}}
		}
	case "par":
		if rng.Intn(100) < 25 {
			return false, []Event{{Kind: "status", Side: side, Text: fmt.Sprintf("¡%s está paralizado! No se puede mover.", c.EffectiveName())}}
		}
	}
	if c.ConfusionTurns > 0 {
		c.ConfusionTurns--
		if c.ConfusionTurns == 0 {
			evs = append(evs, Event{Kind: "status", Side: side, Text: fmt.Sprintf("¡%s salió de la confusión!", c.EffectiveName())})
		} else {
			evs = append(evs, Event{Kind: "status", Side: side, Text: fmt.Sprintf("¡%s está confuso!", c.EffectiveName())})
			if rng.Intn(3) == 0 {
				selfDmg := max(1, ((2*c.Level/5+2)*40*c.Atk/max(1, c.Def))/50+2)
				c.HP = max(0, c.HP-selfDmg)
				evs = append(evs, Event{Kind: "damage", Side: side, HPAfter: c.HP, Text: fmt.Sprintf("¡Tan confuso está %s que se hirió a sí mismo!", c.EffectiveName())})
				return false, evs
			}
		}
	}
	return true, evs
}

// ApplyEndOfTurnEffects handles Speed Boost, held items (Leftovers, berries, orbs), Leech Seed, burn, poison, and Toxic.
func ApplyEndOfTurnEffects(cat *gamedata.Catalog, c, opp *Combatant, side, oppSide string) []Event {
	var out []Event
	if c.HP <= 0 {
		return out
	}
	if c.TauntTurns > 0 {
		c.TauntTurns--
	}
	if c.Roosted {
		c.Roosted = false
	}
	if c.EncoreTurns > 0 {
		c.EncoreTurns--
		encoreHasPP := false
		for _, ms := range c.Moves {
			if ms.MoveID == c.EncoreMoveID && ms.PP > 0 {
				encoreHasPP = true
				break
			}
		}
		if c.EncoreTurns == 0 || !encoreHasPP {
			c.EncoreTurns = 0
			c.EncoreMoveID = ""
			out = append(out, Event{Kind: "status", Side: side, Text: fmt.Sprintf("¡El efecto de Otra Vez en %s terminó!", c.EffectiveName())})
		}
	}
	if c.YawnTurns > 0 {
		c.YawnTurns--
		if c.YawnTurns == 0 && c.HP > 0 && c.Status == "none" && c.EffectiveAbility() != "ABILITY_INSOMNIA" && c.EffectiveAbility() != "ABILITY_VITAL_SPIRIT" {
			c.Status = "slp"
			c.SleepTurns = 2
			out = append(out, Event{Kind: "status", Side: side, Text: fmt.Sprintf("¡%s se quedó dormido!", c.EffectiveName())})
		}
	}
	if c.EffectiveAbility() == "ABILITY_SPEED_BOOST" && c.Stages.Spd < 6 {
		out = append(out, changeStatWithContext(cat, nil, nil, c, side, "spd", 1, false)...)
	}
	magicGuard := c.EffectiveAbility() == "ABILITY_MAGIC_GUARD"
	if cat != nil && c.HeldItemID != "" {
		if it, ok := cat.Items[c.HeldItemID]; ok {
			out = append(out, applyEndOfTurnHeldItem(c, it, side, magicGuard)...)
		}
	}
	if !magicGuard && c.LeechSeeded && c.HP > 0 && opp != nil && opp.HP > 0 {
		drain := max(1, c.MaxHP/8)
		c.HP = max(0, c.HP-drain)
		opp.HP = min(opp.MaxHP, opp.HP+drain)
		out = append(out, Event{Kind: "status_dmg", Side: side, HPAfter: c.HP, Text: fmt.Sprintf("¡Las drenadoras robaron PS a %s!", c.EffectiveName())})
	}
	if c.HP <= 0 {
		return out
	}
	if c.EffectiveAbility() == "ABILITY_POISON_HEAL" && (c.Status == "psn" || c.Status == "tox") {
		if c.HP < c.MaxHP {
			heal := max(1, c.MaxHP/8)
			c.HP = min(c.MaxHP, c.HP+heal)
			out = append(out, Event{Kind: "heal", Side: side, HPAfter: c.HP, Text: fmt.Sprintf("¡Antídoto de %s recuperó PS!", c.EffectiveName())})
		}
	} else if !magicGuard {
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
	}
	out = append(out, TryTriggerBerry(cat, c, side)...)
	return out
}

// TryTriggerBerry immediately consumes held HP-recovery or status/confusion-cure berries
// whenever their trigger condition is met (after taking damage, status, or end-of-turn residual damage).
func TryTriggerBerry(cat *gamedata.Catalog, c *Combatant, side string) []Event {
	if cat == nil || c == nil || c.HP <= 0 || c.HeldItemID == "" {
		return nil
	}
	it, ok := cat.Items[c.HeldItemID]
	if !ok {
		return nil
	}
	switch it.HoldEffect {
	case "HOLD_EFFECT_RESTORE_HP":
		if c.HP*2 <= c.MaxHP {
			heal := it.HoldEffectParam
			if heal <= 0 {
				heal = max(1, c.MaxHP/4)
			}
			c.HP = min(c.MaxHP, c.HP+heal)
			c.HeldItemID = ""
			return []Event{{Kind: "heal", Side: side, HPAfter: c.HP, Text: fmt.Sprintf("¡%s comió su %s y recuperó PS!", c.EffectiveName(), it.Name)}}
		}
	case "HOLD_EFFECT_RESTORE_PCT_HP":
		if c.HP*2 <= c.MaxHP {
			pct := it.HoldEffectParam
			if pct <= 0 {
				pct = 25
			}
			heal := max(1, (c.MaxHP*pct)/100)
			c.HP = min(c.MaxHP, c.HP+heal)
			c.HeldItemID = ""
			return []Event{{Kind: "heal", Side: side, HPAfter: c.HP, Text: fmt.Sprintf("¡%s comió su %s y recuperó PS!", c.EffectiveName(), it.Name)}}
		}
	case "HOLD_EFFECT_CURE_STATUS":
		if c.Status != "none" || c.ConfusionTurns > 0 {
			c.Status = "none"
			c.SleepTurns = 0
			c.ToxicTurns = 0
			c.ConfusionTurns = 0
			c.HeldItemID = ""
			return []Event{{Kind: "heal", Side: side, HPAfter: c.HP, Text: fmt.Sprintf("¡%s comió su %s y se curó!", c.EffectiveName(), it.Name)}}
		}
	case "HOLD_EFFECT_CURE_CONFUSION":
		if c.ConfusionTurns > 0 {
			c.ConfusionTurns = 0
			c.HeldItemID = ""
			return []Event{{Kind: "heal", Side: side, HPAfter: c.HP, Text: fmt.Sprintf("¡%s comió su %s y salió de la confusión!", c.EffectiveName(), it.Name)}}
		}
	case "HOLD_EFFECT_CURE_PAR":
		if c.Status == "par" {
			c.Status = "none"
			c.HeldItemID = ""
			return []Event{{Kind: "heal", Side: side, HPAfter: c.HP, Text: fmt.Sprintf("¡%s comió su %s y se curó!", c.EffectiveName(), it.Name)}}
		}
	case "HOLD_EFFECT_CURE_PSN":
		if c.Status == "psn" || c.Status == "tox" {
			c.Status = "none"
			c.ToxicTurns = 0
			c.HeldItemID = ""
			return []Event{{Kind: "heal", Side: side, HPAfter: c.HP, Text: fmt.Sprintf("¡%s comió su %s y se curó!", c.EffectiveName(), it.Name)}}
		}
	case "HOLD_EFFECT_CURE_BRN":
		if c.Status == "brn" {
			c.Status = "none"
			c.HeldItemID = ""
			return []Event{{Kind: "heal", Side: side, HPAfter: c.HP, Text: fmt.Sprintf("¡%s comió su %s y se curó!", c.EffectiveName(), it.Name)}}
		}
	case "HOLD_EFFECT_CURE_SLP":
		if c.Status == "slp" {
			c.Status = "none"
			c.SleepTurns = 0
			c.HeldItemID = ""
			return []Event{{Kind: "heal", Side: side, HPAfter: c.HP, Text: fmt.Sprintf("¡%s comió su %s y se despertó!", c.EffectiveName(), it.Name)}}
		}
	case "HOLD_EFFECT_CURE_FRZ":
		if c.Status == "frz" {
			c.Status = "none"
			c.HeldItemID = ""
			return []Event{{Kind: "heal", Side: side, HPAfter: c.HP, Text: fmt.Sprintf("¡%s comió su %s y se descongeló!", c.EffectiveName(), it.Name)}}
		}
	}
	return nil
}

func applyEndOfTurnHeldItem(c *Combatant, it gamedata.Item, side string, magicGuard bool) []Event {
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
		} else if !hasType(c, "TYPE_POISON") && !magicGuard {
			dmg := max(1, c.MaxHP/8)
			c.HP = max(0, c.HP-dmg)
			out = append(out, Event{Kind: "status_dmg", Side: side, HPAfter: c.HP, Text: fmt.Sprintf("¡El Lodo Negro dañó a %s!", c.EffectiveName())})
		}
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
