package battle

import (
	"fmt"
	"math/rand"

	"github.com/F4nk1/pokemno/backend/internal/gamedata"
)

func applyMovePrimaryEffect(cat *gamedata.Catalog, field *BattleField, atk, def *Combatant, atkSide, defSide string, mv gamedata.Move, mvID string, rng *rand.Rand) []Event {
	var out []Event
	subBlocksOpp := def != nil && def.SubstituteHP > 0 && !bypassesSubstitute(atk, mvID)

	switch mv.Effect {
	case "EFFECT_SUBSTITUTE":
		cost := atk.MaxHP / 4
		if atk.SubstituteHP > 0 || cost < 1 || atk.HP <= cost {
			out = append(out, Event{Kind: "miss", Side: atkSide, Text: "Pero falló."})
		} else {
			atk.HP -= cost
			atk.SubstituteHP = cost
			out = append(out, Event{Kind: "status", Side: atkSide, HPAfter: atk.HP, Text: fmt.Sprintf("¡%s creó un sustituto!", atk.EffectiveName())})
		}
	case "EFFECT_ENCORE":
		if def == nil || def.LastUsedMoveID == "" || def.EncoreTurns > 0 || def.LastUsedMoveID == "MOVE_STRUGGLE" || def.LastUsedMoveID == "MOVE_ENCORE" {
			out = append(out, Event{Kind: "miss", Side: defSide, Text: "Pero falló."})
		} else {
			hasPP := false
			for _, ms := range def.Moves {
				if ms.MoveID == def.LastUsedMoveID && ms.PP > 0 {
					hasPP = true
					break
				}
			}
			if !hasPP {
				out = append(out, Event{Kind: "miss", Side: defSide, Text: "Pero falló."})
			} else {
				def.EncoreMoveID = def.LastUsedMoveID
				def.EncoreTurns = 3
				out = append(out, Event{Kind: "status", Side: defSide, Text: fmt.Sprintf("¡%s recibió Otra Vez!", def.EffectiveName())})
			}
		}
	case "EFFECT_YAWN":
		electricTerrain := field != nil && field.Terrain == "electric" && isGrounded(def)
		mistyTerrain := field != nil && field.Terrain == "misty" && isGrounded(def)
		if def == nil || subBlocksOpp || def.Status != "none" || def.YawnTurns > 0 ||
			def.EffectiveAbility() == "ABILITY_INSOMNIA" || def.EffectiveAbility() == "ABILITY_VITAL_SPIRIT" ||
			electricTerrain || mistyTerrain {
			out = append(out, Event{Kind: "miss", Side: defSide, Text: "Pero falló."})
		} else {
			def.YawnTurns = 2
			out = append(out, Event{Kind: "status", Side: defSide, Text: fmt.Sprintf("¡%s empezó a bostezar!", def.EffectiveName())})
		}
	case "EFFECT_HAZE":
		atk.Stages.Reset()
		if def != nil {
			def.Stages.Reset()
		}
		out = append(out, Event{Kind: "stat", Side: atkSide, Text: "¡Todos los cambios de características se eliminaron!"})
	case "EFFECT_HEAL_BELL":
		atk.Status = "none"
		atk.SleepTurns = 0
		atk.ToxicTurns = 0
		if field != nil {
			for _, pm := range field.Party(atkSide) {
				if pm != nil && pm.HP > 0 {
					pm.Status = "none"
					pm.SleepTurns = 0
					pm.ToxicTurns = 0
				}
			}
		}
		out = append(out, Event{Kind: "heal", Side: atkSide, HPAfter: atk.HP, Text: "¡Un sonido tranquilizador curó los problemas de estado del equipo!"})
	case "EFFECT_NON_VOLATILE_STATUS":
		if subBlocksOpp {
			out = append(out, Event{Kind: "status", Side: defSide, Text: "No tuvo efecto."})
		} else if evs := applyMoveEffectToken(cat, field, def, atk, defSide, atkSide, mv.StatusEffect, true, rng); len(evs) > 0 {
			out = append(out, evs...)
		} else {
			out = append(out, Event{Kind: "status", Side: defSide, Text: "No tuvo efecto."})
		}
	case "EFFECT_CONFUSE", "EFFECT_SWAGGER", "EFFECT_FLATTER":
		if subBlocksOpp {
			out = append(out, Event{Kind: "status", Side: defSide, Text: "No tuvo efecto."})
			break
		}
		out = append(out, applyMoveEffectToken(cat, field, def, atk, defSide, atkSide, "MOVE_EFFECT_CONFUSION", true, rng)...)
		if mv.Effect == "EFFECT_SWAGGER" {
			out = append(out, changeStatWithContext(cat, field, atk, def, defSide, "atk", 2, true)...)
		} else if mv.Effect == "EFFECT_FLATTER" {
			out = append(out, changeStatWithContext(cat, field, atk, def, defSide, "spAtk", 1, true)...)
		}
	case "EFFECT_LEECH_SEED":
		if subBlocksOpp || hasType(def, "TYPE_GRASS") || def.LeechSeeded {
			out = append(out, Event{Kind: "status", Side: defSide, Text: "No tuvo efecto."})
		} else {
			def.LeechSeeded = true
			out = append(out, Event{Kind: "status", Side: defSide, Text: fmt.Sprintf("¡%s fue infectado con drenadoras!", def.EffectiveName())})
		}
	case "EFFECT_ATTACK_DOWN":
		out = append(out, applyOpponentStatDrop(cat, field, atk, def, defSide, "atk", -1, subBlocksOpp)...)
	case "EFFECT_ATTACK_DOWN_2":
		out = append(out, applyOpponentStatDrop(cat, field, atk, def, defSide, "atk", -2, subBlocksOpp)...)
	case "EFFECT_DEFENSE_DOWN":
		out = append(out, applyOpponentStatDrop(cat, field, atk, def, defSide, "def", -1, subBlocksOpp)...)
	case "EFFECT_DEFENSE_DOWN_2":
		out = append(out, applyOpponentStatDrop(cat, field, atk, def, defSide, "def", -2, subBlocksOpp)...)
	case "EFFECT_SPEED_DOWN":
		out = append(out, applyOpponentStatDrop(cat, field, atk, def, defSide, "spd", -1, subBlocksOpp)...)
	case "EFFECT_SPEED_DOWN_2":
		out = append(out, applyOpponentStatDrop(cat, field, atk, def, defSide, "spd", -2, subBlocksOpp)...)
	case "EFFECT_SPECIAL_ATTACK_DOWN":
		out = append(out, applyOpponentStatDrop(cat, field, atk, def, defSide, "spAtk", -1, subBlocksOpp)...)
	case "EFFECT_SPECIAL_ATTACK_DOWN_2":
		out = append(out, applyOpponentStatDrop(cat, field, atk, def, defSide, "spAtk", -2, subBlocksOpp)...)
	case "EFFECT_SPECIAL_DEFENSE_DOWN":
		out = append(out, applyOpponentStatDrop(cat, field, atk, def, defSide, "spDef", -1, subBlocksOpp)...)
	case "EFFECT_SPECIAL_DEFENSE_DOWN_2":
		out = append(out, applyOpponentStatDrop(cat, field, atk, def, defSide, "spDef", -2, subBlocksOpp)...)
	case "EFFECT_ACCURACY_DOWN":
		out = append(out, applyOpponentStatDrop(cat, field, atk, def, defSide, "acc", -1, subBlocksOpp)...)
	case "EFFECT_EVASION_UP":
		out = append(out, changeStatWithContext(cat, field, atk, atk, atkSide, "eva", 1, false)...)
	case "EFFECT_EVASION_UP_2":
		out = append(out, changeStatWithContext(cat, field, atk, atk, atkSide, "eva", 2, false)...)
	case "EFFECT_ATTACK_UP":
		out = append(out, changeStatWithContext(cat, field, atk, atk, atkSide, "atk", 1, false)...)
	case "EFFECT_DEFENSE_UP", "EFFECT_DEFENSE_CURL":
		out = append(out, changeStatWithContext(cat, field, atk, atk, atkSide, "def", 1, false)...)
	case "EFFECT_SPEED_UP":
		out = append(out, changeStatWithContext(cat, field, atk, atk, atkSide, "spd", 1, false)...)
	case "EFFECT_SPECIAL_ATTACK_UP":
		out = append(out, changeStatWithContext(cat, field, atk, atk, atkSide, "spAtk", 1, false)...)
	case "EFFECT_SPECIAL_DEFENSE_UP":
		out = append(out, changeStatWithContext(cat, field, atk, atk, atkSide, "spDef", 1, false)...)
	case "EFFECT_ATTACK_UP_2":
		out = append(out, changeStatWithContext(cat, field, atk, atk, atkSide, "atk", 2, false)...)
	case "EFFECT_DEFENSE_UP_2":
		out = append(out, changeStatWithContext(cat, field, atk, atk, atkSide, "def", 2, false)...)
	case "EFFECT_SPEED_UP_2":
		out = append(out, changeStatWithContext(cat, field, atk, atk, atkSide, "spd", 2, false)...)
	case "EFFECT_SPECIAL_ATTACK_UP_2":
		out = append(out, changeStatWithContext(cat, field, atk, atk, atkSide, "spAtk", 2, false)...)
	case "EFFECT_SPECIAL_DEFENSE_UP_2":
		out = append(out, changeStatWithContext(cat, field, atk, atk, atkSide, "spDef", 2, false)...)
	case "EFFECT_BULK_UP":
		out = append(out, changeStatWithContext(cat, field, atk, atk, atkSide, "atk", 1, false)...)
		out = append(out, changeStatWithContext(cat, field, atk, atk, atkSide, "def", 1, false)...)
	case "EFFECT_CALM_MIND":
		out = append(out, changeStatWithContext(cat, field, atk, atk, atkSide, "spAtk", 1, false)...)
		out = append(out, changeStatWithContext(cat, field, atk, atk, atkSide, "spDef", 1, false)...)
	case "EFFECT_DRAGON_DANCE":
		out = append(out, changeStatWithContext(cat, field, atk, atk, atkSide, "atk", 1, false)...)
		out = append(out, changeStatWithContext(cat, field, atk, atk, atkSide, "spd", 1, false)...)
	case "EFFECT_GROWTH", "EFFECT_ATTACK_SPATK_UP":
		out = append(out, changeStatWithContext(cat, field, atk, atk, atkSide, "atk", 1, false)...)
		out = append(out, changeStatWithContext(cat, field, atk, atk, atkSide, "spAtk", 1, false)...)
	case "EFFECT_COSMIC_POWER":
		out = append(out, changeStatWithContext(cat, field, atk, atk, atkSide, "def", 1, false)...)
		out = append(out, changeStatWithContext(cat, field, atk, atk, atkSide, "spDef", 1, false)...)
	case "EFFECT_QUIVER_DANCE":
		out = append(out, changeStatWithContext(cat, field, atk, atk, atkSide, "spAtk", 1, false)...)
		out = append(out, changeStatWithContext(cat, field, atk, atk, atkSide, "spDef", 1, false)...)
		out = append(out, changeStatWithContext(cat, field, atk, atk, atkSide, "spd", 1, false)...)
	case "EFFECT_SHELL_SMASH":
		// Apply all stat changes first, then check White Herb once so both drops are cleared together.
		out = append(out, changeStatRaw(cat, field, atk, atk, atkSide, "def", -1, false, false)...)
		out = append(out, changeStatRaw(cat, field, atk, atk, atkSide, "spDef", -1, false, false)...)
		out = append(out, changeStatRaw(cat, field, atk, atk, atkSide, "atk", 2, false, false)...)
		out = append(out, changeStatRaw(cat, field, atk, atk, atkSide, "spAtk", 2, false, false)...)
		out = append(out, changeStatRaw(cat, field, atk, atk, atkSide, "spd", 2, false, false)...)
		out = append(out, TryTriggerWhiteHerb(cat, atk, atkSide)...)
	case "EFFECT_MORNING_SUN", "EFFECT_SYNTHESIS", "EFFECT_MOONLIGHT":
		if atk.HP >= atk.MaxHP {
			out = append(out, Event{Kind: "heal", Side: atkSide, HPAfter: atk.HP, Text: fmt.Sprintf("¡%s ya tiene todos sus PS!", atk.EffectiveName())})
		} else {
			heal := max(1, atk.MaxHP/2)
			if field != nil {
				switch field.Weather {
				case "sun":
					heal = max(1, (atk.MaxHP*2)/3)
				case "rain", "sand", "hail":
					heal = max(1, atk.MaxHP/4)
				}
			}
			atk.HP = min(atk.MaxHP, atk.HP+heal)
			out = append(out, Event{Kind: "heal", Side: atkSide, HPAfter: atk.HP, Text: fmt.Sprintf("¡%s recuperó PS!", atk.EffectiveName())})
		}
	case "EFFECT_ROOST":
		if atk.HP >= atk.MaxHP {
			out = append(out, Event{Kind: "heal", Side: atkSide, HPAfter: atk.HP, Text: fmt.Sprintf("¡%s ya tiene todos sus PS!", atk.EffectiveName())})
		} else {
			atk.HP = min(atk.MaxHP, atk.HP+max(1, atk.MaxHP/2))
			atk.Roosted = true
			out = append(out, Event{Kind: "heal", Side: atkSide, HPAfter: atk.HP, Text: fmt.Sprintf("¡%s se posó y recuperó PS!", atk.EffectiveName())})
		}
	case "EFFECT_RESTORE_HP", "EFFECT_SOFTBOILED":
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
			if !subBlocksOpp {
				out = append(out, applyMoveEffectToken(cat, field, def, atk, defSide, atkSide, mv.StatusEffect, true, rng)...)
			}
		} else if mv.AdditionalEffect != "" {
			tgt, tSide := def, defSide
			fromOpp := true
			if mv.AdditionalSelf {
				tgt, tSide = atk, atkSide
				fromOpp = false
			}
			if !fromOpp || !subBlocksOpp {
				out = append(out, applyMoveEffectToken(cat, field, tgt, atk, tSide, atkSide, mv.AdditionalEffect, fromOpp, rng)...)
			}
		}
	}
	return out
}

func applyOpponentStatDrop(cat *gamedata.Catalog, field *BattleField, atk, def *Combatant, defSide, stat string, delta int, subBlocksOpp bool) []Event {
	if subBlocksOpp {
		return []Event{{Kind: "status", Side: defSide, Text: "No tuvo efecto."}}
	}
	return changeStatWithContext(cat, field, atk, def, defSide, stat, delta, true)
}

func resolvePostHitEffects(cat *gamedata.Catalog, field *BattleField, atk, def *Combatant, atkSide, defSide string, mv gamedata.Move, mvID string, directDmg int, anyHit bool, lastEff float64, rng *rand.Rand) []Event {
	var events []Event

	if mv.AdditionalEffect == "MOVE_EFFECT_RECHARGE" && anyHit && atk.HP > 0 {
		atk.MustRecharge = true
	}

	if directDmg > 0 && hasHoldEffect(cat, def, "HOLD_EFFECT_AIR_BALLOON") {
		def.HeldItemID = ""
		events = append(events, Event{Kind: "status", Side: defSide, Text: fmt.Sprintf("¡El Globo Helio de %s explotó!", def.EffectiveName())})
	}
	if directDmg > 0 && lastEff >= 2.0 && def.HP > 0 && hasHoldEffect(cat, def, "HOLD_EFFECT_WEAKNESS_POLICY") {
		def.HeldItemID = ""
		events = append(events, Event{Kind: "stat", Side: defSide, Text: fmt.Sprintf("¡El Seguro Debilidad de %s se activó!", def.EffectiveName())})
		events = append(events, changeStatWithContext(cat, field, nil, def, defSide, "atk", 2, false)...)
		events = append(events, changeStatWithContext(cat, field, nil, def, defSide, "spAtk", 2, false)...)
	}

	if mv.Effect == "EFFECT_KNOCK_OFF" && directDmg > 0 && CanKnockOffItem(cat, def) {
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
	if mv.Effect == "EFFECT_RAPID_SPIN" && anyHit && atk.HP > 0 {
		if sc := field.Side(atkSide); sc != nil {
			sc.StealthRock, sc.Spikes, sc.ToxicSpikes, sc.StickyWeb = false, 0, 0, false
		}
		atk.LeechSeeded = false
		events = append(events, changeStatWithContext(cat, field, atk, atk, atkSide, "spd", 1, false)...)
	}

	atkAb := atk.EffectiveAbility()
	magicGuard := atkAb == "ABILITY_MAGIC_GUARD"
	sheerForce := atkAb == "ABILITY_SHEER_FORCE" && sheerForceApplies(mv)

	if mv.MakesContact && directDmg > 0 && atk.HP > 0 {
		defAb := def.EffectiveAbility()
		if !magicGuard && (defAb == "ABILITY_ROUGH_SKIN" || defAb == "ABILITY_IRON_BARBS") {
			chip := max(1, atk.MaxHP/8)
			atk.HP = max(0, atk.HP-chip)
			events = append(events, Event{Kind: "damage", Side: atkSide, HPAfter: atk.HP, Text: fmt.Sprintf("¡%s se hirió con %s de %s!", atk.EffectiveName(), cat.AbilityName(defAb), def.EffectiveName())})
		}
		if !magicGuard && atk.HP > 0 && hasHoldEffect(cat, def, "HOLD_EFFECT_ROCKY_HELMET") {
			chip := max(1, atk.MaxHP/6)
			atk.HP = max(0, atk.HP-chip)
			events = append(events, Event{Kind: "damage", Side: atkSide, HPAfter: atk.HP, Text: fmt.Sprintf("¡%s se dañó con el Casco Dentado!", atk.EffectiveName())})
		}
		if atk.HP > 0 && def.HP > 0 {
			switch defAb {
			case "ABILITY_STATIC":
				if rng.Intn(100) < 30 {
					events = append(events, applyMoveEffectToken(cat, field, atk, def, atkSide, defSide, "MOVE_EFFECT_PARALYSIS", true, rng)...)
				}
			case "ABILITY_FLAME_BODY":
				if rng.Intn(100) < 30 {
					events = append(events, applyMoveEffectToken(cat, field, atk, def, atkSide, defSide, "MOVE_EFFECT_BURN", true, rng)...)
				}
			case "ABILITY_POISON_POINT":
				if rng.Intn(100) < 30 {
					events = append(events, applyMoveEffectToken(cat, field, atk, def, atkSide, defSide, "MOVE_EFFECT_POISON", true, rng)...)
				}
			}
		}
	}

	if mv.Effect == "EFFECT_EXPLOSION" || mv.SelfDestruct {
		atk.HP = 0
		events = append(events, Event{Kind: "damage", Side: atkSide, HPAfter: 0, Text: fmt.Sprintf("¡%s se debilitó por la explosión!", atk.EffectiveName())})
	}
	if mv.Effect == "EFFECT_ABSORB" && directDmg > 0 && atk.HP > 0 && atk.HP < atk.MaxHP {
		pct := mv.AbsorbPct
		if pct <= 0 {
			pct = 50
		}
		heal := max(1, (directDmg*pct)/100)
		atk.HP = min(atk.MaxHP, atk.HP+heal)
		events = append(events, Event{Kind: "heal", Side: atkSide, HPAfter: atk.HP, Text: fmt.Sprintf("¡%s absorbió energía!", atk.EffectiveName())})
	}
	if directDmg > 0 && atk.HP > 0 && atk.HP < atk.MaxHP && hasHoldEffect(cat, atk, "HOLD_EFFECT_SHELL_BELL") {
		heal := max(1, directDmg/8)
		atk.HP = min(atk.MaxHP, atk.HP+heal)
		events = append(events, Event{Kind: "heal", Side: atkSide, HPAfter: atk.HP, Text: fmt.Sprintf("¡%s recuperó PS gracias al Cascabel Concha!", atk.EffectiveName())})
	}
	if mv.Effect == "EFFECT_STRUGGLE" && atk.HP > 0 {
		recoil := max(1, atk.MaxHP/4)
		atk.HP = max(0, atk.HP-recoil)
		events = append(events, Event{Kind: "damage", Side: atkSide, HPAfter: atk.HP, Text: fmt.Sprintf("¡%s se dañó por el retroceso!", atk.EffectiveName())})
	} else if !magicGuard && (mv.Effect == "EFFECT_RECOIL" || mv.RecoilPct > 0) && directDmg > 0 && atk.HP > 0 && atkAb != "ABILITY_ROCK_HEAD" {
		pct := mv.RecoilPct
		if pct <= 0 {
			pct = 25
		}
		recoil := max(1, (directDmg*pct)/100)
		atk.HP = max(0, atk.HP-recoil)
		events = append(events, Event{Kind: "damage", Side: atkSide, HPAfter: atk.HP, Text: fmt.Sprintf("¡%s también se hirió por el retroceso!", atk.EffectiveName())})
	}
	if !magicGuard && !sheerForce && atk.HP > 0 && anyHit && hasHoldEffect(cat, atk, "HOLD_EFFECT_LIFE_ORB") {
		orbDmg := max(1, atk.MaxHP/10)
		atk.HP = max(0, atk.HP-orbDmg)
		events = append(events, Event{Kind: "damage", Side: atkSide, HPAfter: atk.HP, Text: fmt.Sprintf("¡%s perdió PS por la Vidasfera!", atk.EffectiveName())})
	}

	if !sheerForce && mv.AdditionalEffect != "" && mv.AdditionalEffect != "MOVE_EFFECT_RECHARGE" && mv.AdditionalChance > 0 {
		chance := mv.AdditionalChance
		if atkAb == "ABILITY_SERENE_GRACE" {
			chance = min(100, chance*2)
		}
		if rng.Intn(100) < chance {
			if mv.AdditionalSelf {
				if atk.HP > 0 {
					events = append(events, applyMoveEffectToken(cat, field, atk, def, atkSide, defSide, mv.AdditionalEffect, false, rng)...)
				}
			} else if def.HP > 0 && directDmg > 0 && (def.SubstituteHP <= 0 || bypassesSubstitute(atk, mvID)) {
				events = append(events, applyMoveEffectToken(cat, field, def, atk, defSide, atkSide, mv.AdditionalEffect, true, rng)...)
			}
		}
	}
	if directDmg > 0 && def.HP == 0 && atk.HP > 0 && atkAb == "ABILITY_MOXIE" {
		evs := changeStatWithContext(cat, field, atk, atk, atkSide, "atk", 1, false)
		if len(evs) > 0 {
			evs[0].Text = fmt.Sprintf("¡Autoestima de %s! %s", atk.EffectiveName(), evs[0].Text)
		}
		events = append(events, evs...)
	}
	if mv.Effect == "EFFECT_HIT_ESCAPE" && anyHit && atk.HP > 0 {
		atk.PendingPivot = true
	}
	return events
}

func applyMoveEffectToken(cat *gamedata.Catalog, field *BattleField, target, self *Combatant, tSide, sSide, token string, fromOpponent bool, rng *rand.Rand) []Event {
	switch token {
	case "MOVE_EFFECT_BURN":
		if target.Status != "none" || hasType(target, "TYPE_FIRE") {
			return nil
		}
		target.Status = "brn"
		return []Event{{Kind: "status", Side: tSide, Text: fmt.Sprintf("¡%s se ha quemado!", target.EffectiveName())}}
	case "MOVE_EFFECT_PARALYSIS":
		if target.Status != "none" || hasType(target, "TYPE_ELECTRIC") {
			return nil
		}
		target.Status = "par"
		return []Event{{Kind: "status", Side: tSide, Text: fmt.Sprintf("¡%s está paralizado!", target.EffectiveName())}}
	case "MOVE_EFFECT_POISON":
		if target.Status != "none" || hasType(target, "TYPE_POISON") || hasType(target, "TYPE_STEEL") {
			return nil
		}
		target.Status = "psn"
		return []Event{{Kind: "status", Side: tSide, Text: fmt.Sprintf("¡%s fue envenenado!", target.EffectiveName())}}
	case "MOVE_EFFECT_TOXIC":
		if target.Status != "none" || hasType(target, "TYPE_POISON") || hasType(target, "TYPE_STEEL") {
			return nil
		}
		target.Status = "tox"
		target.ToxicTurns = 1
		return []Event{{Kind: "status", Side: tSide, Text: fmt.Sprintf("¡%s fue gravemente envenenado!", target.EffectiveName())}}
	case "MOVE_EFFECT_FREEZE", "MOVE_EFFECT_FREEZE_OR_FROSTBITE":
		if target.Status != "none" || hasType(target, "TYPE_ICE") {
			return nil
		}
		target.Status = "frz"
		return []Event{{Kind: "status", Side: tSide, Text: fmt.Sprintf("¡%s se ha congelado!", target.EffectiveName())}}
	case "MOVE_EFFECT_SLEEP":
		if target.Status != "none" || target.EffectiveAbility() == "ABILITY_INSOMNIA" || target.EffectiveAbility() == "ABILITY_VITAL_SPIRIT" {
			return nil
		}
		if field != nil && (field.Terrain == "electric" || field.Terrain == "misty") && isGrounded(target) {
			return nil
		}
		target.Status = "slp"
		target.SleepTurns = 1 + rng.Intn(3)
		return []Event{{Kind: "status", Side: tSide, Text: fmt.Sprintf("¡%s se ha quedado dormido!", target.EffectiveName())}}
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
		return []Event{{Kind: "status", Side: tSide, Text: fmt.Sprintf("¡%s se confundió!", target.EffectiveName())}}
	case "MOVE_EFFECT_ATK_MINUS_1":
		return changeStatWithContext(cat, field, self, target, tSide, "atk", -1, fromOpponent)
	case "MOVE_EFFECT_ATK_MINUS_2":
		return changeStatWithContext(cat, field, self, target, tSide, "atk", -2, fromOpponent)
	case "MOVE_EFFECT_DEF_MINUS_1":
		return changeStatWithContext(cat, field, self, target, tSide, "def", -1, fromOpponent)
	case "MOVE_EFFECT_DEF_MINUS_2":
		return changeStatWithContext(cat, field, self, target, tSide, "def", -2, fromOpponent)
	case "MOVE_EFFECT_SPD_MINUS_1":
		return changeStatWithContext(cat, field, self, target, tSide, "spd", -1, fromOpponent)
	case "MOVE_EFFECT_SP_ATK_MINUS_1":
		return changeStatWithContext(cat, field, self, target, tSide, "spAtk", -1, fromOpponent)
	case "MOVE_EFFECT_SP_ATK_MINUS_2":
		return changeStatWithContext(cat, field, self, target, tSide, "spAtk", -2, fromOpponent)
	case "MOVE_EFFECT_SP_DEF_MINUS_1":
		return changeStatWithContext(cat, field, self, target, tSide, "spDef", -1, fromOpponent)
	case "MOVE_EFFECT_SP_DEF_MINUS_2":
		return changeStatWithContext(cat, field, self, target, tSide, "spDef", -2, fromOpponent)
	case "MOVE_EFFECT_ACC_MINUS_1":
		return changeStatWithContext(cat, field, self, target, tSide, "acc", -1, fromOpponent)
	case "MOVE_EFFECT_ATK_PLUS_1":
		return changeStatWithContext(cat, field, self, self, sSide, "atk", 1, false)
	case "MOVE_EFFECT_DEF_PLUS_1":
		return changeStatWithContext(cat, field, self, self, sSide, "def", 1, false)
	case "MOVE_EFFECT_SPD_PLUS_1":
		return changeStatWithContext(cat, field, self, self, sSide, "spd", 1, false)
	case "MOVE_EFFECT_SP_ATK_PLUS_1":
		return changeStatWithContext(cat, field, self, self, sSide, "spAtk", 1, false)
	}
	return nil
}

func changeStatWithField(field *BattleField, c *Combatant, side, stat string, delta int, fromOpponent bool) Event {
	evs := changeStatWithContext(nil, field, nil, c, side, stat, delta, fromOpponent)
	if len(evs) == 0 {
		return Event{Kind: "stat", Side: side}
	}
	return evs[0]
}

func changeStatWithContext(cat *gamedata.Catalog, field *BattleField, attacker, c *Combatant, side, stat string, delta int, fromOpponent bool) []Event {
	return changeStatRaw(cat, field, attacker, c, side, stat, delta, fromOpponent, true)
}

func changeStatRaw(cat *gamedata.Catalog, field *BattleField, attacker, c *Combatant, side, stat string, delta int, fromOpponent bool, triggerWhiteHerb bool) []Event {
	if c == nil {
		return nil
	}
	if c.EffectiveAbility() == "ABILITY_CONTRARY" {
		delta = -delta
	}
	if fromOpponent && delta < 0 {
		ab := effectiveDefAbility(attacker, c)
		if ab == "ABILITY_CLEAR_BODY" || ab == "ABILITY_WHITE_SMOKE" || ab == "ABILITY_FULL_METAL_BODY" {
			return []Event{{Kind: "stat", Side: side, Text: fmt.Sprintf("¡Cuerpo Puro evitó que bajen las estadísticas de %s!", c.EffectiveName())}}
		}
		if field != nil {
			if sc := field.Side(side); sc != nil && sc.MistTurns > 0 {
				return []Event{{Kind: "stat", Side: side, Text: fmt.Sprintf("¡La Neblina protegió las estadísticas de %s!", c.EffectiveName())}}
			}
		}
	}
	ev := changeStat(c, side, stat, delta)
	out := []Event{ev}
	if fromOpponent && delta < 0 {
		switch c.EffectiveAbility() {
		case "ABILITY_DEFIANT":
			boostEvs := changeStatRaw(cat, field, nil, c, side, "atk", 2, false, false)
			if len(boostEvs) > 0 {
				boostEvs[0].Text = fmt.Sprintf("¡Competitivo de %s! %s", c.EffectiveName(), boostEvs[0].Text)
			}
			out = append(out, boostEvs...)
		case "ABILITY_COMPETITIVE":
			boostEvs := changeStatRaw(cat, field, nil, c, side, "spAtk", 2, false, false)
			if len(boostEvs) > 0 {
				boostEvs[0].Text = fmt.Sprintf("¡Tenacidad de %s! %s", c.EffectiveName(), boostEvs[0].Text)
			}
			out = append(out, boostEvs...)
		}
	}
	if triggerWhiteHerb && delta < 0 {
		out = append(out, TryTriggerWhiteHerb(cat, c, side)...)
	}
	return out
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
