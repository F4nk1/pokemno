// PBH Ref: include/constants/rtc.h
package constants

// TimeOfDay identifica las franjas horarias del día (enum TimeOfDay).
// TimesOfDayCount debe permanecer siempre al final (PBH: "TIMES_OF_DAY_COUNT must be last or things will break").
//
// Notas de port:
//   - Se descartan los flags de diagnóstico del chip físico SiiRTC de GBA:
//     RTC_INIT_ERROR, RTC_INIT_WARNING, RTC_ERR_12HOUR_CLOCK, RTC_ERR_POWER_FAILURE,
//     RTC_ERR_INVALID_YEAR..SECOND y RTC_ERR_FLAG_MASK.
//   - Los límites horarios por generación (#if OW_TIMES_OF_DAY: MORNING_HOUR_BEGIN/END,
//     DAY_HOUR_BEGIN/END, EVENING_HOUR_BEGIN/END, NIGHT_HOUR_BEGIN/END) viven en
//     config.OverworldConfig.TimeOfDayHours() junto a OW_TIMES_OF_DAY.
type TimeOfDay uint8

const (
	TimeMorning TimeOfDay = iota
	TimeDay
	TimeEvening
	TimeNight
	TimesOfDayCount
)

// Constantes de límites para incrementar/decrementar y valor por defecto de franja horaria.
const (
	TimeFirst        TimeOfDay = 0
	TimeLast         TimeOfDay = TimesOfDayCount - 1
	TimeOfDayDefault TimeOfDay = 0
)
