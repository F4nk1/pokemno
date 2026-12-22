package battle

import (
	"math/rand"

	"github.com/F4nk1/pokemno/backend/internal/gamedata"
	"github.com/F4nk1/pokemno/backend/internal/model"
)

type ComputedStats struct {
	MaxHP int
	Atk   int
	Def   int
	SpAtk int
	SpDef int
	Spd   int
}

// ComputeStats uses the standard Gen 3+ stat calculation formula with default 0 IV/EV and neutral nature.
// Retained for backwards compatibility with existing callers and tests.
func ComputeStats(base gamedata.BaseStats, level int) ComputedStats {
	return ComputeStatsFull(0, base, gamedata.BaseStats{}, gamedata.BaseStats{}, gamedata.Nature{}, level)
}

// ComputeStatsFull computes authentic Gen 3+ stats using BaseStats, IVs (0..31), EVs (0..252),
// Nature (+10% / -10%), and the Shedinja (species #292, baseHP == 1) 1-HP rule.
func ComputeStatsFull(speciesID int, base, ivs, evs gamedata.BaseStats, nature gamedata.Nature, level int) ComputedStats {
	if level < 1 {
		level = 1
	}
	hp := ((2*base.HP + ivs.HP + evs.HP/4) * level) / 100 + level + 10
	if speciesID == 292 || base.HP == 1 {
		hp = 1
	}
	calc := func(b, iv, ev int, statKey string) int {
		v := ((2*b + iv + ev/4) * level) / 100 + 5
		if nature.StatUp != "" && nature.StatUp != nature.StatDown {
			if nature.StatUp == statKey {
				v = (v * 110) / 100
			} else if nature.StatDown == statKey {
				v = (v * 90) / 100
			}
		}
		if v < 1 {
			v = 1
		}
		return v
	}
	return ComputedStats{
		MaxHP: hp,
		Atk:   calc(base.Atk, ivs.Atk, evs.Atk, "atk"),
		Def:   calc(base.Def, ivs.Def, evs.Def, "def"),
		SpAtk: calc(base.SpAtk, ivs.SpAtk, evs.SpAtk, "spAtk"),
		SpDef: calc(base.SpDef, ivs.SpDef, evs.SpDef, "spDef"),
		Spd:   calc(base.Spd, ivs.Spd, evs.Spd, "spd"),
	}
}

// ComputeModelStats computes full stats for a persisted PokemonInstance using catalog nature & species.
func ComputeModelStats(cat *gamedata.Catalog, sp *gamedata.Species, m *model.PokemonInstance) ComputedStats {
	ivs := gamedata.BaseStats{HP: m.IVHP, Atk: m.IVAtk, Def: m.IVDef, SpAtk: m.IVSpAtk, SpDef: m.IVSpDef, Spd: m.IVSpd}
	evs := gamedata.BaseStats{HP: m.EVHP, Atk: m.EVAtk, Def: m.EVDef, SpAtk: m.EVSpAtk, SpDef: m.EVSpDef, Spd: m.EVSpd}
	var nat gamedata.Nature
	if cat != nil {
		nat = cat.NatureByName[m.Nature]
	}
	return ComputeStatsFull(sp.SpeciesID, sp.BaseStats, ivs, evs, nat, m.Level)
}

// RollGender picks an authentic gender string from species.GenderRatio (0=male, 254=female, 255=genderless).
func RollGender(genderRatio int, rng *rand.Rand) string {
	switch {
	case genderRatio >= 255:
		return "genderless"
	case genderRatio <= 0:
		return "male"
	case genderRatio >= 254:
		return "female"
	default:
		if rng.Intn(254) < genderRatio {
			return "female"
		}
		return "male"
	}
}

// RollNature selects an authentic Spanish nature name from the catalog.
func RollNature(cat *gamedata.Catalog, rng *rand.Rand) string {
	if cat != nil && len(cat.Natures) > 0 {
		return cat.Natures[rng.Intn(len(cat.Natures))].Name
	}
	return "Seria"
}

// RollIVs generates 6 random IVs in 0..31.
func RollIVs(rng *rand.Rand) gamedata.BaseStats {
	return gamedata.BaseStats{
		HP:    rng.Intn(32),
		Atk:   rng.Intn(32),
		Def:   rng.Intn(32),
		SpAtk: rng.Intn(32),
		SpDef: rng.Intn(32),
		Spd:   rng.Intn(32),
	}
}

// AddEVs applies EV yield respecting the official 252 per-stat and 510 total caps.
func AddEVs(cur, yield gamedata.BaseStats) gamedata.BaseStats {
	total := cur.HP + cur.Atk + cur.Def + cur.SpAtk + cur.SpDef + cur.Spd
	addOne := func(v *int, inc int) {
		if inc <= 0 || total >= 510 || *v >= 252 {
			return
		}
		can := min(inc, min(252-*v, 510-total))
		*v += can
		total += can
	}
	addOne(&cur.HP, yield.HP)
	addOne(&cur.Atk, yield.Atk)
	addOne(&cur.Def, yield.Def)
	addOne(&cur.SpAtk, yield.SpAtk)
	addOne(&cur.SpDef, yield.SpDef)
	addOne(&cur.Spd, yield.Spd)
	return cur
}

// BuildStartingMoves picks up to 4 real level-up moves learned at or below the Pokémon's level.
func BuildStartingMoves(cat *gamedata.Catalog, sp *gamedata.Species, level int) []MoveSlot {
	candidates := make([]string, 0, 4)
	seen := make(map[string]bool)
	for _, lm := range sp.LevelUpMoves {
		if lm.Level <= level && !seen[lm.Move] {
			if _, ok := cat.Moves[lm.Move]; ok {
				seen[lm.Move] = true
				candidates = append(candidates, lm.Move)
			}
		}
	}
	if len(candidates) == 0 {
		candidates = append(candidates, "MOVE_TACKLE")
	}
	if len(candidates) > 4 {
		candidates = candidates[len(candidates)-4:]
	}
	out := make([]MoveSlot, 0, len(candidates))
	for i, mvID := range candidates {
		mv := cat.Moves[mvID]
		out = append(out, MoveSlot{
			Slot:   i,
			MoveID: mvID,
			PP:     mv.PP,
			MaxPP:  mv.PP,
		})
	}
	return out
}

// ExpForNextLevel uses the Medium-Fast cubic progression curve as fallback.
func ExpForNextLevel(level int) int {
	return ExpForNextLevelCurve(nil, "GROWTH_MEDIUM_FAST", level)
}

// ExpForNextLevelCurve returns exact EXP delta to reach level+1 using the species' official growth curve.
func ExpForNextLevelCurve(cat *gamedata.Catalog, growthRate string, level int) int {
	if level >= 100 {
		return 0
	}
	if level < 1 {
		level = 1
	}
	if cat != nil {
		if tbl, ok := cat.ExpTables[growthRate]; ok && level+1 < len(tbl) {
			delta := tbl[level+1] - tbl[level]
			if delta > 0 {
				return delta
			}
		}
	}
	next := level + 1
	return next*next*next - level*level*level
}

// ComputeExpGain mirrors the official wild/trainer EXP formula (1.5x bonus for trainer battles).
func ComputeExpGain(baseExpYield, oppLevel int) int {
	return ComputeExpGainFull(baseExpYield, oppLevel, false, 1)
}

func ComputeExpGainFull(baseExpYield, oppLevel int, isTrainer bool, participants int) int {
	if baseExpYield < 1 {
		baseExpYield = 64
	}
	if participants < 1 {
		participants = 1
	}
	gain := (baseExpYield * oppLevel) / 7
	if isTrainer {
		gain = (gain * 3) / 2
	}
	gain = gain / participants
	if gain < 1 {
		gain = 1
	}
	return gain
}

// MovesLearnedAtLevel returns real level-up move IDs learned strictly at `level`.
func MovesLearnedAtLevel(cat *gamedata.Catalog, sp *gamedata.Species, level int) []string {
	out := make([]string, 0, 2)
	seen := make(map[string]bool)
	for _, lm := range sp.LevelUpMoves {
		if lm.Level == level && !seen[lm.Move] {
			if _, ok := cat.Moves[lm.Move]; ok {
				seen[lm.Move] = true
				out = append(out, lm.Move)
			}
		}
	}
	return out
}

// CheckLevelEvolution returns the evolved species when a basic EVO_LEVEL* rule is satisfied.
func CheckLevelEvolution(cat *gamedata.Catalog, sp *gamedata.Species, level int) *gamedata.Species {
	return CheckLevelEvolutionFull(cat, sp, level, "", "", nil, 0, "day")
}

// CheckLevelEvolutionFull evaluates level, gender, friendship, move-known, held-item, day/night,
// and Nincada->Ninjask evolution methods directly from species_es.json.
func CheckLevelEvolutionFull(
	cat *gamedata.Catalog,
	sp *gamedata.Species,
	level int,
	gender string,
	heldItemID string,
	knownMoves []string,
	friendship int,
	dayPhase string,
) *gamedata.Species {
	if sp == nil {
		return nil
	}
	hasMove := func(mvID string) bool {
		for _, m := range knownMoves {
			if m == mvID {
				return true
			}
		}
		return false
	}
	isNight := dayPhase == "night"
	for _, ev := range sp.Evolutions {
		target, ok := cat.SpeciesByID[ev.TargetID]
		if !ok || target == nil {
			continue
		}
		if ev.Method != "EVO_LEVEL" && ev.Method != "EVO_LEVEL_DAY" && ev.Method != "EVO_LEVEL_NIGHT" &&
			ev.Method != "EVO_LEVEL_MALE" && ev.Method != "EVO_LEVEL_FEMALE" && ev.Method != "EVO_LEVEL_NINJASK" &&
			ev.Method != "EVO_FRIENDSHIP" && ev.Method != "EVO_FRIENDSHIP_DAY" && ev.Method != "EVO_FRIENDSHIP_NIGHT" &&
			ev.Method != "EVO_MOVE" && ev.Method != "EVO_ITEM_HOLD_DAY" && ev.Method != "EVO_ITEM_HOLD_NIGHT" {
			continue
		}
		// Evaluate compound CONDITIONS from Pokeemerald-Base-Hispana
		if ev.Level > 0 && level < ev.Level {
			continue
		}
		if ev.Gender != "" && gender != ev.Gender {
			continue
		}
		if ev.MinFriendship > 0 && friendship < ev.MinFriendship {
			continue
		}
		if ev.TimeOfDay == "day" && isNight {
			continue
		}
		if ev.TimeOfDay == "night" && !isNight {
			continue
		}
		if ev.Move != "" && !hasMove(ev.Move) {
			continue
		}
		if ev.HeldItem != "" && heldItemID != ev.HeldItem {
			continue
		}
		// Require at least one concrete trigger (level > 0, friendship, move, or heldItem)
		if ev.Level == 0 && ev.MinFriendship == 0 && ev.Move == "" && ev.HeldItem == "" {
			continue
		}
		return target
	}
	return nil
}

// CheckTradeEvolution returns the evolved species (and whether held item is consumed) on trade.
func CheckTradeEvolution(cat *gamedata.Catalog, sp *gamedata.Species, heldItemID string) (*gamedata.Species, bool) {
	if sp == nil {
		return nil, false
	}
	for _, ev := range sp.Evolutions {
		if ev.Method == "EVO_TRADE_ITEM" && ev.Item != "" && ev.Item == heldItemID {
			if target, ok := cat.SpeciesByID[ev.TargetID]; ok && target != nil {
				return target, true
			}
		}
		if ev.Method == "EVO_TRADE" {
			if target, ok := cat.SpeciesByID[ev.TargetID]; ok && target != nil {
				return target, false
			}
		}
	}
	return nil, false
}

// EvolvedAbility picks the matching ability slot on the evolved species.
func EvolvedAbility(oldSp, newSp *gamedata.Species, currentAbility string) string {
	if newSp == nil || len(newSp.Abilities) == 0 {
		return currentAbility
	}
	slot := 0
	if oldSp != nil {
		for i, a := range oldSp.Abilities {
			if a == currentAbility {
				slot = i
				break
			}
		}
	}
	if slot < len(newSp.Abilities) {
		return newSp.Abilities[slot]
	}
	return newSp.Abilities[0]
}
