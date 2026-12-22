package battle

import (
	"fmt"
	"math/rand"
	"strings"

	"github.com/F4nk1/pokemno/backend/source/gamedata"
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

// ExecuteMoveTurn resolves one combatant's move including pre-move status, protection,
// ability immunities, multi-hit, fixed/level damage, drain/recoil, contact abilities, and secondary effects.
func ExecuteMoveTurn(
	cat *gamedata.Catalog,
	atk, def *Combatant,
	atkSide, defSide string,
	mv gamedata.Move,
	rng *rand.Rand,
) []Event {
	return ExecuteMoveTurnWithField(cat, nil, atk, def, atkSide, defSide, mv, rng)
}

func ExecuteMoveTurnWithField(
	cat *gamedata.Catalog,
	field *BattleField,
	atk, def *Combatant,
	atkSide, defSide string,
	mv gamedata.Move,
	rng *rand.Rand,
) []Event {
	var events []Event
	canAct, statusEvs := CanActThisTurn(atk, atkSide, rng)
	events = append(events, statusEvs...)
	if !canAct || atk.HP <= 0 {
		return events
	}

	if blocked, evs := checkPreMoveBlocks(cat, atk, def, atkSide, defSide, mv, rng); blocked {
		return append(events, evs...)
	}

	if mv.Target != "TARGET_USER" && mv.Power > 0 && isAbilityImmune(def, mv.Type) {
		return append(events, resolveAbilityImmunity(cat, atk, def, defSide, mv))
	}

	if mv.Effect == "EFFECT_LEVEL_DAMAGE" || mv.Effect == "EFFECT_FIXED_DAMAGE_ARG" || mv.Effect == "EFFECT_OHKO" {
		return append(events, resolveFixedDamageMove(cat, atk, def, defSide, mv))
	}

	if mv.Power <= 0 {
		events = append(events, Event{Kind: "status_move", Side: atkSide, MoveType: mv.Type, MoveCategory: "status", Text: fmt.Sprintf("¡%s usó %s!", atk.EffectiveName(), mv.Name)})
		if handled, fEvs := ApplyFieldMoveEffect(field, atk, def, atkSide, defSide, mv); handled {
			return append(events, fEvs...)
		}
		return append(events, applyMovePrimaryEffect(cat, atk, def, atkSide, defSide, mv, rng)...)
	}

	totalDmg, dmgEvs, immune := resolveDamagingHits(cat, field, atk, def, defSide, mv, rng)
	events = append(events, dmgEvs...)
	if immune {
		return events
	}

	events = append(events, resolvePostHitEffects(cat, field, atk, def, atkSide, defSide, mv, totalDmg, rng)...)
	return events
}

func checkPreMoveBlocks(cat *gamedata.Catalog, atk, def *Combatant, atkSide, defSide string, mv gamedata.Move, rng *rand.Rand) (bool, []Event) {
	if mv.Category == "status" {
		if atk.TauntTurns > 0 {
			return true, []Event{{Kind: "miss", Side: atkSide, Text: fmt.Sprintf("¡%s no puede usar %s debido a la Mofa!", atk.EffectiveName(), mv.Name)}}
		}
		if cat != nil && atk.HeldItemID != "" {
			if it, ok := cat.Items[atk.HeldItemID]; ok && it.HoldEffect == "HOLD_EFFECT_ASSAULT_VEST" {
				return true, []Event{{Kind: "miss", Side: atkSide, Text: fmt.Sprintf("¡El Chaleco Asalto impide a %s usar %s!", atk.EffectiveName(), mv.Name)}}
			}
		}
	}
	if mv.Target != "TARGET_USER" && isPowderMove(mv) && hasType(def, "TYPE_GRASS") {
		return true, []Event{{Kind: "miss", Side: defSide, Text: fmt.Sprintf("¡%s usó %s, pero no afectó a %s!", atk.EffectiveName(), mv.Name, def.EffectiveName())}}
	}
	if mv.Effect == "EFFECT_PROTECT" {
		atk.Protected = true
		return true, []Event{{Kind: "status_move", Side: atkSide, Text: fmt.Sprintf("¡%s se protegió!", atk.EffectiveName())}}
	}
	if def.Protected && mv.Target != "TARGET_USER" {
		return true, []Event{{Kind: "miss", Side: defSide, Text: fmt.Sprintf("¡%s usó %s, pero %s se protegió!", atk.EffectiveName(), mv.Name, def.EffectiveName())}}
	}
	if !CheckAccuracy(atk, def, mv, rng) {
		return true, []Event{{Kind: "miss", Side: defSide, Text: fmt.Sprintf("¡El ataque de %s falló!", atk.EffectiveName())}}
	}
	return false, nil
}

func resolveAbilityImmunity(cat *gamedata.Catalog, atk, def *Combatant, defSide string, mv gamedata.Move) Event {
	abName := cat.AbilityName(def.EffectiveAbility())
	ab := def.EffectiveAbility()
	if (ab == "ABILITY_WATER_ABSORB" || ab == "ABILITY_VOLT_ABSORB" || ab == "ABILITY_EARTH_EATER") && def.HP < def.MaxHP {
		heal := max(1, def.MaxHP/4)
		def.HP = min(def.MaxHP, def.HP+heal)
		return Event{Kind: "heal", Side: defSide, HPAfter: def.HP, Text: fmt.Sprintf("¡%s recuperó PS gracias a %s!", def.EffectiveName(), abName)}
	}
	return Event{Kind: "damage", Side: defSide, HPAfter: def.HP, Text: fmt.Sprintf("¡%s usó %s, pero %s de %s lo anuló!", atk.EffectiveName(), mv.Name, abName, def.EffectiveName())}
}

func resolveFixedDamageMove(cat *gamedata.Catalog, atk, def *Combatant, defSide string, mv gamedata.Move) Event {
	eff := cat.TypeEffectiveness(mv.Type, def.EffectiveTypes())
	if eff == 0 {
		return Event{Kind: "damage", Side: defSide, HPAfter: def.HP, MaxHP: def.MaxHP, MoveType: mv.Type, MoveCategory: mv.Category, Effectiveness: -1, Text: fmt.Sprintf("¡%s usó %s! No afectó al rival.", atk.EffectiveName(), mv.Name)}
	}
	dmg := atk.Level
	if mv.Effect == "EFFECT_OHKO" {
		dmg = def.HP
	} else if mv.Effect == "EFFECT_FIXED_DAMAGE_ARG" && mv.Power > 0 {
		dmg = mv.Power
	}
	def.HP = max(0, def.HP-dmg)
	return Event{Kind: "damage", Side: defSide, HPAfter: def.HP, MaxHP: def.MaxHP, MoveType: mv.Type, MoveCategory: mv.Category, Text: fmt.Sprintf("¡%s usó %s!", atk.EffectiveName(), mv.Name)}
}

func resolveDamagingHits(cat *gamedata.Catalog, field *BattleField, atk, def *Combatant, defSide string, mv gamedata.Move, rng *rand.Rand) (int, []Event, bool) {
	hits := 1
	if mv.StrikeCount >= 2 {
		hits = mv.StrikeCount
	} else if mv.Effect == "EFFECT_DOUBLE_HIT" {
		hits = 2
	} else if mv.Effect == "EFFECT_MULTI_HIT" {
		r := rng.Intn(20)
		switch {
		case r < 7:
			hits = 2
		case r < 14:
			hits = 3
		case r < 17:
			hits = 4
		default:
			hits = 5
		}
	}

	var events []Event
	totalDmg := 0
	actualHits := 0
	lastEff := 1.0
	anyCrit := false
	sturdied := false
	sashed := false

	for h := 0; h < hits && def.HP > 0; h++ {
		dmg, eff, crit := ComputeDamageWithField(cat, field, atk, def, mv, defSide, rng)
		if eff == 0 {
			events = append(events, Event{Kind: "damage", Side: defSide, HPAfter: def.HP, MaxHP: def.MaxHP, MoveType: mv.Type, MoveCategory: mv.Category, Effectiveness: -1, Text: fmt.Sprintf("¡%s usó %s! No afectó al rival.", atk.EffectiveName(), mv.Name)})
			return 0, events, true
		}
		lastEff = eff
		if crit {
			anyCrit = true
		}
		if def.HP == def.MaxHP && dmg >= def.HP {
			if def.EffectiveAbility() == "ABILITY_STURDY" {
				dmg = def.HP - 1
				sturdied = true
			} else if cat != nil && def.HeldItemID != "" {
				if it, ok := cat.Items[def.HeldItemID]; ok && it.HoldEffect == "HOLD_EFFECT_FOCUS_SASH" {
					dmg = def.HP - 1
					def.HeldItemID = ""
					sashed = true
				}
			}
		}
		if mv.Effect == "EFFECT_FALSE_SWIPE" && dmg >= def.HP {
			dmg = def.HP - 1
		}
		def.HP = max(0, def.HP-dmg)
		totalDmg += dmg
		actualHits++
	}

	msg := fmt.Sprintf("¡%s usó %s!", atk.EffectiveName(), mv.Name)
	effCode := 0
	if actualHits > 1 {
		msg += fmt.Sprintf(" (Golpeó %d veces)", actualHits)
	}
	if lastEff >= 2.0 {
		msg += " ¡Es muy eficaz!"
		effCode = 2
	} else if lastEff < 1.0 {
		msg += " No es muy eficaz..."
		effCode = 1
	}
	if anyCrit {
		msg += " ¡Un golpe crítico!"
	}
	events = append(events, Event{Kind: "damage", Side: defSide, HPAfter: def.HP, MaxHP: def.MaxHP, MoveType: mv.Type, MoveCategory: mv.Category, Effectiveness: effCode, Text: msg})
	if sturdied {
		events = append(events, Event{Kind: "status", Side: defSide, Text: fmt.Sprintf("¡%s aguantó el golpe gracias a Robustez!", def.EffectiveName())})
	} else if sashed {
		events = append(events, Event{Kind: "status", Side: defSide, Text: fmt.Sprintf("¡%s aguantó con su Banda Focus!", def.EffectiveName())})
	}
	return totalDmg, events, false
}

func resolvePostHitEffects(cat *gamedata.Catalog, field *BattleField, atk, def *Combatant, atkSide, defSide string, mv gamedata.Move, totalDmg int, rng *rand.Rand) []Event {
	var events []Event

	if mv.Effect == "EFFECT_KNOCK_OFF" && def.HeldItemID != "" && !strings.Contains(def.HeldItemID, "ITE") {
		itName := def.HeldItemID
		if cat != nil {
			if it, ok := cat.Items[def.HeldItemID]; ok && it.Name != "" {
				itName = it.Name
			}
		}
		def.HeldItemID = ""
		events = append(events, Event{Kind: "status", Side: defSide, Text: fmt.Sprintf("¡%s dejó caer su %s!", def.EffectiveName(), itName)})
	}
	if mv.Effect == "EFFECT_RAPID_SPIN" && atk.HP > 0 {
		if sc := field.Side(atkSide); sc != nil {
			sc.StealthRock, sc.Spikes, sc.ToxicSpikes, sc.StickyWeb = false, 0, 0, false
		}
		atk.LeechSeeded = false
		events = append(events, changeStat(atk, atkSide, "spd", 1))
	}

	// Contact retaliation & defense abilities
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
					if ev := applyMoveEffectToken(atk, def, atkSide, defSide, "MOVE_EFFECT_PARALYSIS", rng); ev != nil {
						events = append(events, *ev)
					}
				}
			case "ABILITY_FLAME_BODY":
				if rng.Intn(100) < 30 {
					if ev := applyMoveEffectToken(atk, def, atkSide, defSide, "MOVE_EFFECT_BURN", rng); ev != nil {
						events = append(events, *ev)
					}
				}
			case "ABILITY_POISON_POINT":
				if rng.Intn(100) < 30 {
					if ev := applyMoveEffectToken(atk, def, atkSide, defSide, "MOVE_EFFECT_POISON", rng); ev != nil {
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
				if ev := applyMoveEffectToken(atk, def, atkSide, defSide, mv.AdditionalEffect, rng); ev != nil {
					events = append(events, *ev)
				}
			}
		} else if def.HP > 0 {
			if ev := applyMoveEffectToken(def, atk, defSide, atkSide, mv.AdditionalEffect, rng); ev != nil {
				events = append(events, *ev)
			}
		}
	}
	return events
}
