// PBH Ref: src/rtc.c, include/rtc.h, src/overworld.c (L1649-1706 UpdateTimeOfDay)
package clock

import (
	"fmt"

	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/constants"
)

var numDaysInMonths = [constants.MonthCount]int32{
	constants.MonthJan - 1: 31,
	constants.MonthFeb - 1: 28,
	constants.MonthMar - 1: 31,
	constants.MonthApr - 1: 30,
	constants.MonthMay - 1: 31,
	constants.MonthJun - 1: 30,
	constants.MonthJul - 1: 31,
	constants.MonthAug - 1: 31,
	constants.MonthSep - 1: 30,
	constants.MonthOct - 1: 31,
	constants.MonthNov - 1: 30,
	constants.MonthDec - 1: 31,
}

var rtcDummy = RTCInfo{
	Year:  0,
	Month: uint8(constants.MonthJan),
	Day:   1,
}

// NumDaysInMonth devuelve el número base de días del mes (sin ajuste bisiesto) (PBH: sNumDaysInMonths).
func NumDaysInMonth(month constants.Month) int32 {
	if month < constants.MonthJan || month > constants.MonthDec {
		return 0
	}
	return numDaysInMonths[month-1]
}

// ConvertBcdToBinary decodifica un byte BCD a binario (PBH: ConvertBcdToBinary).
// Si useFakeRTC es true, devuelve el valor directamente sin decodificar BCD.
func ConvertBcdToBinary(bcd uint8, useFakeRTC bool) uint32 {
	if useFakeRTC {
		return uint32(bcd)
	}
	if bcd > 0x9F {
		return 0xFF
	}
	if (bcd & 0xF) <= 9 {
		return 10*uint32((bcd>>4)&0xF) + uint32(bcd&0xF)
	}
	return 0xFF
}

// ConvertBinaryToBcd codifica un valor decimal 0..99 a BCD de 1 byte.
func ConvertBinaryToBcd(val uint8) uint8 {
	if val > 99 {
		return 0x99
	}
	return ((val / 10) << 4) | (val % 10)
}

// IsLeapYear devuelve true si year es bisiesto según el calendario gregoriano (PBH: IsLeapYear).
func IsLeapYear(year uint32) bool {
	return (year%4 == 0 && year%100 != 0) || (year%400 == 0)
}

// ConvertDateToDayCount calcula el número de días acumulados desde el año 0 (2000) (PBH: ConvertDateToDayCount).
func ConvertDateToDayCount(year, month, day uint8) uint16 {
	var dayCount uint16
	for i := int32(year) - 1; i >= 0; i-- {
		dayCount += 365
		if IsLeapYear(uint32(i)) {
			dayCount++
		}
	}
	for i := int32(0); i < int32(month)-1; i++ {
		if i < int32(len(numDaysInMonths)) {
			dayCount += uint16(numDaysInMonths[i])
		}
	}
	if constants.Month(month) > constants.MonthFeb && IsLeapYear(uint32(year)) {
		dayCount++
	}
	dayCount += uint16(day)
	return dayCount
}

// RtcGetDayCount devuelve el conteo de días de un registro RTCInfo (PBH: RtcGetDayCount).
func RtcGetDayCount(rtc RTCInfo, useFakeRTC bool) uint16 {
	year := uint8(ConvertBcdToBinary(rtc.Year, useFakeRTC))
	month := uint8(ConvertBcdToBinary(rtc.Month, useFakeRTC))
	day := uint8(ConvertBcdToBinary(rtc.Day, useFakeRTC))
	return ConvertDateToDayCount(year, month, day)
}

// RtcCalcTimeDifference calcula la diferencia rtc - offset con acarreo exacto (PBH: RtcCalcTimeDifference).
func RtcCalcTimeDifference(rtc RTCInfo, offset TimeSpan, useFakeRTC bool) TimeSpan {
	days := RtcGetDayCount(rtc, useFakeRTC)
	res := TimeSpan{
		Seconds: int8(int32(ConvertBcdToBinary(rtc.Second, useFakeRTC)) - int32(offset.Seconds)),
		Minutes: int8(int32(ConvertBcdToBinary(rtc.Minute, useFakeRTC)) - int32(offset.Minutes)),
		Hours:   int8(int32(ConvertBcdToBinary(rtc.Hour, useFakeRTC)) - int32(offset.Hours)),
		Days:    int16(days) - offset.Days,
	}
	if res.Seconds < 0 {
		res.Seconds += constants.SecondsPerMinute
		res.Minutes--
	}
	if res.Minutes < 0 {
		res.Minutes += constants.MinutesPerHour
		res.Hours--
	}
	if res.Hours < 0 {
		res.Hours += constants.HoursPerDay
		res.Days--
	}
	return res
}

// CalcTimeDifference calcula la diferencia t2 - t1 con acarreo exacto (PBH: CalcTimeDifference).
func CalcTimeDifference(t1, t2 TimeSpan) TimeSpan {
	res := TimeSpan{
		Seconds: t2.Seconds - t1.Seconds,
		Minutes: t2.Minutes - t1.Minutes,
		Hours:   t2.Hours - t1.Hours,
		Days:    t2.Days - t1.Days,
	}
	if res.Seconds < 0 {
		res.Seconds += constants.SecondsPerMinute
		res.Minutes--
	}
	if res.Minutes < 0 {
		res.Minutes += constants.MinutesPerHour
		res.Hours--
	}
	if res.Hours < 0 {
		res.Hours += constants.HoursPerDay
		res.Days--
	}
	return res
}

// IsBetweenHours evalúa si hours cae en el rango [begin, end), soportando cruce de medianoche cuando end < begin (PBH: IsBetweenHours).
func IsBetweenHours(hours, begin, end int32) bool {
	if end < begin {
		return hours >= begin || hours < end
	}
	return hours >= begin && hours < end
}

// GenConfigTimeOfDay ajusta una franja horaria según las franjas existentes en owCfg.TimesOfDay (PBH: GenConfigTimeOfDay).
func GenConfigTimeOfDay(owCfg config.OverworldConfig, timeOfDay constants.TimeOfDay) constants.TimeOfDay {
	if timeOfDay >= constants.TimeLast {
		return timeOfDay
	}
	switch owCfg.TimesOfDay {
	case constants.Gen3:
		if timeOfDay == constants.TimeMorning || timeOfDay == constants.TimeEvening {
			timeOfDay++
		}
	case constants.Gen2, constants.Gen4:
		if timeOfDay == constants.TimeEvening {
			timeOfDay++
		}
	}
	return timeOfDay
}

// TryIncrementTimeOfDay avanza cíclicamente la franja horaria y aplica GenConfigTimeOfDay (PBH: TryIncrementTimeOfDay).
func TryIncrementTimeOfDay(owCfg config.OverworldConfig, timeOfDay constants.TimeOfDay) constants.TimeOfDay {
	if timeOfDay == constants.TimeLast {
		timeOfDay = constants.TimeFirst
	} else {
		timeOfDay++
	}
	return GenConfigTimeOfDay(owCfg, timeOfDay)
}

// TryDecrementTimeOfDay retrocede cíclicamente la franja horaria y aplica GenConfigTimeOfDay (PBH: TryDecrementTimeOfDay).
func TryDecrementTimeOfDay(owCfg config.OverworldConfig, timeOfDay constants.TimeOfDay) constants.TimeOfDay {
	if timeOfDay == constants.TimeFirst {
		timeOfDay = constants.TimeLast
	} else {
		timeOfDay--
	}
	return GenConfigTimeOfDay(owCfg, timeOfDay)
}

// FormatDecimalTimeWithoutSeconds formatea hora y minuto en formato 24h o 12h AM/PM (PBH: FormatDecimalTimeWithoutSeconds).
func FormatDecimalTimeWithoutSeconds(hour, minute int8, is24Hour bool) string {
	if is24Hour {
		return fmt.Sprintf("%02d:%02d", hour, minute)
	}
	displayHour := hour
	switch {
	case hour == 0:
		displayHour = 12
	case hour >= 13:
		displayHour = hour - 12
	}
	suffix := "AM"
	if hour >= 12 {
		suffix = "PM"
	}
	return fmt.Sprintf("%02d:%02d %s", displayHour, minute, suffix)
}

// RtcGetInfo lee la lectura actual del RTC (FakeRTC si está activo, NowFunc si se suministró o rtcDummy) (PBH: RtcGetInfo).
func (c *ClockState) RtcGetInfo() RTCInfo {
	if c.OwCfg.UseFakeRTC {
		if info, ok := c.FakeRtcGetRawInfo(); ok {
			return info
		}
	}
	if c.NowFunc != nil {
		return c.NowFunc()
	}
	return rtcDummy
}

// RtcCalcLocalTime recalcula LocalTime restando LocalTimeOffset a la lectura actual del RTC (PBH: RtcCalcLocalTime).
func (c *ClockState) RtcCalcLocalTime() TimeSpan {
	c.LastRTC = c.RtcGetInfo()
	c.LocalTime = RtcCalcTimeDifference(c.LastRTC, c.LocalTimeOffset, c.OwCfg.UseFakeRTC)
	return c.LocalTime
}

// RtcInitLocalTimeOffset inicializa el desplazamiento local de reloj a partir de hora y minuto (PBH: RtcInitLocalTimeOffset).
func (c *ClockState) RtcInitLocalTimeOffset(hour, minute int32) {
	c.RtcCalcLocalTimeOffset(0, hour, minute, 0)
}

// RtcCalcLocalTimeOffset calcula y guarda LocalTimeOffset para que el reloj local marque (days, hours, minutes, seconds)
// (PBH: RtcCalcLocalTimeOffset).
func (c *ClockState) RtcCalcLocalTimeOffset(days, hours, minutes, seconds int32) {
	c.LocalTime = TimeSpan{
		Days:    int16(days),
		Hours:   int8(hours),
		Minutes: int8(minutes),
		Seconds: int8(seconds),
	}
	if !c.OwCfg.UseFakeRTC {
		c.FakeRtcManuallySetTime(uint32(days), uint32(hours), uint32(minutes), uint32(seconds))
	}
	c.LastRTC = c.RtcGetInfo()
	c.LocalTimeOffset = RtcCalcTimeDifference(c.LastRTC, c.LocalTime, c.OwCfg.UseFakeRTC)
}

// RtcGetMinuteCount devuelve los minutos absolutos acumulados según el RTC actual (PBH: RtcGetMinuteCount).
// Nota de port: decodifica Hour/Minute con ConvertBcdToBinary para que sea exacto tanto en FakeRTC como en RTC BCD.
func (c *ClockState) RtcGetMinuteCount() uint32 {
	c.LastRTC = c.RtcGetInfo()
	dayCount := uint32(RtcGetDayCount(c.LastRTC, c.OwCfg.UseFakeRTC))
	hour := ConvertBcdToBinary(c.LastRTC.Hour, c.OwCfg.UseFakeRTC)
	minute := ConvertBcdToBinary(c.LastRTC.Minute, c.OwCfg.UseFakeRTC)
	return (constants.HoursPerDay*constants.MinutesPerHour)*dayCount + constants.MinutesPerHour*hour + minute
}

// RtcGetLocalDayCount devuelve el conteo de días del último RTC leído (PBH: RtcGetLocalDayCount).
func (c *ClockState) RtcGetLocalDayCount() uint32 {
	return uint32(RtcGetDayCount(c.LastRTC, c.OwCfg.UseFakeRTC))
}

// GetFullYear devuelve el año completo de la hora local actual (PBH: GetFullYear).
func (c *ClockState) GetFullYear() uint16 {
	c.RtcCalcLocalTime()
	return ConvertTimeToDateTime(c.LocalTime).Year
}

// GetMonth devuelve el mes de la hora local actual (PBH: GetMonth).
func (c *ClockState) GetMonth() constants.Month {
	c.RtcCalcLocalTime()
	return ConvertTimeToDateTime(c.LocalTime).Month
}

// GetDay devuelve el día del mes de la hora local actual (PBH: GetDay).
func (c *ClockState) GetDay() uint8 {
	c.RtcCalcLocalTime()
	return ConvertTimeToDateTime(c.LocalTime).Day
}

// GetDayOfWeek devuelve el día de la semana de la hora local actual (PBH: GetDayOfWeek).
func (c *ClockState) GetDayOfWeek() constants.Weekday {
	c.RtcCalcLocalTime()
	return ConvertTimeToDateTime(c.LocalTime).DayOfWeek
}

// UpdateTimeOfDay actualiza CurrentTimeOfDay usando los límites horarios de OverworldConfig.TimeOfDayHours
// (PBH: UpdateTimeOfDay en src/overworld.c:1649-1706, sin blending de paletas GBA).
func (c *ClockState) UpdateTimeOfDay() constants.TimeOfDay {
	c.RtcCalcLocalTime()
	hours := int32(c.LocalTime.Hours)
	if c.HoursOverride != 0 {
		hours = c.HoursOverride
	}

	bounds := c.OwCfg.TimeOfDayHours()
	morningMiddle := bounds.MorningBegin + ((bounds.MorningEnd - bounds.MorningBegin) / 2)

	switch {
	case IsBetweenHours(hours, bounds.MorningBegin, morningMiddle):
		c.CurrentTimeOfDay = constants.TimeMorning
	case IsBetweenHours(hours, morningMiddle, bounds.MorningEnd):
		c.CurrentTimeOfDay = constants.TimeMorning
	case IsBetweenHours(hours, bounds.EveningBegin, bounds.EveningEnd):
		c.CurrentTimeOfDay = constants.TimeEvening
	case IsBetweenHours(hours, bounds.NightBegin, bounds.NightBegin+1):
		c.CurrentTimeOfDay = constants.TimeNight
	case IsBetweenHours(hours, bounds.NightBegin, bounds.NightEnd):
		c.CurrentTimeOfDay = constants.TimeNight
	default:
		c.CurrentTimeOfDay = constants.TimeDay
	}
	return c.CurrentTimeOfDay
}

// GetTimeOfDay recalcula y devuelve la franja horaria actual (PBH: GetTimeOfDay).
func (c *ClockState) GetTimeOfDay() constants.TimeOfDay {
	return c.UpdateTimeOfDay()
}

// GetTimeOfDayForDex devuelve la franja horaria aplicable a encuentros/Pokédex según OW_TIME_OF_DAY_ENCOUNTERS
// (PBH: GetTimeOfDayForDex).
func (c *ClockState) GetTimeOfDayForDex() constants.TimeOfDay {
	tod := constants.TimeOfDayDefault
	if c.OwCfg.TimeOfDayEncounters {
		tod = c.GetTimeOfDay()
	}
	return GenConfigTimeOfDay(c.OwCfg, tod)
}
