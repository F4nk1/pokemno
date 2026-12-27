// PBH Ref: include/constants/weather.h

package constants

// Weather identifica el clima interno del motor en el overworld.
type Weather uint8

const (
	WeatherNone Weather = iota
	WeatherSunnyClouds
	WeatherSunny
	WeatherRain
	WeatherSnow               // Unused
	WeatherRainThunderstorm
	WeatherFogHorizontal
	WeatherVolcanicAsh
	WeatherSandstorm
	WeatherFogDiagonal        // Unused
	WeatherUnderwater         // Unused
	WeatherShade              // Original name was closer to WEATHER_CLOUDY/OVERCAST
	WeatherDrought
	WeatherDownpour
	WeatherUnderwaterBubbles
	WeatherAbnormal           // The alternating weather during Groudon/Kyogre conflict
)

// Hueco numérico 16..19 preservado de PBH.
const (
	WeatherRoute119Cycle Weather = 20
	WeatherRoute123Cycle Weather = 21
	WeatherFog           Weather = 22 // Aggregate of WeatherFogHorizontal and WeatherFogDiagonal
	WeatherCount         Weather = 23
)

// CoordEventWeather se usa en las entradas coord_weather_event de los mapas.
// No es un mapeo 1 a 1 con las constantes internas Weather anteriores.
type CoordEventWeather uint8

const (
	CoordEventWeatherSunnyClouds CoordEventWeather = iota + 1
	CoordEventWeatherSunny
	CoordEventWeatherRain
	CoordEventWeatherSnow
	CoordEventWeatherRainThunderstorm
	CoordEventWeatherFogHorizontal
	CoordEventWeatherFogDiagonal
	CoordEventWeatherVolcanicAsh
	CoordEventWeatherSandstorm
	CoordEventWeatherShade
	CoordEventWeatherDrought
)

// Hueco numérico 12..19 preservado de PBH.
const (
	CoordEventWeatherRoute119Cycle CoordEventWeather = 20
	CoordEventWeatherRoute123Cycle CoordEventWeather = 21
)

// AbnormalWeatherLocation identifica las ubicaciones de eventos de clima anómalo
// usadas para encontrar a Groudon (Terra Cave) y Kyogre (Marine Cave).
type AbnormalWeatherLocation uint8

const AbnormalWeatherNone AbnormalWeatherLocation = 0

// Ubicaciones de Groudon / Terra Cave
const (
	TerraCaveLocationsStart AbnormalWeatherLocation = 1

	AbnormalWeatherRoute114North = TerraCaveLocationsStart + 0
	AbnormalWeatherRoute114South = TerraCaveLocationsStart + 1
	AbnormalWeatherRoute115West  = TerraCaveLocationsStart + 2
	AbnormalWeatherRoute115East  = TerraCaveLocationsStart + 3
	AbnormalWeatherRoute116North = TerraCaveLocationsStart + 4
	AbnormalWeatherRoute116South = TerraCaveLocationsStart + 5
	AbnormalWeatherRoute118East  = TerraCaveLocationsStart + 6
	AbnormalWeatherRoute118West  = TerraCaveLocationsStart + 7

	TerraCaveLocations = 8
)

// Ubicaciones de Kyogre / Marine Cave
const (
	MarineCaveLocationsStart = TerraCaveLocationsStart + TerraCaveLocations

	AbnormalWeatherRoute105North = MarineCaveLocationsStart + 0
	AbnormalWeatherRoute105South = MarineCaveLocationsStart + 1
	AbnormalWeatherRoute125West  = MarineCaveLocationsStart + 2
	AbnormalWeatherRoute125East  = MarineCaveLocationsStart + 3
	AbnormalWeatherRoute127North = MarineCaveLocationsStart + 4
	AbnormalWeatherRoute127South = MarineCaveLocationsStart + 5
	AbnormalWeatherRoute129West  = MarineCaveLocationsStart + 6
	AbnormalWeatherRoute129East  = MarineCaveLocationsStart + 7

	MarineCaveLocations      = 8
	AbnormalWeatherLocations = MarineCaveLocations + TerraCaveLocations
)