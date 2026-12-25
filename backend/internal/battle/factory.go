package battle

import (
	"math/rand"

	"github.com/google/uuid"

	"github.com/F4nk1/pokemno/backend/internal/gamedata"
	"github.com/F4nk1/pokemno/backend/internal/model"
)

// FromModel converts a persisted PokemonInstance into an active battle Combatant.
func FromModel(cat *gamedata.Catalog, m *model.PokemonInstance) *Combatant {
	sp := cat.SpeciesByID[m.SpeciesID]
	if sp == nil {
		return nil
	}
	ivs := gamedata.BaseStats{HP: m.IVHP, Atk: m.IVAtk, Def: m.IVDef, SpAtk: m.IVSpAtk, SpDef: m.IVSpDef, Spd: m.IVSpd}
	evs := gamedata.BaseStats{HP: m.EVHP, Atk: m.EVAtk, Def: m.EVDef, SpAtk: m.EVSpAtk, SpDef: m.EVSpDef, Spd: m.EVSpd}
	nat := cat.NatureByName[m.Nature]
	st := ComputeStatsFull(sp.SpeciesID, sp.BaseStats, ivs, evs, nat, m.Level)
	mvs := make([]MoveSlot, 0, len(m.Moves))
	for _, mv := range m.Moves {
		mvs = append(mvs, MoveSlot{Slot: mv.Slot, MoveID: mv.MoveID, PP: mv.PP, MaxPP: mv.MaxPP})
	}
	friendship := m.Friendship
	if friendship <= 0 {
		friendship = 70
	}
	c := &Combatant{
		ID: m.ID, Species: sp, Nickname: m.Nickname, Level: m.Level, Exp: m.Exp,
		HP: min(m.HP, st.MaxHP), MaxHP: st.MaxHP, Friendship: friendship, Atk: st.Atk, Def: st.Def,
		SpAtk: st.SpAtk, SpDef: st.SpDef, Spd: st.Spd,
		IVs: ivs, EVs: evs, Nature: m.Nature, AbilityID: m.AbilityID, AbilitySlot: m.AbilitySlot, Gender: m.Gender,
		Status: m.Status, IsShiny: m.IsShiny, Moves: mvs,
	}
	if m.HeldItemID != nil {
		c.HeldItemID = *m.HeldItemID
	}
	return c
}

// BuildPlayerParty converts a persisted party into Combatants and returns the first alive index.
func BuildPlayerParty(cat *gamedata.Catalog, party []model.PokemonInstance) ([]*Combatant, int) {
	out := make([]*Combatant, 0, len(party))
	leadIdx := -1
	for i := range party {
		cm := FromModel(cat, &party[i])
		if cm == nil {
			continue
		}
		if leadIdx < 0 && cm.HP > 0 {
			leadIdx = len(out)
		}
		out = append(out, cm)
	}
	return out, leadIdx
}

// BuildFullHealPvpParty builds a full-HP, full-PP snapshot party for PvP matches.
func BuildFullHealPvpParty(cat *gamedata.Catalog, src []model.PokemonInstance) []*Combatant {
	out := make([]*Combatant, 0, len(src))
	for i := range src {
		c := FromModel(cat, &src[i])
		if c == nil {
			continue
		}
		c.HP = c.MaxHP
		c.Status = "none"
		for j := range c.Moves {
			c.Moves[j].PP = c.Moves[j].MaxPP
		}
		out = append(out, c)
	}
	return out
}

// NewWildCombatant constructs a wild encounter combatant with rolled IVs, nature, gender, and ability.
func NewWildCombatant(cat *gamedata.Catalog, sp *gamedata.Species, level int, isShiny bool, rng *rand.Rand) *Combatant {
	return NewStaticCombatant(cat, sp, level, isShiny, 0, rng)
}

// NewStaticCombatant constructs a wild/static encounter combatant with optional guaranteed 31 IVs.
func NewStaticCombatant(cat *gamedata.Catalog, sp *gamedata.Species, level int, isShiny bool, guaranteedIV31 int, rng *rand.Rand) *Combatant {
	wIVs := RollIVsWithGuaranteed31(rng, guaranteedIV31)
	wNature := RollNature(cat, rng)
	wGender := RollGender(sp.GenderRatio, rng)
	wNatDef := cat.NatureByName[wNature]
	wStats := ComputeStatsFull(sp.SpeciesID, sp.BaseStats, wIVs, gamedata.BaseStats{}, wNatDef, level)
	wAbility, wAbilitySlot := RollAbility(sp.Abilities, rng)
	return &Combatant{
		ID: uuid.NewString(), Species: sp, Nickname: sp.Name, Level: level,
		HP: wStats.MaxHP, MaxHP: wStats.MaxHP, Atk: wStats.Atk, Def: wStats.Def,
		SpAtk: wStats.SpAtk, SpDef: wStats.SpDef, Spd: wStats.Spd,
		IVs: wIVs, Nature: wNature, AbilityID: wAbility, AbilitySlot: wAbilitySlot, Gender: wGender,
		Status: "none", IsShiny: isShiny, Moves: BuildStartingMoves(cat, sp, level),
	}
}

// TrainerMonSpec defines a rolled trainer Pokemon ready to become a Combatant.
type TrainerMonSpec struct {
	Species    *gamedata.Species
	Level      int
	IVs        *gamedata.BaseStats
	EVs        *gamedata.BaseStats
	Nature     string
	AbilityID  string
	HeldItemID string
	IsShiny    bool
	Moves      []string
}

// NewTrainerCombatant builds a trainer combatant with custom IVs, EVs, nature, moves, and held item.
func NewTrainerCombatant(cat *gamedata.Catalog, spec TrainerMonSpec) *Combatant {
	sp := spec.Species
	if sp == nil {
		return nil
	}
	ivs := gamedata.BaseStats{HP: 12, Atk: 12, Def: 12, SpAtk: 12, SpDef: 12, Spd: 12}
	if spec.IVs != nil {
		ivs = *spec.IVs
	}
	evs := gamedata.BaseStats{}
	if spec.EVs != nil {
		evs = *spec.EVs
	}
	natName := spec.Nature
	if natName == "" {
		natName = "Seria"
	}
	natDef := cat.NatureByName[natName]
	st := ComputeStatsFull(sp.SpeciesID, sp.BaseStats, ivs, evs, natDef, spec.Level)
	ab := spec.AbilityID
	if ab == "" {
		ab = FirstAbility(sp.Abilities)
	}
	mvs := BuildStartingMoves(cat, sp, spec.Level)
	if len(spec.Moves) > 0 {
		custom := make([]MoveSlot, 0, len(spec.Moves))
		for idx, mid := range spec.Moves {
			if mvDef, exists := cat.Moves[mid]; exists {
				custom = append(custom, MoveSlot{Slot: idx, MoveID: mid, PP: mvDef.PP, MaxPP: mvDef.PP})
			}
		}
		if len(custom) > 0 {
			mvs = custom
		}
	}
	return &Combatant{
		ID: uuid.NewString(), Species: sp, Nickname: sp.Name, Level: spec.Level,
		HP: st.MaxHP, MaxHP: st.MaxHP, Atk: st.Atk, Def: st.Def,
		SpAtk: st.SpAtk, SpDef: st.SpDef, Spd: st.Spd,
		IVs: ivs, EVs: evs, Nature: natName, AbilityID: ab,
		HeldItemID: spec.HeldItemID, IsShiny: spec.IsShiny,
		Status: "none", Moves: mvs,
	}
}

// PickMegaStoneReward chooses a Mega Stone matching a Mega-capable party member or any catalog Mega Stone.
func PickMegaStoneReward(cat *gamedata.Catalog, party []*Combatant) string {
	for _, cm := range party {
		if cm != nil && cm.Species != nil && len(cm.Species.MegaEvolutions) > 0 {
			return cm.Species.MegaEvolutions[0].StoneItem
		}
	}
	for iid, it := range cat.Items {
		if it.IsMegaStone {
			return iid
		}
	}
	return ""
}

// MirrorEvents flips "player" <-> "opponent" sides for mirrored PvP event feeds.
func MirrorEvents(evs []Event) []Event {
	out := make([]Event, len(evs))
	for i, e := range evs {
		mSide := e.Side
		if mSide == "player" {
			mSide = "opponent"
		} else if mSide == "opponent" {
			mSide = "player"
		}
		e.Side = mSide
		out[i] = e
	}
	return out
}

// FirstAbility returns the primary ability constant or ABILITY_NONE.
func FirstAbility(list []string) string {
	if len(list) > 0 {
		return list[0]
	}
	return "ABILITY_NONE"
}
