package battle

import (
	"fmt"
	"math/rand"

	"github.com/F4nk1/pokemno/backend/internal/gamedata"
)

// PlayerGoesFirst determines turn order by priority -> effective speed -> random tie-break.
func PlayerGoesFirst(cat *gamedata.Catalog, player, opp *Combatant, pMv, oMv gamedata.Move, rng *rand.Rand) bool {
	return PlayerGoesFirstWithField(cat, nil, player, opp, pMv, oMv, rng)
}

// PlayerGoesFirstWithField accounts for Prankster priority, Tailwind, weather speed abilities, and Trick Room.
func PlayerGoesFirstWithField(cat *gamedata.Catalog, field *BattleField, player, opp *Combatant, pMv, oMv gamedata.Move, rng *rand.Rand) bool {
	pPrio := pMv.Priority
	oPrio := oMv.Priority
	if pMv.Category == "status" && player.EffectiveAbility() == "ABILITY_PRANKSTER" {
		pPrio++
	}
	if oMv.Category == "status" && opp.EffectiveAbility() == "ABILITY_PRANKSTER" {
		oPrio++
	}
	if pPrio != oPrio {
		return pPrio > oPrio
	}
	pQC := hasHoldEffect(cat, player, "HOLD_EFFECT_QUICK_CLAW") && rng.Intn(100) < 20
	oQC := hasHoldEffect(cat, opp, "HOLD_EFFECT_QUICK_CLAW") && rng.Intn(100) < 20
	if pQC != oQC {
		return pQC
	}
	pSpd := int(float64(player.EffectiveSpeed(cat)) * FieldSpeedModifier(field, player, "player"))
	oSpd := int(float64(opp.EffectiveSpeed(cat)) * FieldSpeedModifier(field, opp, "opponent"))
	if pSpd != oSpd {
		if field != nil && field.TrickRoomTurns > 0 {
			return pSpd < oSpd
		}
		return pSpd > oSpd
	}
	return rng.Intn(2) == 0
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
	if atk.MustRecharge {
		atk.MustRecharge = false
		atk.ProtectStreak = 0
		return []Event{{Kind: "status", Side: atkSide, Text: fmt.Sprintf("¡%s necesita recargar energías!", atk.EffectiveName())}}
	}

	isChargingSecondTurn := false
	if atk.ChargingMoveID != "" {
		isChargingSecondTurn = true
		if cat != nil {
			if cmv, ok := cat.Moves[atk.ChargingMoveID]; ok {
				mv = cmv
			}
		}
	} else if atk.EncoreTurns > 0 && atk.EncoreMoveID != "" {
		if cat != nil {
			if emv, ok := cat.Moves[atk.EncoreMoveID]; ok {
				mv = emv
			}
		}
	}

	canAct, statusEvs := CanActThisTurn(atk, atkSide, rng)
	events = append(events, statusEvs...)
	if !canAct || atk.HP <= 0 {
		atk.ProtectStreak = 0
		atk.ChargingMoveID = ""
		atk.SemiInvulnState = ""
		events = append(events, TryTriggerBerry(cat, atk, atkSide)...)
		return events
	}

	if mv.Effect != "EFFECT_PROTECT" {
		atk.ProtectStreak = 0
	}

	mvID := resolveMoveID(cat, mv)
	if isChargingSecondTurn {
		atk.ChargingMoveID = ""
		atk.SemiInvulnState = ""
	} else if isTwoTurnMove(mv) {
		skipCharge := mv.Effect == "EFFECT_SOLAR_BEAM" && field != nil && field.Weather == "sun"
		if !skipCharge && hasHoldEffect(cat, atk, "HOLD_EFFECT_POWER_HERB") {
			atk.HeldItemID = ""
			events = append(events, Event{Kind: "status", Side: atkSide, Text: fmt.Sprintf("¡%s cargó energía al instante con su Hierba Única!", atk.EffectiveName())})
			skipCharge = true
		}
		if !skipCharge {
			atk.ChargingMoveID = mvID
			atk.SemiInvulnState = semiInvulnStateForMove(mvID)
			if mvID != "" {
				atk.LastUsedMoveID = mvID
			}
			events = append(events, Event{Kind: "status_move", Side: atkSide, MoveType: mv.Type, Text: chargeMessageForMove(atk, mvID, mv)})
			if mvID == "MOVE_SKULL_BASH" {
				events = append(events, changeStatWithContext(cat, field, atk, atk, atkSide, "def", 1, false)...)
			}
			return events
		}
	}

	if mvID != "" {
		atk.LastUsedMoveID = mvID
	}

	if blocked, evs := checkPreMoveBlocks(cat, atk, def, atkSide, defSide, mv, mvID, rng); blocked {
		return append(events, evs...)
	}

	if targetsOpponent(mv) && isGroundImmuneByItem(cat, def, mv) {
		return append(events, Event{Kind: "damage", Side: defSide, HPAfter: def.HP, MaxHP: def.MaxHP, Effectiveness: -1, Text: fmt.Sprintf("¡%s usó %s, pero %s flota gracias a su Globo Helio!", atk.EffectiveName(), mv.Name, def.EffectiveName())})
	}

	if targetsOpponent(mv) && isAbilityImmuneForAttack(atk, def, mv) {
		return append(events, resolveAbilityImmunity(cat, field, atk, def, defSide, mv)...)
	}

	if mv.Effect == "EFFECT_LEVEL_DAMAGE" || mv.Effect == "EFFECT_FIXED_DAMAGE_ARG" || mv.Effect == "EFFECT_FIXED_HP_DAMAGE" || mv.Effect == "EFFECT_OHKO" {
		events = append(events, resolveFixedDamageMove(cat, atk, def, defSide, mv, mvID)...)
		events = append(events, TryTriggerBerry(cat, def, defSide)...)
		return events
	}

	if mv.Power <= 0 {
		events = append(events, Event{Kind: "status_move", Side: atkSide, MoveType: mv.Type, MoveCategory: "status", Text: fmt.Sprintf("¡%s usó %s!", atk.EffectiveName(), mv.Name)})
		if handled, fEvs := ApplyFieldMoveEffectWithCatalog(cat, field, atk, def, atkSide, defSide, mv); handled {
			return append(events, fEvs...)
		}
		events = append(events, applyMovePrimaryEffect(cat, field, atk, def, atkSide, defSide, mv, mvID, rng)...)
		events = append(events, TryTriggerBerry(cat, def, defSide)...)
		events = append(events, TryTriggerBerry(cat, atk, atkSide)...)
		return events
	}

	directDmg, anyHit, lastEff, dmgEvs, immune := resolveDamagingHits(cat, field, atk, def, defSide, mv, mvID, rng)
	events = append(events, dmgEvs...)
	if immune {
		if mv.Effect == "EFFECT_EXPLOSION" || mv.SelfDestruct {
			atk.HP = 0
			events = append(events, Event{Kind: "damage", Side: atkSide, HPAfter: 0, Text: fmt.Sprintf("¡%s se debilitó por la explosión!", atk.EffectiveName())})
		}
		return events
	}

	if mv.Effect != "EFFECT_KNOCK_OFF" && directDmg > 0 {
		events = append(events, TryTriggerBerry(cat, def, defSide)...)
	}

	events = append(events, resolvePostHitEffects(cat, field, atk, def, atkSide, defSide, mv, mvID, directDmg, anyHit, lastEff, rng)...)
	events = append(events, TryTriggerBerry(cat, def, defSide)...)
	events = append(events, TryTriggerBerry(cat, atk, atkSide)...)
	return events
}

func targetsOpponent(mv gamedata.Move) bool {
	switch mv.Target {
	case "TARGET_USER", "TARGET_ALLY", "TARGET_USER_AND_ALLY", "TARGET_USER_OR_ALLY", "TARGET_FIELD", "TARGET_OPPONENTS_FIELD":
		return false
	default:
		return true
	}
}

func isAbilityImmuneForMove(def *Combatant, mv gamedata.Move) bool {
	return isAbilityImmuneForAttack(nil, def, mv)
}

func isAbilityImmuneForAttack(atk, def *Combatant, mv gamedata.Move) bool {
	ab := effectiveDefAbility(atk, def)
	if ab == "" {
		return false
	}
	immune := false
	switch ab {
	case "ABILITY_LEVITATE", "ABILITY_EARTH_EATER":
		immune = mv.Type == "TYPE_GROUND"
	case "ABILITY_FLASH_FIRE":
		immune = mv.Type == "TYPE_FIRE"
	case "ABILITY_WATER_ABSORB", "ABILITY_DRY_SKIN", "ABILITY_STORM_DRAIN":
		immune = mv.Type == "TYPE_WATER"
	case "ABILITY_VOLT_ABSORB", "ABILITY_LIGHTNING_ROD", "ABILITY_MOTOR_DRIVE":
		immune = mv.Type == "TYPE_ELECTRIC"
	case "ABILITY_SAP_SIPPER":
		immune = mv.Type == "TYPE_GRASS"
	}
	if !immune {
		return false
	}
	// Levitate grants immunity to Ground damaging/OHKO moves, not non-damaging Ground status moves (e.g. Sand Attack).
	if ab == "ABILITY_LEVITATE" && mv.Power <= 0 && mv.Effect != "EFFECT_OHKO" {
		return false
	}
	return true
}

func checkPreMoveBlocks(cat *gamedata.Catalog, atk, def *Combatant, atkSide, defSide string, mv gamedata.Move, mvID string, rng *rand.Rand) (bool, []Event) {
	if mv.Category == "status" {
		if atk.TauntTurns > 0 {
			return true, []Event{{Kind: "miss", Side: atkSide, Text: fmt.Sprintf("¡%s no puede usar %s debido a la Mofa!", atk.EffectiveName(), mv.Name)}}
		}
		if hasHoldEffect(cat, atk, "HOLD_EFFECT_ASSAULT_VEST") {
			return true, []Event{{Kind: "miss", Side: atkSide, Text: fmt.Sprintf("¡El Chaleco Asalto impide a %s usar %s!", atk.EffectiveName(), mv.Name)}}
		}
	}
	if mv.Category == "status" && atk.EffectiveAbility() == "ABILITY_PRANKSTER" && targetsOpponent(mv) && hasType(def, "TYPE_DARK") {
		return true, []Event{{Kind: "miss", Side: defSide, Text: fmt.Sprintf("¡%s usó %s, pero no afectó a %s!", atk.EffectiveName(), mv.Name, def.EffectiveName())}}
	}
	if targetsOpponent(mv) && isPowderMove(mv) && (hasType(def, "TYPE_GRASS") || effectiveDefAbility(atk, def) == "ABILITY_OVERCOAT" || hasHoldEffect(cat, def, "HOLD_EFFECT_SAFETY_GOGGLES")) {
		return true, []Event{{Kind: "miss", Side: defSide, Text: fmt.Sprintf("¡%s usó %s, pero no afectó a %s!", atk.EffectiveName(), mv.Name, def.EffectiveName())}}
	}
	if mv.Effect == "EFFECT_PROTECT" {
		denom := 1
		for i := 0; i < min(atk.ProtectStreak, 6); i++ {
			denom *= 3
		}
		if denom == 1 || rng.Intn(denom) == 0 {
			atk.Protected = true
			atk.ProtectStreak++
			return true, []Event{{Kind: "status_move", Side: atkSide, Text: fmt.Sprintf("¡%s se protegió!", atk.EffectiveName())}}
		}
		atk.Protected = false
		atk.ProtectStreak = 0
		return true, []Event{{Kind: "miss", Side: atkSide, Text: fmt.Sprintf("¡%s usó %s, pero falló!", atk.EffectiveName(), mv.Name)}}
	}
	if targetsOpponent(mv) && def.SemiInvulnState != "" {
		if okHit, _ := canHitSemiInvuln(atk, def, mv, mvID); !okHit {
			return true, []Event{{Kind: "miss", Side: defSide, Text: fmt.Sprintf("¡%s usó %s, pero %s evitó el ataque!", atk.EffectiveName(), mv.Name, def.EffectiveName())}}
		}
	}
	if def.Protected && targetsOpponent(mv) {
		return true, []Event{{Kind: "miss", Side: defSide, Text: fmt.Sprintf("¡%s usó %s, pero %s se protegió!", atk.EffectiveName(), mv.Name, def.EffectiveName())}}
	}
	if mv.Effect == "EFFECT_OHKO" {
		if effectiveDefAbility(atk, def) == "ABILITY_STURDY" {
			return true, []Event{{Kind: "damage", Side: defSide, HPAfter: def.HP, MaxHP: def.MaxHP, Text: fmt.Sprintf("¡%s usó %s, pero Robustez de %s lo anuló!", atk.EffectiveName(), mv.Name, def.EffectiveName())}}
		}
		if mv.Type == "TYPE_ICE" && hasType(def, "TYPE_ICE") {
			return true, []Event{{Kind: "damage", Side: defSide, HPAfter: def.HP, MaxHP: def.MaxHP, Effectiveness: -1, Text: fmt.Sprintf("¡%s usó %s! No afectó a %s.", atk.EffectiveName(), mv.Name, def.EffectiveName())}}
		}
		if isGroundImmuneByItem(cat, def, mv) || (cat != nil && cat.TypeEffectiveness(mv.Type, def.EffectiveTypes()) == 0) {
			return true, []Event{{Kind: "damage", Side: defSide, HPAfter: def.HP, MaxHP: def.MaxHP, Effectiveness: -1, Text: fmt.Sprintf("¡%s usó %s! No afectó al rival.", atk.EffectiveName(), mv.Name)}}
		}
	}
	if !CheckAccuracyWithCatalog(cat, atk, def, mv, rng) {
		return true, []Event{{Kind: "miss", Side: defSide, Text: fmt.Sprintf("¡El ataque de %s falló!", atk.EffectiveName())}}
	}
	return false, nil
}

func resolveAbilityImmunity(cat *gamedata.Catalog, field *BattleField, atk, def *Combatant, defSide string, mv gamedata.Move) []Event {
	ab := def.EffectiveAbility()
	abName := cat.AbilityName(ab)
	switch ab {
	case "ABILITY_FLASH_FIRE":
		def.FlashFireBoost = true
		return []Event{{Kind: "status", Side: defSide, HPAfter: def.HP, Text: fmt.Sprintf("¡Absorbe Fuego de %s absorbió %s y potenció sus ataques de tipo Fuego!", def.EffectiveName(), mv.Name)}}
	case "ABILITY_WATER_ABSORB", "ABILITY_VOLT_ABSORB", "ABILITY_EARTH_EATER", "ABILITY_DRY_SKIN":
		if def.HP < def.MaxHP {
			heal := max(1, def.MaxHP/4)
			def.HP = min(def.MaxHP, def.HP+heal)
			return []Event{{Kind: "heal", Side: defSide, HPAfter: def.HP, Text: fmt.Sprintf("¡%s recuperó PS gracias a %s!", def.EffectiveName(), abName)}}
		}
	case "ABILITY_LIGHTNING_ROD", "ABILITY_STORM_DRAIN":
		evs := changeStatWithContext(cat, field, nil, def, defSide, "spAtk", 1, false)
		return append([]Event{{Kind: "stat", Side: defSide, HPAfter: def.HP, Text: fmt.Sprintf("¡%s de %s anuló %s!", abName, def.EffectiveName(), mv.Name)}}, evs...)
	case "ABILITY_MOTOR_DRIVE":
		evs := changeStatWithContext(cat, field, nil, def, defSide, "spd", 1, false)
		return append([]Event{{Kind: "stat", Side: defSide, HPAfter: def.HP, Text: fmt.Sprintf("¡%s de %s anuló %s!", abName, def.EffectiveName(), mv.Name)}}, evs...)
	case "ABILITY_SAP_SIPPER":
		evs := changeStatWithContext(cat, field, nil, def, defSide, "atk", 1, false)
		return append([]Event{{Kind: "stat", Side: defSide, HPAfter: def.HP, Text: fmt.Sprintf("¡%s de %s anuló %s!", abName, def.EffectiveName(), mv.Name)}}, evs...)
	}
	return []Event{{Kind: "damage", Side: defSide, HPAfter: def.HP, Text: fmt.Sprintf("¡%s usó %s, pero %s de %s lo anuló!", atk.EffectiveName(), mv.Name, abName, def.EffectiveName())}}
}

func resolveFixedDamageMove(cat *gamedata.Catalog, atk, def *Combatant, defSide string, mv gamedata.Move, mvID string) []Event {
	eff := cat.TypeEffectiveness(mv.Type, def.EffectiveTypes())
	if eff == 0 || isGroundImmuneByItem(cat, def, mv) {
		return []Event{{Kind: "damage", Side: defSide, HPAfter: def.HP, MaxHP: def.MaxHP, MoveType: mv.Type, MoveCategory: mv.Category, Effectiveness: -1, Text: fmt.Sprintf("¡%s usó %s! No afectó al rival.", atk.EffectiveName(), mv.Name)}}
	}
	dmg := atk.Level
	text := fmt.Sprintf("¡%s usó %s!", atk.EffectiveName(), mv.Name)
	if mv.Effect == "EFFECT_OHKO" {
		if effectiveDefAbility(atk, def) == "ABILITY_STURDY" || (mv.Type == "TYPE_ICE" && hasType(def, "TYPE_ICE")) || atk.Level < def.Level {
			return []Event{{Kind: "miss", Side: defSide, HPAfter: def.HP, MaxHP: def.MaxHP, Text: fmt.Sprintf("¡%s usó %s, pero no tuvo efecto!", atk.EffectiveName(), mv.Name)}}
		}
		dmg = def.HP
		text = fmt.Sprintf("¡%s usó %s! ¡Un golpe fulminante!", atk.EffectiveName(), mv.Name)
	} else if mv.Effect == "EFFECT_FIXED_HP_DAMAGE" && mv.FixedDamage > 0 {
		dmg = mv.FixedDamage
	} else if mv.Effect == "EFFECT_FIXED_DAMAGE_ARG" && mv.Power > 0 {
		dmg = mv.Power
	}
	if def.SubstituteHP > 0 && !bypassesSubstitute(atk, mvID) {
		def.SubstituteHP = max(0, def.SubstituteHP-dmg)
		evs := []Event{{Kind: "damage", Side: defSide, HPAfter: def.HP, MaxHP: def.MaxHP, MoveType: mv.Type, MoveCategory: mv.Category, Text: text + " ¡El sustituto absorbió el golpe!"}}
		if def.SubstituteHP == 0 {
			evs = append(evs, Event{Kind: "status", Side: defSide, Text: fmt.Sprintf("¡El sustituto de %s se rompió!", def.EffectiveName())})
		}
		return evs
	}
	if effectiveDefAbility(atk, def) == "ABILITY_DISGUISE" && !def.DisguiseBusted {
		def.DisguiseBusted = true
		chip := max(1, def.MaxHP/8)
		def.HP = max(0, def.HP-chip)
		return []Event{
			{Kind: "damage", Side: defSide, HPAfter: def.HP, MaxHP: def.MaxHP, MoveType: mv.Type, MoveCategory: mv.Category, Text: text},
			{Kind: "status", Side: defSide, HPAfter: def.HP, Text: fmt.Sprintf("¡El disfraz de %s absorbió el golpe y se rompió!", def.EffectiveName())},
		}
	}
	def.HP = max(0, def.HP-dmg)
	evs := []Event{{Kind: "damage", Side: defSide, HPAfter: def.HP, MaxHP: def.MaxHP, MoveType: mv.Type, MoveCategory: mv.Category, Text: text}}
	if dmg > 0 && hasHoldEffect(cat, def, "HOLD_EFFECT_AIR_BALLOON") {
		def.HeldItemID = ""
		evs = append(evs, Event{Kind: "status", Side: defSide, Text: fmt.Sprintf("¡El Globo Helio de %s explotó!", def.EffectiveName())})
	}
	return evs
}

func resolveDamagingHits(cat *gamedata.Catalog, field *BattleField, atk, def *Combatant, defSide string, mv gamedata.Move, mvID string, rng *rand.Rand) (int, bool, float64, []Event, bool) {
	hits := 1
	if mv.StrikeCount >= 2 {
		hits = mv.StrikeCount
	} else if mv.Effect == "EFFECT_DOUBLE_HIT" {
		hits = 2
	} else if mv.Effect == "EFFECT_MULTI_HIT" || mv.MultiHit {
		if atk.EffectiveAbility() == "ABILITY_SKILL_LINK" {
			hits = 5
		} else {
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
	}

	var events []Event
	directDmg := 0
	actualHits := 0
	lastEff := 1.0
	anyCrit := false
	sturdied := false
	sashed := false
	subAbsorbed := false
	subBroken := false
	disguiseBroken := false
	bypassSub := bypassesSubstitute(atk, mvID)

	for h := 0; h < hits && def.HP > 0; h++ {
		dmg, eff, crit := ComputeDamageWithField(cat, field, atk, def, mv, defSide, rng)
		if eff == 0 {
			events = append(events, Event{Kind: "damage", Side: defSide, HPAfter: def.HP, MaxHP: def.MaxHP, MoveType: mv.Type, MoveCategory: mv.Category, Effectiveness: -1, Text: fmt.Sprintf("¡%s usó %s! No afectó al rival.", atk.EffectiveName(), mv.Name)})
			return 0, false, 0, events, true
		}
		lastEff = eff
		if crit {
			anyCrit = true
		}
		if def.SubstituteHP > 0 && !bypassSub {
			def.SubstituteHP = max(0, def.SubstituteHP-dmg)
			subAbsorbed = true
			if def.SubstituteHP == 0 {
				subBroken = true
			}
			actualHits++
			continue
		}
		if effectiveDefAbility(atk, def) == "ABILITY_DISGUISE" && !def.DisguiseBusted {
			def.DisguiseBusted = true
			chip := max(1, def.MaxHP/8)
			def.HP = max(0, def.HP-chip)
			disguiseBroken = true
			actualHits++
			continue
		}
		if def.HP == def.MaxHP && dmg >= def.HP {
			if effectiveDefAbility(atk, def) == "ABILITY_STURDY" {
				dmg = def.HP - 1
				sturdied = true
			} else if hasHoldEffect(cat, def, "HOLD_EFFECT_FOCUS_SASH") {
				dmg = def.HP - 1
				def.HeldItemID = ""
				sashed = true
			}
		}
		if mv.Effect == "EFFECT_FALSE_SWIPE" && dmg >= def.HP {
			dmg = def.HP - 1
		}
		def.HP = max(0, def.HP-dmg)
		directDmg += dmg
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
	if subAbsorbed && directDmg == 0 {
		msg += " ¡El sustituto recibió el golpe!"
	}
	events = append(events, Event{Kind: "damage", Side: defSide, HPAfter: def.HP, MaxHP: def.MaxHP, MoveType: mv.Type, MoveCategory: mv.Category, Effectiveness: effCode, Text: msg})
	if subBroken {
		events = append(events, Event{Kind: "status", Side: defSide, Text: fmt.Sprintf("¡El sustituto de %s se rompió!", def.EffectiveName())})
	}
	if disguiseBroken {
		events = append(events, Event{Kind: "status", Side: defSide, HPAfter: def.HP, Text: fmt.Sprintf("¡El disfraz de %s absorbió el golpe y se rompió!", def.EffectiveName())})
	}
	if sturdied {
		events = append(events, Event{Kind: "status", Side: defSide, Text: fmt.Sprintf("¡%s aguantó el golpe gracias a Robustez!", def.EffectiveName())})
	} else if sashed {
		events = append(events, Event{Kind: "status", Side: defSide, Text: fmt.Sprintf("¡%s aguantó con su Banda Focus!", def.EffectiveName())})
	}
	return directDmg, actualHits > 0, lastEff, events, false
}
