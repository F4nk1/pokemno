// PBH Ref: include/constants/siirtc.h
package constants

// Constantes puras de tiempo y calendario de include/constants/siirtc.h.
//
// Notas de port:
//   - Se descartan los bits de control del chip físico Seiko S-3511A de GBA:
//     SIIRTCINFO_INTFE, SIIRTCINFO_INTME, SIIRTCINFO_INTAE, SIIRTCINFO_24HOUR y SIIRTCINFO_POWER.
const (
	HoursPerDay      = 24
	MinutesPerHour   = 60
	SecondsPerMinute = 60
)

// Weekday identifica el día de la semana (enum Weekday).
type Weekday uint8

const (
	WeekdaySun Weekday = iota
	WeekdayMon
	WeekdayTue
	WeekdayWed
	WeekdayThu
	WeekdayFri
	WeekdaySat
	WeekdayCount
)

// Month identifica el mes del año (1..12, enum Month).
type Month uint8

const (
	MonthJan Month = 1
	MonthFeb Month = 2
	MonthMar Month = 3
	MonthApr Month = 4
	MonthMay Month = 5
	MonthJun Month = 6
	MonthJul Month = 7
	MonthAug Month = 8
	MonthSep Month = 9
	MonthOct Month = 10
	MonthNov Month = 11
	MonthDec Month = 12

	MonthCount = MonthDec
)
