// PBH Ref: src/trig.c, include/trig.h

package mathutil

// sineQuarterTable almacena el primer cuarto de onda [0..64] de sin(x*(π/128))
// en punto fijo Q8.8 (1.0 = 256). Por simetría exacta reconstruye bit a bit
// los 320 valores de gSineTable de PBH sin usar punto flotante.
var sineQuarterTable = [65]int16{
	0, 6, 12, 18, 25, 31, 37, 43,
	49, 56, 62, 68, 74, 80, 86, 92,
	97, 103, 109, 115, 120, 126, 131, 136,
	142, 147, 152, 157, 162, 167, 171, 176,
	181, 185, 189, 193, 197, 201, 205, 209,
	212, 216, 219, 222, 225, 228, 231, 234,
	236, 238, 241, 243, 244, 246, 248, 249,
	251, 252, 253, 254, 254, 255, 255, 255,
	256,
}

// sineDegreeQuarterTable almacena el primer cuarto de onda [0°..90°] de sin(x°)
// en punto fijo Q4.12 (1.0 = 4096). Por simetría exacta reconstruye bit a bit
// los 180 valores de gSineDegreeTable de PBH sin usar punto flotante.
var sineDegreeQuarterTable = [91]int16{
	0, 71, 143, 214, 286, 357, 428, 499,
	570, 641, 711, 782, 852, 921, 991, 1060,
	1129, 1198, 1266, 1334, 1401, 1468, 1534, 1600,
	1666, 1731, 1796, 1860, 1923, 1986, 2048, 2110,
	2171, 2231, 2290, 2349, 2408, 2465, 2522, 2578,
	2633, 2687, 2741, 2793, 2845, 2896, 2946, 2996,
	3044, 3091, 3138, 3183, 3228, 3271, 3314, 3355,
	3396, 3435, 3474, 3511, 3547, 3582, 3617, 3650,
	3681, 3712, 3742, 3770, 3798, 3824, 3849, 3873,
	3896, 3917, 3937, 3956, 3974, 3991, 4006, 4021,
	4034, 4046, 4056, 4065, 4073, 4080, 4086, 4090,
	4093, 4095, 4096,
}

// SineTable devuelve el valor equivalente a gSineTable[index] en formato Q8.8
// (sin(index*(π/128))), aplicando envolvente segura módulo 256 (uint8(index))
// para evitar accesos fuera de rango con índices negativos o >= 256.
func SineTable(index int16) int16 {
	i := uint8(index)
	switch {
	case i <= 64:
		return sineQuarterTable[i]
	case i <= 128:
		return sineQuarterTable[128-i]
	case i <= 192:
		return -sineQuarterTable[i-128]
	default:
		return -sineQuarterTable[256-int(i)]
	}
}

// Sin calcula (amplitude * gSineTable[index]) >> 8 en int32 (desplazamiento aritmético
// idéntico a C en GBA).
func Sin(index, amplitude int16) int16 {
	return int16((int32(amplitude) * int32(SineTable(index))) >> 8)
}

// Cos calcula (amplitude * gSineTable[index+64]) >> 8 en int32 (desplazamiento aritmético
// idéntico a C en GBA).
func Cos(index, amplitude int16) int16 {
	return int16((int32(amplitude) * int32(SineTable(index+64))) >> 8)
}

// Sin2 devuelve sin(angle°) en punto fijo Q4.12, idéntico a Sin2(u16 angle) de PBH.
func Sin2(angle uint16) int16 {
	angleMod := int(angle % 180)
	if angleMod > 90 {
		angleMod = 180 - angleMod
	}
	value := sineDegreeQuarterTable[angleMod]
	if (angle/180)&1 != 0 {
		return -value
	}
	return value
}

// Cos2 devuelve cos(angle°) en punto fijo Q4.12, idéntico a Cos2(u16 angle) de PBH.
func Cos2(angle uint16) int16 {
	return Sin2(angle + 90)
}
