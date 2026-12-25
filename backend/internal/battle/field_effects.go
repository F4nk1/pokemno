package battle

import (
	"fmt"

	"github.com/F4nk1/pokemno/backend/internal/gamedata"
)

// ApplySwitchInHazardsAndAbilities resolves entry hazards + switch-in abilities (weather/terrain/Intimidate/Download).
func ApplySwitchInHazardsAndAbilities(cat *gamedata.Catalog, f *BattleField, incoming, opp *Combatant, inSide, oppSide string) []Event {
	var out []Event
	if incoming == nil || incoming.HP <= 0 {
		return out
	}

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
				if incoming.HP > 0 && sc.StickyWeb {
					out = append(out, changeStatWithContext(cat, f, nil, incoming, inSide, "spd", -1, true)...)
				}
			}
		}
	}
	if incoming.HP <= 0 {
		return out
	}

	out = append(out, TriggerEntryAbilityWithField(cat, f, incoming, opp, inSide, oppSide)...)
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

// ApplyFieldMoveEffect handles weather, terrain, hazards, screens, Tailwind, Trick Room, Wish, and Defog/Taunt.
func ApplyFieldMoveEffect(f *BattleField, atk, def *Combatant, atkSide, defSide string, mv gamedata.Move) (handled bool, evs []Event) {
	return ApplyFieldMoveEffectWithCatalog(nil, f, atk, def, atkSide, defSide, mv)
}

func ApplyFieldMoveEffectWithCatalog(cat *gamedata.Catalog, f *BattleField, atk, def *Combatant, atkSide, defSide string, mv gamedata.Move) (handled bool, evs []Event) {
	if f == nil {
		return false, nil
	}
	screenTurns := 5
	if hasHoldEffect(cat, atk, "HOLD_EFFECT_LIGHT_CLAY") {
		screenTurns = 8
	}
	switch mv.Effect {
	case "EFFECT_WEATHER":
		switch mv.Type {
		case "TYPE_FIRE":
			f.Weather, f.WeatherTurns = "sun", 5
			return true, []Event{{Kind: "weather", Side: atkSide, Text: "¡El sol comenzó a brillar con fuerza!"}}
		case "TYPE_WATER":
			f.Weather, f.WeatherTurns = "rain", 5
			return true, []Event{{Kind: "weather", Side: atkSide, Text: "¡Comenzó a llover!"}}
		case "TYPE_ROCK":
			f.Weather, f.WeatherTurns = "sand", 5
			return true, []Event{{Kind: "weather", Side: atkSide, Text: "¡Se desató una tormenta de arena!"}}
		case "TYPE_ICE":
			f.Weather, f.WeatherTurns = "hail", 5
			return true, []Event{{Kind: "weather", Side: atkSide, Text: "¡Comenzó a nevar!"}}
		}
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
		sc.ReflectTurns = screenTurns
		return true, []Event{{Kind: "screen", Side: atkSide, Text: "¡Reflejo protegió tu bando contra ataques físicos!"}}
	case "EFFECT_LIGHT_SCREEN":
		sc := f.Side(atkSide)
		sc.LightScreenTurns = screenTurns
		return true, []Event{{Kind: "screen", Side: atkSide, Text: "¡Pantalla Luz protegió tu bando contra ataques especiales!"}}
	case "EFFECT_AURORA_VEIL":
		if f.Weather != "hail" {
			return true, []Event{{Kind: "miss", Side: atkSide, Text: "Pero falló (requiere nieve/granizo)."}}
		}
		sc := f.Side(atkSide)
		sc.AuroraVeilTurns = screenTurns
		return true, []Event{{Kind: "screen", Side: atkSide, Text: "¡Velo Aurora protege todo tu bando!"}}
	case "EFFECT_WISH":
		sc := f.Side(atkSide)
		if sc.WishTurns > 0 {
			return true, []Event{{Kind: "miss", Side: atkSide, Text: "Pero falló."}}
		}
		sc.WishTurns = 2
		sc.WishHealHP = max(1, atk.MaxHP/2)
		sc.WishUserName = atk.EffectiveName()
		return true, []Event{{Kind: "status", Side: atkSide, Text: fmt.Sprintf("¡%s pidió un deseo!", atk.EffectiveName())}}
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
			if def.SubstituteHP > 0 && !bypassesSubstitute(atk, resolveMoveID(cat, mv)) {
				return true, []Event{{Kind: "miss", Side: defSide, Text: "Pero falló."}}
			}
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
		if f.Weather == "sand" && !hasType(c, "TYPE_ROCK") && !hasType(c, "TYPE_GROUND") && !hasType(c, "TYPE_STEEL") && ab != "ABILITY_MAGIC_GUARD" && ab != "ABILITY_OVERCOAT" && ab != "ABILITY_SAND_VEIL" && ab != "ABILITY_SAND_RUSH" && !hasHoldEffect(nil, c, "HOLD_EFFECT_SAFETY_GOGGLES") {
			dmg := max(1, c.MaxHP/16)
			c.HP = max(0, c.HP-dmg)
			out = append(out, Event{Kind: "status_dmg", Side: side, HPAfter: c.HP, Text: fmt.Sprintf("¡La tormenta de arena azotó a %s!", c.EffectiveName())})
		}
		if f.Weather == "rain" && ab == "ABILITY_DRY_SKIN" && c.HP > 0 && c.HP < c.MaxHP {
			heal := max(1, c.MaxHP/8)
			c.HP = min(c.MaxHP, c.HP+heal)
			out = append(out, Event{Kind: "heal", Side: side, HPAfter: c.HP, Text: fmt.Sprintf("¡La Piel Seca de %s recuperó PS con la lluvia!", c.EffectiveName())})
		} else if f.Weather == "sun" && ab == "ABILITY_DRY_SKIN" && c.HP > 0 {
			dmg := max(1, c.MaxHP/8)
			c.HP = max(0, c.HP-dmg)
			out = append(out, Event{Kind: "status_dmg", Side: side, HPAfter: c.HP, Text: fmt.Sprintf("¡El sol intenso hirió a %s por su Piel Seca!", c.EffectiveName())})
		}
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
	decSide := func(sc *SideConditions, active *Combatant, side string) {
		if sc.WishTurns > 0 {
			sc.WishTurns--
			if sc.WishTurns == 0 {
				if active != nil && active.HP > 0 && sc.WishHealHP > 0 {
					active.HP = min(active.MaxHP, active.HP+sc.WishHealHP)
					out = append(out, Event{
						Kind: "heal", Side: side, HPAfter: active.HP,
						Text: fmt.Sprintf("¡El deseo de %s se hizo realidad y curó a %s!", sc.WishUserName, active.EffectiveName()),
					})
				}
				sc.WishHealHP = 0
				sc.WishUserName = ""
			}
		}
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
		if sc.MistTurns > 0 {
			sc.MistTurns--
		}
	}
	decSide(&f.PlayerSide, player, "player")
	decSide(&f.OpponentSide, opp, "opponent")
	return out
}
