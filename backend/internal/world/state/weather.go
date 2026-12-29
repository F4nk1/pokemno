// PBH Ref: src/field_weather.c, include/field_weather.h, src/coord_event_weather.c, include/coord_event_weather.h, src/field_weather_effect.c (L2440-2623 rescate), src/event_object_movement.c (L2077-2095 GetOverworldWeatherSpecies)
package state

import (
	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
)

const (
	weatherCycleLength    = 4
	abnormalWeatherTicks  = 600
	weatherNameNotDefined = "NOT DEFINED!!!"
)

var weatherCycleRoute119 = [weatherCycleLength]constants.Weather{
	constants.WeatherSunny,
	constants.WeatherRain,
	constants.WeatherRainThunderstorm,
	constants.WeatherRain,
}

var weatherCycleRoute123 = [weatherCycleLength]constants.Weather{
	constants.WeatherSunny,
	constants.WeatherSunny,
	constants.WeatherRain,
	constants.WeatherSunny,
}

var coordEventWeatherTable = [13]struct {
	coord   constants.CoordEventWeather
	weather constants.Weather
}{
	{constants.CoordEventWeatherSunnyClouds, constants.WeatherSunnyClouds},
	{constants.CoordEventWeatherSunny, constants.WeatherSunny},
	{constants.CoordEventWeatherRain, constants.WeatherRain},
	{constants.CoordEventWeatherSnow, constants.WeatherSnow},
	{constants.CoordEventWeatherRainThunderstorm, constants.WeatherRainThunderstorm},
	{constants.CoordEventWeatherFogHorizontal, constants.WeatherFogHorizontal},
	{constants.CoordEventWeatherFogDiagonal, constants.WeatherFogDiagonal},
	{constants.CoordEventWeatherVolcanicAsh, constants.WeatherVolcanicAsh},
	{constants.CoordEventWeatherSandstorm, constants.WeatherSandstorm},
	{constants.CoordEventWeatherShade, constants.WeatherShade},
	{constants.CoordEventWeatherDrought, constants.WeatherDrought},
	{constants.CoordEventWeatherRoute119Cycle, constants.WeatherRoute119Cycle},
	{constants.CoordEventWeatherRoute123Cycle, constants.WeatherRoute123Cycle},
}

var weatherNames = [constants.WeatherCount]string{
	constants.WeatherNone:              "NONE",
	constants.WeatherSunnyClouds:       "SUNNY CLOUDS",
	constants.WeatherSunny:             "SUNNY",
	constants.WeatherRain:              "RAIN",
	constants.WeatherSnow:              "SNOW",
	constants.WeatherRainThunderstorm:  "RAIN THUNDERSTORM",
	constants.WeatherFogHorizontal:     "FOG HORIZONTAL",
	constants.WeatherVolcanicAsh:       "VOLCANIC ASH",
	constants.WeatherSandstorm:         "SANDSTORM",
	constants.WeatherFogDiagonal:       "FOG DIAGONAL",
	constants.WeatherUnderwater:        "UNDERWATER",
	constants.WeatherShade:             "SHADE",
	constants.WeatherDrought:           "DROUGHT",
	constants.WeatherDownpour:          "DOWNPOUR",
	constants.WeatherUnderwaterBubbles: "UNDERWATER BUBBLES",
	constants.WeatherAbnormal:          "ABNORMAL(NOT WORKING)",
	constants.WeatherRoute119Cycle:     "ROUTE119 CYCLE",
	constants.WeatherRoute123Cycle:     "ROUTE123 CYCLE",
	constants.WeatherFog:               "FOG",
}

// WeatherState mantiene el estado autoritativo del clima del overworld y el ciclo anómalo
// Groudon/Kyogre (PBH: gWeatherPtr + SaveBlock1 weather/weatherCycleStage + Task_DoAbnormalWeather).
type WeatherState struct {
	CurrWeather           constants.Weather
	NextWeather           constants.Weather
	SavedWeather          constants.Weather
	WeatherCycleStage     uint8
	WeatherChangeComplete bool
	ReadyForInit          bool

	// Estado de la tarea de clima anómalo (src/field_weather_effect.c:2440-2492).
	AbnormalWeatherActive  bool
	AbnormalWeatherState   uint8
	AbnormalWeatherDelay   int16
	AbnormalWeatherA       constants.Weather
	AbnormalWeatherB       constants.Weather
	CurrentAbnormalWeather constants.Weather
}

// StartWeather reinicia los campos de transición del motor de clima (PBH: StartWeather).
func (w *WorldState) StartWeather() {
	w.Weather.CurrWeather = constants.WeatherNone
	w.Weather.ReadyForInit = false
	w.Weather.WeatherChangeComplete = true
}

// SetNextWeather programa el siguiente clima y marca la transición como pendiente (PBH: SetNextWeather).
func (w *WorldState) SetNextWeather(weather constants.Weather) {
	w.Weather.WeatherChangeComplete = false
	w.Weather.NextWeather = weather
}

// SetCurrentAndNextWeather fija de inmediato el clima actual y siguiente (PBH: SetCurrentAndNextWeather).
// Si el llamador dispone de equipo y catálogo, debe invocar UpdateWeatherForms a continuación (o usar SetCurrentAndNextWeatherWithParty).
func (w *WorldState) SetCurrentAndNextWeather(weather constants.Weather) {
	w.Weather.CurrWeather = weather
	w.Weather.NextWeather = weather
}

// SetCurrentAndNextWeatherNoDelay fija el clima actual/siguiente y habilita init inmediato (PBH: SetCurrentAndNextWeatherNoDelay).
func (w *WorldState) SetCurrentAndNextWeatherNoDelay(weather constants.Weather) {
	w.Weather.CurrWeather = weather
	w.Weather.NextWeather = weather
	w.Weather.ReadyForInit = true
}

// CompleteWeatherTransition completa la transición pendiente de NextWeather a CurrWeather
// (equivalente de servidor del paso final en Task_WeatherMain de src/field_weather.c:285-303).
func (w *WorldState) CompleteWeatherTransition() bool {
	if w.Weather.CurrWeather == w.Weather.NextWeather {
		return false
	}
	w.Weather.CurrWeather = w.Weather.NextWeather
	w.Weather.WeatherChangeComplete = true
	return true
}

// GetCurrentWeather devuelve el clima activo actual (PBH: GetCurrentWeather).
func (w *WorldState) GetCurrentWeather() constants.Weather {
	return w.Weather.CurrWeather
}

// IsWeatherChangeComplete devuelve true si la transición de clima ha finalizado (PBH: IsWeatherChangeComplete).
func (w *WorldState) IsWeatherChangeComplete() bool {
	return w.Weather.WeatherChangeComplete
}

// IsWeatherAlphaBlend indica si el clima actual emplea mezcla alfa (PBH: IsWeatherAlphaBlend).
func (w *WorldState) IsWeatherAlphaBlend() bool {
	switch w.Weather.CurrWeather {
	case constants.WeatherFogHorizontal,
		constants.WeatherFogDiagonal,
		constants.WeatherUnderwaterBubbles,
		constants.WeatherUnderwater:
		return true
	default:
		return false
	}
}

// TranslateWeatherNum resuelve códigos de clima y ciclos diarios Ruta 119/123 (PBH: TranslateWeatherNum).
func (w *WorldState) TranslateWeatherNum(weather constants.Weather) constants.Weather {
	stage := int(w.Weather.WeatherCycleStage) % weatherCycleLength
	switch weather {
	case constants.WeatherNone:
		return constants.WeatherNone
	case constants.WeatherSunnyClouds:
		return constants.WeatherSunnyClouds
	case constants.WeatherSunny:
		return constants.WeatherSunny
	case constants.WeatherRain:
		return constants.WeatherRain
	case constants.WeatherSnow:
		return constants.WeatherSnow
	case constants.WeatherRainThunderstorm:
		return constants.WeatherRainThunderstorm
	case constants.WeatherFogHorizontal:
		return constants.WeatherFogHorizontal
	case constants.WeatherVolcanicAsh:
		return constants.WeatherVolcanicAsh
	case constants.WeatherSandstorm:
		return constants.WeatherSandstorm
	case constants.WeatherFogDiagonal:
		return constants.WeatherFogDiagonal
	case constants.WeatherUnderwater:
		return constants.WeatherUnderwater
	case constants.WeatherShade:
		return constants.WeatherShade
	case constants.WeatherDrought:
		return constants.WeatherDrought
	case constants.WeatherDownpour:
		return constants.WeatherDownpour
	case constants.WeatherUnderwaterBubbles:
		return constants.WeatherUnderwaterBubbles
	case constants.WeatherAbnormal:
		return constants.WeatherAbnormal
	case constants.WeatherRoute119Cycle:
		return weatherCycleRoute119[stage]
	case constants.WeatherRoute123Cycle:
		return weatherCycleRoute123[stage]
	default:
		return constants.WeatherNone
	}
}

func (w *WorldState) updateRainCounter(newWeather, oldWeather constants.Weather) {
	if newWeather != oldWeather &&
		(newWeather == constants.WeatherRain || newWeather == constants.WeatherRainThunderstorm) {
		w.IncrementGameStat(constants.GameStatGotRainedOn)
	}
}

// SetSavedWeather traduce y guarda el clima en el estado persistente actualizando GameStatGotRainedOn (PBH: SetSavedWeather).
func (w *WorldState) SetSavedWeather(weather constants.Weather) {
	oldWeather := w.Weather.SavedWeather
	w.Weather.SavedWeather = w.TranslateWeatherNum(weather)
	w.updateRainCounter(w.Weather.SavedWeather, oldWeather)
}

// GetSavedWeather devuelve el clima guardado en el estado persistente (PBH: GetSavedWeather).
func (w *WorldState) GetSavedWeather() constants.Weather {
	return w.Weather.SavedWeather
}

// SetSavedWeatherFromMapWeather aplica el clima de cabecera del mapa actual (PBH: SetSavedWeatherFromCurrMapHeader).
func (w *WorldState) SetSavedWeatherFromMapWeather(mapWeather constants.Weather) {
	w.SetSavedWeather(mapWeather)
}

// SetWeather actualiza el clima guardado y programa la transición hacia él (PBH: SetWeather).
func (w *WorldState) SetWeather(weather constants.Weather) {
	w.SetSavedWeather(weather)
	w.SetNextWeather(w.GetSavedWeather())
}

// SetWeatherImmediate actualiza el clima guardado y lo aplica de inmediato (PBH: SetWeather_Unused).
func (w *WorldState) SetWeatherImmediate(weather constants.Weather) {
	w.SetSavedWeather(weather)
	w.SetCurrentAndNextWeather(w.GetSavedWeather())
}

func (w *WorldState) createAbnormalWeatherTask() {
	w.Weather.AbnormalWeatherActive = true
	w.Weather.AbnormalWeatherState = 0
	w.Weather.AbnormalWeatherDelay = abnormalWeatherTicks
	switch w.Weather.CurrentAbnormalWeather {
	case constants.WeatherDownpour:
		w.Weather.AbnormalWeatherA = constants.WeatherDrought
		w.Weather.AbnormalWeatherB = constants.WeatherDownpour
	case constants.WeatherDrought:
		w.Weather.AbnormalWeatherA = constants.WeatherDownpour
		w.Weather.AbnormalWeatherB = constants.WeatherDrought
	default:
		w.Weather.CurrentAbnormalWeather = constants.WeatherDownpour
		w.Weather.AbnormalWeatherA = constants.WeatherDrought
		w.Weather.AbnormalWeatherB = constants.WeatherDownpour
	}
}

func (w *WorldState) resolveAbnormalWeatherForActivation() constants.Weather {
	weather := w.GetSavedWeather()
	if weather == constants.WeatherAbnormal {
		if !w.Weather.AbnormalWeatherActive {
			w.createAbnormalWeatherTask()
		}
		return w.Weather.CurrentAbnormalWeather
	}
	w.Weather.AbnormalWeatherActive = false
	w.Weather.CurrentAbnormalWeather = constants.WeatherDownpour
	return weather
}

// DoCurrentWeather aplica el clima guardado gestionando el ciclo anómalo (PBH: DoCurrentWeather).
func (w *WorldState) DoCurrentWeather() {
	weather := w.resolveAbnormalWeatherForActivation()
	w.SetNextWeather(weather)
}

// ResumePausedWeather reanuda de inmediato el clima guardado gestionando el ciclo anómalo (PBH: ResumePausedWeather).
func (w *WorldState) ResumePausedWeather() {
	weather := w.resolveAbnormalWeatherForActivation()
	w.SetCurrentAndNextWeather(weather)
}

// TickAbnormalWeather ejecuta un tick de alternancia del clima anómalo cada 600 ticks
// entre Diluvio y Sequía (PBH: Task_DoAbnormalWeather en src/field_weather_effect.c:2440-2462).
func (w *WorldState) TickAbnormalWeather() bool {
	if !w.Weather.AbnormalWeatherActive {
		return false
	}
	switch w.Weather.AbnormalWeatherState {
	case 0:
		prev := w.Weather.AbnormalWeatherDelay
		w.Weather.AbnormalWeatherDelay--
		if prev <= 0 {
			w.SetNextWeather(w.Weather.AbnormalWeatherA)
			w.Weather.CurrentAbnormalWeather = w.Weather.AbnormalWeatherA
			w.Weather.AbnormalWeatherDelay = abnormalWeatherTicks
			w.Weather.AbnormalWeatherState = 1
			return true
		}
	case 1:
		prev := w.Weather.AbnormalWeatherDelay
		w.Weather.AbnormalWeatherDelay--
		if prev <= 0 {
			w.SetNextWeather(w.Weather.AbnormalWeatherB)
			w.Weather.CurrentAbnormalWeather = w.Weather.AbnormalWeatherB
			w.Weather.AbnormalWeatherDelay = abnormalWeatherTicks
			w.Weather.AbnormalWeatherState = 0
			return true
		}
	}
	return false
}

// UpdateWeatherPerDay avanza la fase diaria del ciclo de clima de Rutas 119/123 (PBH: UpdateWeatherPerDay).
func (w *WorldState) UpdateWeatherPerDay(increment uint16) {
	weatherStage := (uint16(w.Weather.WeatherCycleStage) + increment) % weatherCycleLength
	w.Weather.WeatherCycleStage = uint8(weatherStage)
}

// DoCoordEventWeather aplica el clima correspondiente a un evento de coordenadas de mapa (PBH: DoCoordEventWeather).
func (w *WorldState) DoCoordEventWeather(coordWeather constants.CoordEventWeather) bool {
	for _, entry := range coordEventWeatherTable {
		if entry.coord == coordWeather {
			w.SetWeather(entry.weather)
			return true
		}
	}
	return false
}

// GetWeatherName devuelve el nombre de depuración del clima o "NOT DEFINED!!!" (PBH: GetWeatherName).
func GetWeatherName(weather constants.Weather) string {
	if int(weather) < len(weatherNames) && weatherNames[weather] != "" {
		return weatherNames[weather]
	}
	return weatherNameNotDefined
}

// GetOverworldWeatherSpecies determina la forma de especie correspondiente al clima actual
// evaluando entradas FormChangeOverworldWeather (PBH: GetOverworldWeatherSpecies en src/event_object_movement.c:2077-2095).
func (w *WorldState) GetOverworldWeatherSpecies(snap *catalog.CatalogSnapshot, species constants.SpeciesID) constants.SpeciesID {
	if snap == nil {
		return species
	}
	weather := uint16(w.GetCurrentWeather())
	formChanges := snap.Species[species].FormChangeTable
	for _, fc := range formChanges {
		if fc.Method == constants.FormChangeTerminator {
			break
		}
		if fc.Method == constants.FormChangeOverworldWeather {
			if fc.Param1 == weather {
				return fc.TargetSpecies
			}
			if fc.Param1 == uint16(constants.WeatherNone) {
				species = fc.TargetSpecies
			}
		}
	}
	return species
}

// UpdateWeatherForms actualiza las formas dependientes del clima en el equipo del jugador
// y recalcula sus estadísticas si cambian (PBH: UpdateWeatherForms en src/field_weather.c:245-258).
func (w *WorldState) UpdateWeatherForms(party []entity.Pokemon, snap *catalog.CatalogSnapshot, battleCfg config.BattleConfig) {
	if snap == nil {
		return
	}
	limit := min(len(party), constants.PartySize)
	for i := 0; i < limit; i++ {
		mon := &party[i]
		spOrEgg := mon.Box.SpeciesOrEgg()
		if spOrEgg == constants.SpeciesNone || spOrEgg == constants.SpeciesEgg {
			continue
		}
		species := mon.Box.EffectiveSpecies()
		targetSpecies := w.GetOverworldWeatherSpecies(snap, species)
		if species != targetSpecies {
			mon.Box.SetSpecies(targetSpecies)
			entity.CalculateMonStats(mon, snap, battleCfg)
		}
	}
}
