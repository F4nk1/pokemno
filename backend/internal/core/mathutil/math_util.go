// PBH Ref: src/math_util.c, include/math_util.h

package mathutil

// Mul16 multiplica dos valores en punto fijo Q8.8 (int16) truncando hacia cero.
func Mul16(x, y int16) int16 {
	result := int32(x) * int32(y)
	result /= 256
	return int16(result)
}

// Mul16Shift multiplica dos int16 escalando hacia abajo por 1<<s (truncado hacia cero).
func Mul16Shift(s uint8, x, y int16) int16 {
	if s >= 31 {
		return 0
	}
	divisor := int32(1) << s
	result := int32(x) * int32(y)
	result /= divisor
	return int16(result)
}

// Mul32 multiplica dos valores en punto fijo Q24.8 (int32) truncando hacia cero.
func Mul32(x, y int32) int32 {
	result := int64(x) * int64(y)
	result /= 256
	return int32(result)
}

// Div16 divide dos valores en punto fijo Q8.8 (int16), devolviendo 0 si y == 0.
// Promueve explícitamente a int32 antes del desplazamiento << 8 para preservar la
// promoción de enteros de C.
func Div16(x, y int16) int16 {
	if y == 0 {
		return 0
	}
	return int16((int32(x) << 8) / int32(y))
}

// Div16Shift divide dos int16 desplazando x a la izquierda s bits en int32, devolviendo 0 si y == 0.
func Div16Shift(s uint8, x, y int16) int16 {
	if y == 0 {
		return 0
	}
	return int16((int32(x) << s) / int32(y))
}

// Div32 divide dos valores en punto fijo Q24.8 (int32), devolviendo 0 si y == 0.
func Div32(x, y int32) int32 {
	if y == 0 {
		return 0
	}
	return int32((int64(x) * 256) / int64(y))
}

// Inv16 calcula el inverso en punto fijo Q8.8 (0x10000 / y).
// En Go protege y == 0 devolviendo 0 para evitar panic en el servidor.
func Inv16(y int16) int16 {
	if y == 0 {
		return 0
	}
	const x int32 = 0x10000
	return int16(x / int32(y))
}

// Inv16Shift calcula el inverso desplazado ((0x100 << s) / y).
// En Go protege y == 0 devolviendo 0 para evitar panic en el servidor.
func Inv16Shift(s uint8, y int16) int16 {
	if y == 0 {
		return 0
	}
	x := int32(0x100) << s
	return int16(x / int32(y))
}

// Inv32 calcula el inverso en punto fijo Q24.8 (0x10000 / y).
// En Go protege y == 0 devolviendo 0 para evitar panic en el servidor.
func Inv32(y int32) int32 {
	if y == 0 {
		return 0
	}
	const x int64 = 0x10000
	return int32(x / int64(y))
}

// Exponent calcula x^y en aritmética modular uint32 (wrapping idéntico a u32 en C).
func Exponent(x, y uint32) uint32 {
	var result uint32 = 1
	for index := uint32(0); index < y; index++ {
		result *= x
	}
	return result
}
