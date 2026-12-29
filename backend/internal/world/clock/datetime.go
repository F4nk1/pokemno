// PBH Ref: src/datetime.c, include/datetime.h, include/siirtc.h (struct SiiRtcInfo), include/global.h (struct Time)
package clock

import (
	"time"

	"github.com/F4nk1/pokemno/backend/internal/constants"
)

// DateTime representa fecha y hora de calendario completas (PBH: struct DateTime).
type DateTime struct {
	Year      uint16
	Month     constants.Month
	Day       uint8
	DayOfWeek constants.Weekday
	Hour      uint8
	Minute    uint8
	Second    uint8
}

// RTCInfo representa los campos de calendario del reloj en tiempo real (PBH: struct SiiRtcInfo sin status hardware GBA).
// Cuando OverworldConfig.UseFakeRTC es false, Year/Month/Day/Hour/Minute/Second siguen codificación BCD
// como el chip S-3511A; cuando UseFakeRTC es true, almacenan enteros binarios directos (Year = offset desde 2000).
type RTCInfo struct {
	Year      uint8
	Month     uint8
	Day       uint8
	DayOfWeek uint8
	Hour      uint8
	Minute    uint8
	Second    uint8
}

// TimeSpan representa una duración o desplazamiento temporal con signo (PBH: struct Time en include/global.h).
type TimeSpan struct {
	Days    int16
	Hours   int8
	Minutes int8
	Seconds int8
}

var gen3Epoch = DateTime{
	Year:      2000,
	Month:     constants.MonthJan,
	Day:       1,
	DayOfWeek: constants.WeekdaySat,
	Hour:      0,
	Minute:    0,
	Second:    0,
}

// Gen3Epoch devuelve el origen de época Gen 3: 2000-01-01 00:00:00 sábado (PBH: gGen3Epoch).
func Gen3Epoch() DateTime {
	return gen3Epoch
}

// DateTimeAddDays suma days días a dt respetando meses, años bisiestos y día de la semana (PBH: DateTime_AddDays).
func DateTimeAddDays(dt *DateTime, days uint32) {
	if dt == nil {
		return
	}
	for days > 0 {
		monthDays := NumDaysInMonth(dt.Month)
		if dt.Month == constants.MonthFeb && IsLeapYear(uint32(dt.Year)) {
			monthDays++
		}
		var remainingDaysInMonth uint32
		if int32(dt.Day) < monthDays {
			remainingDaysInMonth = uint32(monthDays - int32(dt.Day))
		}
		if days > remainingDaysInMonth {
			dt.Day = 1
			dt.Month++
			if dt.Month > constants.MonthDec {
				dt.Month = constants.MonthJan
				dt.Year++
			}
			days -= remainingDaysInMonth + 1
			dt.DayOfWeek = constants.Weekday((uint32(dt.DayOfWeek) + remainingDaysInMonth + 1) % uint32(constants.WeekdayCount))
		} else {
			dt.Day += uint8(days)
			dt.DayOfWeek = constants.Weekday((uint32(dt.DayOfWeek) + days) % uint32(constants.WeekdayCount))
			days = 0
		}
	}
}

// DateTimeAddHours suma hours horas a dt propagando el acarreo de días (PBH: DateTime_AddHours).
func DateTimeAddHours(dt *DateTime, hours uint32) {
	if dt == nil {
		return
	}
	total := uint32(dt.Hour) + hours
	days := total / constants.HoursPerDay
	dt.Hour = uint8(total % constants.HoursPerDay)
	DateTimeAddDays(dt, days)
}

// DateTimeAddMinutes suma minutes minutos a dt propagando el acarreo de horas (PBH: DateTime_AddMinutes).
func DateTimeAddMinutes(dt *DateTime, minutes uint32) {
	if dt == nil {
		return
	}
	total := uint32(dt.Minute) + minutes
	hours := total / constants.MinutesPerHour
	dt.Minute = uint8(total % constants.MinutesPerHour)
	DateTimeAddHours(dt, hours)
}

// DateTimeAddSeconds suma seconds segundos a dt propagando el acarreo de minutos (PBH: DateTime_AddSeconds).
func DateTimeAddSeconds(dt *DateTime, seconds uint32) {
	if dt == nil {
		return
	}
	total := uint32(dt.Second) + seconds
	minutes := total / constants.SecondsPerMinute
	dt.Second = uint8(total % constants.SecondsPerMinute)
	DateTimeAddMinutes(dt, minutes)
}

// ConvertDateTimeToRTC convierte DateTime a RTCInfo con Year relativo a Gen3Epoch.Year (PBH: ConvertDateTimeToRtc).
func ConvertDateTimeToRTC(dt DateTime) RTCInfo {
	return RTCInfo{
		Second:    dt.Second,
		Minute:    dt.Minute,
		Hour:      dt.Hour,
		Day:       dt.Day,
		DayOfWeek: uint8(dt.DayOfWeek),
		Month:     uint8(dt.Month),
		Year:      uint8(dt.Year - gen3Epoch.Year),
	}
}

// ConvertRTCToDateTime convierte RTCInfo a DateTime sumando Gen3Epoch.Year (PBH: ConvertRtcToDateTime).
func ConvertRTCToDateTime(rtc RTCInfo) DateTime {
	return DateTime{
		Second:    rtc.Second,
		Minute:    rtc.Minute,
		Hour:      rtc.Hour,
		Day:       rtc.Day,
		DayOfWeek: constants.Weekday(rtc.DayOfWeek),
		Month:     constants.Month(rtc.Month),
		Year:      gen3Epoch.Year + uint16(rtc.Year),
	}
}

// ConvertTimeToDateTime convierte un TimeSpan desde la época Gen 3 a DateTime (PBH: ConvertTimeToDateTime).
func ConvertTimeToDateTime(timeSinceEpoch TimeSpan) DateTime {
	result := gen3Epoch
	if timeSinceEpoch.Seconds > 0 {
		DateTimeAddSeconds(&result, uint32(timeSinceEpoch.Seconds))
	}
	if timeSinceEpoch.Minutes > 0 {
		DateTimeAddMinutes(&result, uint32(timeSinceEpoch.Minutes))
	}
	if timeSinceEpoch.Hours > 0 {
		DateTimeAddHours(&result, uint32(timeSinceEpoch.Hours))
	}
	if timeSinceEpoch.Days > 0 {
		DateTimeAddDays(&result, uint32(timeSinceEpoch.Days))
	}
	return result
}

// RTCInfoFromGoTime construye un RTCInfo a partir de un time.Time estándar de Go.
// Si encodeBCD es true (modo RTC real), codifica Year/Month/Day/Hour/Minute/Second en BCD.
func RTCInfoFromGoTime(t time.Time, encodeBCD bool) RTCInfo {
	yearOffset := t.Year() - int(gen3Epoch.Year)
	if yearOffset < 0 {
		yearOffset = 0
	}
	if yearOffset > 99 {
		yearOffset %= 100
	}
	info := RTCInfo{
		Year:      uint8(yearOffset),
		Month:     uint8(t.Month()),
		Day:       uint8(t.Day()),
		DayOfWeek: uint8(t.Weekday()),
		Hour:      uint8(t.Hour()),
		Minute:    uint8(t.Minute()),
		Second:    uint8(t.Second()),
	}
	if encodeBCD {
		info.Year = ConvertBinaryToBcd(info.Year)
		info.Month = ConvertBinaryToBcd(info.Month)
		info.Day = ConvertBinaryToBcd(info.Day)
		info.Hour = ConvertBinaryToBcd(info.Hour)
		info.Minute = ConvertBinaryToBcd(info.Minute)
		info.Second = ConvertBinaryToBcd(info.Second)
	}
	return info
}
