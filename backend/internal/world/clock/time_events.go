// PBH Ref: src/time_events.c, include/time_events.h, src/overworld.c (L1501-1511 IsMapTypeOutdoors)
package clock

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
	"github.com/F4nk1/pokemno/backend/internal/world/state"
)

// Tabla horaria de marea alta/baja de Cueva Cardumen (PBH: tide[24] en src/time_events.c:55-82).
// 1 = marea alta (00..02, 09..14, 21..23), 0 = marea baja (03..08, 15..20).
var shoalTideByHour = [constants.HoursPerDay]uint8{
	1, // 00
	1, // 01
	1, // 02
	0, // 03
	0, // 04
	0, // 05
	0, // 06
	0, // 07
	0, // 08
	1, // 09
	1, // 10
	1, // 11
	1, // 12
	1, // 13
	1, // 14
	0, // 15
	0, // 16
	0, // 17
	0, // 18
	0, // 19
	0, // 20
	1, // 21
	1, // 22
	1, // 23
}

// GetMirageRnd reconstruye el valor de 32 bits almacenado en VAR_MIRAGE_RND_H/L (PBH: GetMirageRnd).
func GetMirageRnd(ws *state.WorldState) uint32 {
	if ws == nil {
		return 0
	}
	hi := uint32(ws.VarGet(constants.VarMirageRndH))
	lo := uint32(ws.VarGet(constants.VarMirageRndL))
	return (hi << 16) | lo
}

// SetMirageRnd almacena rnd en VAR_MIRAGE_RND_H/L (PBH: SetMirageRnd).
func SetMirageRnd(ws *state.WorldState, rnd uint32) {
	if ws == nil {
		return
	}
	ws.VarSet(constants.VarMirageRndH, uint16(rnd>>16))
	ws.VarSet(constants.VarMirageRndL, uint16(rnd&0xFFFF))
}

// InitMirageRnd inicializa el generador de Isla Espejismo con Random32 (PBH: InitMirageRnd).
func InitMirageRnd(ws *state.WorldState, r *rng.RNG) {
	if ws == nil || r == nil {
		return
	}
	SetMirageRnd(ws, r.Random32())
}

// UpdateMirageRnd avanza el número de Isla Espejismo days pasos usando ISO_RANDOMIZE2 (PBH: UpdateMirageRnd).
func UpdateMirageRnd(ws *state.WorldState, days uint16) {
	if ws == nil {
		return
	}
	rnd := GetMirageRnd(ws)
	for days > 0 {
		rnd = rng.ISORandomize2(rnd)
		days--
	}
	SetMirageRnd(ws, rnd)
}

// IsMirageIslandPresent devuelve true si algún Pokémon del equipo coincide en los 16 bits bajos
// de su Personality con los 16 bits altos de MirageRnd (PBH: IsMirageIslandPresent).
func IsMirageIslandPresent(ws *state.WorldState, party []entity.Pokemon) bool {
	if ws == nil {
		return false
	}
	rnd := uint16(GetMirageRnd(ws) >> 16)
	limit := min(len(party), constants.PartySize)
	for i := 0; i < limit; i++ {
		if party[i].Box.EffectiveSpecies() != constants.SpeciesNone &&
			uint16(party[i].Box.Personality&0xFFFF) == rnd {
			return true
		}
	}
	return false
}

// IsMapTypeOutdoors indica si el tipo de mapa corresponde a exteriores (PBH: IsMapTypeOutdoors en src/overworld.c:1501-1511).
func IsMapTypeOutdoors(mapType constants.MapType) bool {
	switch mapType {
	case constants.MapTypeRoute,
		constants.MapTypeTown,
		constants.MapTypeUnderwater,
		constants.MapTypeCity,
		constants.MapTypeOceanRoute:
		return true
	default:
		return false
	}
}

// UpdateShoalTideFlag actualiza FLAG_SYS_SHOAL_TIDE según la hora local si el último warp fue exterior (PBH: UpdateShoalTideFlag).
func (c *ClockState) UpdateShoalTideFlag(ws *state.WorldState, lastWarpMapType constants.MapType) {
	if ws == nil || !IsMapTypeOutdoors(lastWarpMapType) {
		return
	}
	c.RtcCalcLocalTime()
	hour := int(c.LocalTime.Hours)
	if hour < 0 || hour >= len(shoalTideByHour) {
		return
	}
	if shoalTideByHour[hour] != 0 {
		ws.FlagSet(constants.FlagSysShoalTide)
	} else {
		ws.FlagClear(constants.FlagSysShoalTide)
	}
}

// InitBirchState inicializa VAR_BIRCH_STATE a 0 (PBH: InitBirchState).
func InitBirchState(ws *state.WorldState) {
	if ws == nil {
		return
	}
	ws.VarSet(constants.VarBirchState, 0)
}

// UpdateBirchState avanza VAR_BIRCH_STATE módulo 7 (PBH: UpdateBirchState).
func UpdateBirchState(ws *state.WorldState, days uint16) {
	if ws == nil {
		return
	}
	ptr := ws.GetVarPointer(constants.VarBirchState)
	if ptr == nil {
		return
	}
	*ptr = (*ptr + days) % 7
}
