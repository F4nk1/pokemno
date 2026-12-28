// PBH Ref: include/constants/rtc.h (bloques #if OW_TIMES_OF_DAY, líneas 18-96)
package config

import "github.com/F4nk1/pokemno/backend/internal/constants"

// TimeOfDayHours agrupa los límites horarios [Begin, End) para cada franja del día
// definidos mediante directivas #if OW_TIMES_OF_DAY en include/constants/rtc.h.
// Cuando Begin == 0 y End == 0 la franja no existe en esa generación.
type TimeOfDayHours struct {
	MorningBegin int32
	MorningEnd   int32

	DayBegin int32
	DayEnd   int32

	EveningBegin int32
	EveningEnd   int32

	NightBegin int32
	NightEnd   int32
}

// TimeOfDayHours devuelve exactamente las horas de inicio y fin de cada franja
// según OverworldConfig.TimesOfDay (OW_TIMES_OF_DAY en include/constants/rtc.h):
//   - Gen2:              Mañana [4,10), Día [10,18), Tarde [0,0), Noche [18,4)
//   - Gen3:              Mañana [0,0),  Día [12,24), Tarde [0,0), Noche [0,12)
//   - Gen4:              Mañana [4,10), Día [10,20), Tarde [0,0), Noche [20,4)
//   - <= Gen6 (1, 5, 6): Mañana [4,11), Día [11,18), Tarde [18,21), Noche [21,4)
//   - Gen7:              Mañana [6,10), Día [10,17), Tarde [17,18), Noche [18,6)
//   - >= Gen8 (8, 9+):   Mañana [6,10), Día [10,19), Tarde [19,20), Noche [20,6)
func (c OverworldConfig) TimeOfDayHours() TimeOfDayHours {
	switch {
	case c.TimesOfDay == constants.Gen2:
		// Evening doesn't exist in Gen 2
		return TimeOfDayHours{
			MorningBegin: 4,
			MorningEnd:   10,
			DayBegin:     10,
			DayEnd:       18,
			EveningBegin: 0,
			EveningEnd:   0,
			NightBegin:   18,
			NightEnd:     4,
		}
	case c.TimesOfDay == constants.Gen3:
		// Morning and evening don't exist in Gen 3
		return TimeOfDayHours{
			MorningBegin: 0,
			MorningEnd:   0,
			DayBegin:     12,
			DayEnd:       constants.HoursPerDay,
			EveningBegin: 0,
			EveningEnd:   0,
			NightBegin:   0,
			NightEnd:     12,
		}
	case c.TimesOfDay == constants.Gen4:
		// Evening doesn't exist in Gen 4
		return TimeOfDayHours{
			MorningBegin: 4,
			MorningEnd:   10,
			DayBegin:     10,
			DayEnd:       20,
			EveningBegin: 0,
			EveningEnd:   0,
			NightBegin:   20,
			NightEnd:     4,
		}
	case c.TimesOfDay <= constants.Gen6:
		// Gen 5 currently not included as the seasons change the times of day
		return TimeOfDayHours{
			MorningBegin: 4,
			MorningEnd:   11,
			DayBegin:     11,
			DayEnd:       18,
			EveningBegin: 18,
			EveningEnd:   21,
			NightBegin:   21,
			NightEnd:     4,
		}
	case c.TimesOfDay == constants.Gen7:
		// These are the Sun/Ultra Sun times
		return TimeOfDayHours{
			MorningBegin: 6,
			MorningEnd:   10,
			DayBegin:     10,
			DayEnd:       17,
			EveningBegin: 17,
			EveningEnd:   18,
			NightBegin:   18,
			NightEnd:     6,
		}
	default: // c.TimesOfDay >= constants.Gen8
		return TimeOfDayHours{
			MorningBegin: 6,
			MorningEnd:   10,
			DayBegin:     10,
			DayEnd:       19,
			EveningBegin: 19,
			EveningEnd:   20,
			NightBegin:   20,
			NightEnd:     6,
		}
	}
}
