package battle

import (
	"fmt"
	"strings"

	"github.com/F4nk1/pokemno/backend/source/gamedata"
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
}

// BattleField holds weather, terrain, Trick Room, and per-side field conditions.
type BattleField struct {
	Weather        string // "none" | "sun" | "rain" | "sand" | "hail"
	WeatherTurns   int
	Terrain        string // "none" | "electric" | "grassy" | "psychic" | "misty"
	TerrainTurns   int
	TrickRoomTurns int
	PlayerSide     SideConditions
	OpponentSide   SideConditions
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

// ApplySwitchInHazardsAndAbilities resolves entry hazards + switch-in abilities (weather/terrain/Intimidate/Download).
func ApplySwitchInHazardsAndAbilities(cat *gamedata.Catalog, f *BattleField, incoming, opp *Combatant, inSide, oppSide string) []Event {
	var out []Event
	if incoming == nil || incoming.HP <= 0 {
		return out
	}

	// 1. Entry Hazards on incoming's side
	if f != nil && !hasHeavyDutyBoots(cat, incoming) {
		sc := f.Side(inSide)
		if sc != nil {
			magicGuard := incoming.EffectiveAbility() == "ABILITY_MAGIC_GUARD"
			if sc.StealthRock && !magicGuard && cat != nil {
				eff := cat.TypeEffectiveness("TYPE_ROCK", incoming.EffectiveTypes())
				dmg := max(1, int(float64(incoming.MaxHP)*0.125*eff))
				incoming.HP = max(0, incoming.HP-dmg)
				out = append(out, Event{Kind: "damage", Side: inSide, HPAfter: incoming.HP, Text: fmt.Sprintf("¡Las piedras puntiagudas se clavaron en %s!", incoming.EffectiveName())})
			}
			if incoming.HP > 0 && isGrounded(incoming) {
				if sc.Spikes > 0 && !magicGuard {
					frac := 8
					if sc.Spikes == 2 {
						frac = 6
					} else if sc.Spikes >= 3 {
						frac = 4
					}
					dmg := max(1, incoming.MaxHP/frac)
					incoming.HP = max(0, incoming.HP-dmg)
					out = append(out, Event{Kind: "damage", Side: inSide, HPAfter: incoming.HP, Text: fmt.Sprintf("¡Las púas hirieron a %s!", incoming.EffectiveName())})
				}
				if incoming.HP > 0 && sc.ToxicSpikes > 0 {
					if hasType(incoming, "TYPE_POISON") {
						sc.ToxicSpikes = 0
						out = append(out, Event{Kind: "status", Side: inSide, Text: fmt.Sprintf("¡%s absorbió las Púas Tóxicas!", incoming.EffectiveName())})
					} else if !hasType(incoming, "TYPE_STEEL") && incoming.Status == "none" && f.Terrain != "misty" {
						if sc.ToxicSpikes >= 2 {
							incoming.Status = "tox"
							incoming.ToxicTurns = 1
							out = append(out, Event{Kind: "status", Side: inSide, Text: fmt.Sprintf("¡%s quedó gravemente envenenado por las Púas Tóxicas!", incoming.EffectiveName())})
						} else {
							incoming.Status = "psn"
							out = append(out, Event{Kind: "status", Side: inSide, Text: fmt.Sprintf("¡%s quedó envenenado por las Púas Tóxicas!", incoming.EffectiveName())})
						}
					}
				}
				if incoming.HP > 0 && sc.StickyWeb && incoming.EffectiveAbility() != "ABILITY_CLEAR_BODY" {
					out = append(out, changeStat(incoming, inSide, "spd", -1))
				}
			}
		}
	}
	if incoming.HP <= 0 {
		return out
	}

	// 2. Entry Abilities (Intimidate, Weather/Terrain setters, Download)
	out = append(out, TriggerEntryAbility(cat, incoming, opp, inSide, oppSide)...)
	if f != nil {
		ab := incoming.EffectiveAbility()
		switch ab {
		case "ABILITY_DROUGHT":
			f.Weather = "sun"
			f.WeatherTurns = 5
			out = append(out, Event{Kind: "weather", Side: inSide, Text: fmt.Sprintf("¡La Sequía de %s intensificó el sol!", incoming.EffectiveName())})
		case "ABILITY_DRIZZLE":
			f.Weather = "rain"
			f.WeatherTurns = 5
			out = append(out, Event{Kind: "weather", Side: inSide, Text: fmt.Sprintf("¡La Llovizna de %s hizo que empezara a llover!", incoming.EffectiveName())})
		case "ABILITY_SAND_STREAM":
			f.Weather = "sand"
			f.WeatherTurns = 5
			out = append(out, Event{Kind: "weather", Side: inSide, Text: fmt.Sprintf("¡El Chorro Arena de %s desató una tormenta de arena!", incoming.EffectiveName())})
		case "ABILITY_SNOW_WARNING":
			f.Weather = "hail"
			f.WeatherTurns = 5
			out = append(out, Event{Kind: "weather", Side: inSide, Text: fmt.Sprintf("¡La Nevada de %s hizo que empezara a nevar!", incoming.EffectiveName())})
		case "ABILITY_ELECTRIC_SURGE":
			f.Terrain = "electric"
			f.TerrainTurns = 5
			out = append(out, Event{Kind: "terrain", Side: inSide, Text: "¡El terreno se cargó de electricidad!"})
		case "ABILITY_GRASSY_SURGE":
			f.Terrain = "grassy"
			f.TerrainTurns = 5
			out = append(out, Event{Kind: "terrain", Side: inSide, Text: "¡El terreno se cubrió de hierba!"})
		case "ABILITY_PSYCHIC_SURGE":
			f.Terrain = "psychic"
			f.TerrainTurns = 5
			out = append(out, Event{Kind: "terrain", Side: inSide, Text: "¡El terreno se volvió misterioso!"})
		case "ABILITY_MISTY_SURGE":
			f.Terrain = "misty"
			f.TerrainTurns = 5
			out = append(out, Event{Kind: "terrain", Side: inSide, Text: "¡Una niebla cubrió el terreno!"})
		case "ABILITY_DOWNLOAD":
			if opp != nil {
				if opp.Def < opp.SpDef {
					out = append(out, changeStat(incoming, inSide, "atk", 1))
				} else {
					out = append(out, changeStat(incoming, inSide, "spAtk", 1))
				}
			}
		}
	}
	return out
}

// ApplyFieldMoveEffect handles weather, terrain, hazards, screens, Tailwind, Trick Room, and Defog/Taunt.
func ApplyFieldMoveEffect(f *BattleField, atk, def *Combatant, atkSide, defSide string, mv gamedata.Move) (handled bool, evs []Event) {
	if f == nil {
		return false, nil
	}
	eff := mv.Effect
	switch eff {
	case "EFFECT_SUNNY_DAY":
		f.Weather, f.WeatherTurns = "sun", 5
		return true, []Event{{Kind: "weather", Side: atkSide, Text: "¡El sol comenzó a brillar con fuerza!"}}
	case "EFFECT_RAIN_DANCE":
		f.Weather, f.WeatherTurns = "rain", 5
		return true, []Event{{Kind: "weather", Side: atkSide, Text: "¡Comenzó a llover!"}}
	case "EFFECT_SANDSTORM":
		f.Weather, f.WeatherTurns = "sand", 5
		return true, []Event{{Kind: "weather", Side: atkSide, Text: "¡Se desató una tormenta de arena!"}}
	case "EFFECT_HAIL", "EFFECT_SNOWSCAPE":
		f.Weather, f.WeatherTurns = "hail", 5
		return true, []Event{{Kind: "weather", Side: atkSide, Text: "¡Comenzó a nevar!"}}
	case "EFFECT_ELECTRIC_TERRAIN":
		f.Terrain, f.TerrainTurns = "electric", 5
		return true, []Event{{Kind: "terrain", Side: atkSide, Text: "¡El terreno se cargó de electricidad!"}}
	case "EFFECT_GRASSY_TERRAIN":
		f.Terrain, f.TerrainTurns = "grassy", 5
		return true, []Event{{Kind: "terrain", Side: atkSide, Text: "¡El terreno se cubrió de hierba!"}}
	case "EFFECT_PSYCHIC_TERRAIN":
		f.Terrain, f.TerrainTurns = "psychic", 5
		return true, []Event{{Kind: "terrain", Side: atkSide, Text: "¡El terreno se volvió misterioso!"}}
	case "EFFECT_MISTY_TERRAIN":
		f.Terrain, f.TerrainTurns = "misty", 5
		return true, []Event{{Kind: "terrain", Side: atkSide, Text: "¡Una niebla cubrió el terreno!"}}
	case "EFFECT_STEALTH_ROCK":
		sc := f.Side(defSide)
		if sc.StealthRock {
			return true, []Event{{Kind: "miss", Side: atkSide, Text: "Pero falló."}}
		}
		sc.StealthRock = true
		return true, []Event{{Kind: "hazard", Side: defSide, Text: "¡Rocas puntiagudas flotan en el bando rival!"}}
	case "EFFECT_SPIKES":
		sc := f.Side(defSide)
		if sc.Spikes >= 3 {
			return true, []Event{{Kind: "miss", Side: atkSide, Text: "Pero falló."}}
		}
		sc.Spikes++
		return true, []Event{{Kind: "hazard", Side: defSide, Text: "¡Se esparcieron púas en el bando rival!"}}
	case "EFFECT_TOXIC_SPIKES":
		sc := f.Side(defSide)
		if sc.ToxicSpikes >= 2 {
			return true, []Event{{Kind: "miss", Side: atkSide, Text: "Pero falló."}}
		}
		sc.ToxicSpikes++
		return true, []Event{{Kind: "hazard", Side: defSide, Text: "¡Se esparcieron púas tóxicas en el bando rival!"}}
	case "EFFECT_STICKY_WEB":
		sc := f.Side(defSide)
		if sc.StickyWeb {
			return true, []Event{{Kind: "miss", Side: atkSide, Text: "Pero falló."}}
		}
		sc.StickyWeb = true
		return true, []Event{{Kind: "hazard", Side: defSide, Text: "¡Una red viscosa cubrió el bando rival!"}}
	case "EFFECT_REFLECT":
		sc := f.Side(atkSide)
		sc.ReflectTurns = 5
		return true, []Event{{Kind: "screen", Side: atkSide, Text: "¡Reflejo protegió tu bando contra ataques físicos!"}}
	case "EFFECT_LIGHT_SCREEN":
		sc := f.Side(atkSide)
		sc.LightScreenTurns = 5
		return true, []Event{{Kind: "screen", Side: atkSide, Text: "¡Pantalla Luz protegió tu bando contra ataques especiales!"}}
	case "EFFECT_AURORA_VEIL":
		if f.Weather != "hail" {
			return true, []Event{{Kind: "miss", Side: atkSide, Text: "Pero falló (requiere nieve/granizo)."}}
		}
		sc := f.Side(atkSide)
		sc.AuroraVeilTurns = 5
		return true, []Event{{Kind: "screen", Side: atkSide, Text: "¡Velo Aurora protege todo tu bando!"}}
	case "EFFECT_TAILWIND":
		sc := f.Side(atkSide)
		sc.TailwindTurns = 4
		return true, []Event{{Kind: "screen", Side: atkSide, Text: "¡Un viento afín sopla detrás de tu equipo!"}}
	case "EFFECT_TRICK_ROOM":
		if f.TrickRoomTurns > 0 {
			f.TrickRoomTurns = 0
			return true, []Event{{Kind: "field", Side: atkSide, Text: "¡Las dimensiones volvieron a la normalidad!"}}
		}
		f.TrickRoomTurns = 5
		return true, []Event{{Kind: "field", Side: atkSide, Text: "¡Se alteraron las dimensiones (Espacio Raro)!"}}
	case "EFFECT_DEFOG":
		f.PlayerSide.StealthRock, f.PlayerSide.Spikes, f.PlayerSide.ToxicSpikes, f.PlayerSide.StickyWeb = false, 0, 0, false
		f.OpponentSide.StealthRock, f.OpponentSide.Spikes, f.OpponentSide.ToxicSpikes, f.OpponentSide.StickyWeb = false, 0, 0, false
		oppSc := f.Side(defSide)
		oppSc.ReflectTurns, oppSc.LightScreenTurns, oppSc.AuroraVeilTurns = 0, 0, 0
		return true, []Event{{Kind: "field", Side: atkSide, Text: "¡Despejar eliminó los peligros y pantallas del campo!"}}
	case "EFFECT_TAUNT":
		if def != nil {
			def.TauntTurns = 3
			return true, []Event{{Kind: "status", Side: defSide, Text: fmt.Sprintf("¡%s cayó en la Mofa!", def.EffectiveName())}}
		}
	}
	return false, nil
}

// TickFieldEndOfTurn decrements weather/terrain/screen timers and applies sand/grassy terrain residual effects.
func TickFieldEndOfTurn(f *BattleField, player, opp *Combatant) []Event {
	if f == nil {
		return nil
	}
	var out []Event
	applyTo := func(c *Combatant, side string) {
		if c == nil || c.HP <= 0 {
			return
		}
		ab := c.EffectiveAbility()
		// Sandstorm residual damage
		if f.Weather == "sand" && !hasType(c, "TYPE_ROCK") && !hasType(c, "TYPE_GROUND") && !hasType(c, "TYPE_STEEL") && ab != "ABILITY_MAGIC_GUARD" && ab != "ABILITY_OVERCOAT" && ab != "ABILITY_SAND_VEIL" && ab != "ABILITY_SAND_RUSH" {
			dmg := max(1, c.MaxHP/16)
			c.HP = max(0, c.HP-dmg)
			out = append(out, Event{Kind: "status_dmg", Side: side, HPAfter: c.HP, Text: fmt.Sprintf("¡La tormenta de arena azotó a %s!", c.EffectiveName())})
		}
		// Grassy Terrain healing
		if c.HP > 0 && c.HP < c.MaxHP && f.Terrain == "grassy" && isGrounded(c) {
			heal := max(1, c.MaxHP/16)
			c.HP = min(c.MaxHP, c.HP+heal)
			out = append(out, Event{Kind: "heal", Side: side, HPAfter: c.HP, Text: fmt.Sprintf("¡El campo de hierba curó a %s!", c.EffectiveName())})
		}
	}
	applyTo(player, "player")
	applyTo(opp, "opponent")

	if f.WeatherTurns > 0 {
		f.WeatherTurns--
		if f.WeatherTurns == 0 {
			f.Weather = "none"
			out = append(out, Event{Kind: "weather", Text: "El clima volvió a la normalidad."})
		}
	}
	if f.TerrainTurns > 0 {
		f.TerrainTurns--
		if f.TerrainTurns == 0 {
			f.Terrain = "none"
			out = append(out, Event{Kind: "terrain", Text: "El terreno volvió a la normalidad."})
		}
	}
	if f.TrickRoomTurns > 0 {
		f.TrickRoomTurns--
		if f.TrickRoomTurns == 0 {
			out = append(out, Event{Kind: "field", Text: "Las dimensiones volvieron a la normalidad."})
		}
	}
	decSide := func(sc *SideConditions) {
		if sc.ReflectTurns > 0 {
			sc.ReflectTurns--
		}
		if sc.LightScreenTurns > 0 {
			sc.LightScreenTurns--
		}
		if sc.AuroraVeilTurns > 0 {
			sc.AuroraVeilTurns--
		}
		if sc.TailwindTurns > 0 {
			sc.TailwindTurns--
		}
	}
	decSide(&f.PlayerSide)
	decSide(&f.OpponentSide)
	return out
}

func isPowderMove(mv gamedata.Move) bool {
	low := strings.ToLower(mv.Name)
	return strings.Contains(low, "espora") || strings.Contains(low, "polvo") || strings.Contains(low, "somnífero") || strings.Contains(low, "paralizador")
}
