package battle

import (
	"fmt"
	"strings"

	"github.com/F4nk1/pokemno/backend/internal/gamedata"
)

// SideConditions tracks hazards, screens, and Tailwind on one side of the battlefield.
type SideConditions struct {
	StealthRock      bool
	Spikes           int // 0..3
	ToxicSpikes      int // 0..2
	StickyWeb        bool
	ReflectTurns     int
	LightScreenTurns int
	AuroraVeilTurns  int
	TailwindTurns    int
	MistTurns        int
	WishTurns        int
	WishHealHP       int
	WishUserName     string
}

// BattleField holds weather, terrain, Trick Room, per-side field conditions, and optional party slices.
type BattleField struct {
	Weather        string // "none" | "sun" | "rain" | "sand" | "hail"
	WeatherTurns   int
	Terrain        string // "none" | "electric" | "grassy" | "psychic" | "misty"
	TerrainTurns   int
	TrickRoomTurns int
	PlayerSide     SideConditions
	OpponentSide   SideConditions
	PlayerParty    []*Combatant
	OpponentParty  []*Combatant
}

func NewBattleField() *BattleField {
	return &BattleField{
		Weather: "none",
		Terrain: "none",
	}
}

func (f *BattleField) Side(side string) *SideConditions {
	if f == nil {
		return nil
	}
	if side == "player" {
		return &f.PlayerSide
	}
	return &f.OpponentSide
}

func (f *BattleField) OppositeSide(side string) *SideConditions {
	if f == nil {
		return nil
	}
	if side == "player" {
		return &f.OpponentSide
	}
	return &f.PlayerSide
}

func (f *BattleField) Party(side string) []*Combatant {
	if f == nil {
		return nil
	}
	if side == "player" {
		return f.PlayerParty
	}
	return f.OpponentParty
}

func HazardLabels(sc SideConditions) []string {
	out := make([]string, 0, 6)
	if sc.StealthRock {
		out = append(out, "Trampa Rocas")
	}
	if sc.Spikes > 0 {
		out = append(out, fmt.Sprintf("Púas x%d", sc.Spikes))
	}
	if sc.ToxicSpikes > 0 {
		out = append(out, fmt.Sprintf("Púas Tóx. x%d", sc.ToxicSpikes))
	}
	if sc.StickyWeb {
		out = append(out, "Red Viscosa")
	}
	if sc.ReflectTurns > 0 {
		out = append(out, fmt.Sprintf("Reflejo (%d)", sc.ReflectTurns))
	}
	if sc.LightScreenTurns > 0 {
		out = append(out, fmt.Sprintf("P. Luz (%d)", sc.LightScreenTurns))
	}
	if sc.AuroraVeilTurns > 0 {
		out = append(out, fmt.Sprintf("Velo Aurora (%d)", sc.AuroraVeilTurns))
	}
	if sc.TailwindTurns > 0 {
		out = append(out, fmt.Sprintf("V. Afín (%d)", sc.TailwindTurns))
	}
	if sc.MistTurns > 0 {
		out = append(out, fmt.Sprintf("Neblina (%d)", sc.MistTurns))
	}
	return out
}

func isGrounded(c *Combatant) bool {
	if c == nil {
		return false
	}
	if hasType(c, "TYPE_FLYING") || c.EffectiveAbility() == "ABILITY_LEVITATE" {
		return false
	}
	if c.HeldItemID == "ITEM_AIR_BALLOON" {
		return false
	}
	return true
}

func hasHeavyDutyBoots(cat *gamedata.Catalog, c *Combatant) bool {
	if cat == nil || c == nil || c.HeldItemID == "" {
		return false
	}
	if it, ok := cat.Items[c.HeldItemID]; ok {
		return it.HoldEffect == "HOLD_EFFECT_HEAVY_DUTY_BOOTS"
	}
	return c.HeldItemID == "ITEM_HEAVY_DUTY_BOOTS"
}

// FieldDamageModifier computes weather, terrain, and screen damage multipliers.
func FieldDamageModifier(f *BattleField, atk, def *Combatant, mv gamedata.Move, defSide string, crit bool) float64 {
	if f == nil || mv.Power <= 0 {
		return 1.0
	}
	mult := 1.0
	switch f.Weather {
	case "sun":
		if mv.Type == "TYPE_FIRE" {
			mult *= 1.5
		} else if mv.Type == "TYPE_WATER" {
			mult *= 0.5
		}
	case "rain":
		if mv.Type == "TYPE_WATER" {
			mult *= 1.5
		} else if mv.Type == "TYPE_FIRE" {
			mult *= 0.5
		}
	case "sand":
		if mv.Category == "special" && hasType(def, "TYPE_ROCK") {
			mult *= 0.67
		}
	case "hail":
		if mv.Category == "physical" && hasType(def, "TYPE_ICE") {
			mult *= 0.67
		}
	}
	if isGrounded(atk) {
		switch f.Terrain {
		case "electric":
			if mv.Type == "TYPE_ELECTRIC" {
				mult *= 1.3
			}
		case "grassy":
			if mv.Type == "TYPE_GRASS" {
				mult *= 1.3
			}
		case "psychic":
			if mv.Type == "TYPE_PSYCHIC" {
				mult *= 1.3
			}
		}
	}
	if f.Terrain == "misty" && isGrounded(def) && mv.Type == "TYPE_DRAGON" {
		mult *= 0.5
	}
	if !crit {
		if sc := f.Side(defSide); sc != nil {
			if sc.AuroraVeilTurns > 0 {
				mult *= 0.5
			} else if mv.Category == "physical" && sc.ReflectTurns > 0 {
				mult *= 0.5
			} else if mv.Category == "special" && sc.LightScreenTurns > 0 {
				mult *= 0.5
			}
		}
	}
	return mult
}

// FieldSpeedModifier computes Tailwind and weather speed-ability multipliers.
func FieldSpeedModifier(f *BattleField, c *Combatant, side string) float64 {
	if f == nil || c == nil {
		return 1.0
	}
	mult := 1.0
	if sc := f.Side(side); sc != nil && sc.TailwindTurns > 0 {
		mult *= 2.0
	}
	ab := c.EffectiveAbility()
	switch f.Weather {
	case "sun":
		if ab == "ABILITY_CHLOROPHYLL" {
			mult *= 2.0
		}
	case "rain":
		if ab == "ABILITY_SWIFT_SWIM" {
			mult *= 2.0
		}
	case "sand":
		if ab == "ABILITY_SAND_RUSH" {
			mult *= 2.0
		}
	case "hail":
		if ab == "ABILITY_SLUSH_RUSH" {
			mult *= 2.0
		}
	}
	return mult
}

func isPowderMove(mv gamedata.Move) bool {
	if mv.IsPowder {
		return true
	}
	low := strings.ToLower(mv.Name)
	return strings.Contains(low, "espora") || strings.Contains(low, "polvo") || strings.Contains(low, "somnífero") || strings.Contains(low, "paralizador")
}
