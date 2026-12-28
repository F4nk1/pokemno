// PBH Ref:
//   - include/gba/syscall.h (Sqrt -> ISqrt, usado en la fórmula de captura en src/battle_script_commands.c)
//   - src/battle_main.c (Factorial, usado en desempates de velocidad)
//   - include/global.h (SAFE_DIV -> SafeDiv, DIV_ROUND_UP -> DivRoundUp, ROUND_BITS_TO_BYTES -> RoundBitsToBytes)

package mathutil

// ISqrt calcula la raíz cuadrada entera truncada hacia abajo (floor(sqrt(num))),
// equivalente determinista sin punto flotante a la syscall BIOS Sqrt(u32) de GBA.
func ISqrt(num uint32) uint16 {
	var res uint32
	bit := uint32(1) << 30 // Mayor potencia de 4 <= MaxUint32 (4^15)
	for bit > num {
		bit >>= 2
	}
	for bit != 0 {
		if num >= res+bit {
			num -= res + bit
			res = (res >> 1) + bit
		} else {
			res >>= 1
		}
		bit >>= 2
	}
	return uint16(res)
}

// Factorial calcula n! (src/battle_main.c), usado en desempates de velocidad.
// Preserva el comportamiento exacto de PBH: para n <= 1 devuelve 1.
// Dominio exacto sin overflow en int32: 0 <= n <= 12 (12! = 479001600).
func Factorial(n int32) int32 {
	var f int32 = 1
	for i := int32(2); i <= n; i++ {
		f *= i
	}
	return f
}

// Integer agrupa todos los tipos enteros de Go para helpers matemáticos genéricos.
type Integer interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr
}

// SafeDiv divide a entre b devolviendo 0 si b == 0 (SAFE_DIV en include/global.h).
// Nota: para enteros con signo, en Go MinInt / -1 envuelve a MinInt sin panic.
func SafeDiv[T Integer](a, b T) T {
	if b == 0 {
		return 0
	}
	return a / b
}

// DivRoundUp divide val entre roundBy redondeando hacia arriba sin riesgo de overflow
// (DIV_ROUND_UP en include/global.h). Devuelve 0 si roundBy == 0.
func DivRoundUp(val, roundBy uint32) uint32 {
	if roundBy == 0 {
		return 0
	}
	q := val / roundBy
	if val%roundBy != 0 {
		q++
	}
	return q
}

// RoundBitsToBytes devuelve el mínimo de bytes necesarios para almacenar numBits bits
// (ROUND_BITS_TO_BYTES en include/global.h).
func RoundBitsToBytes(numBits uint32) uint32 {
	return DivRoundUp(numBits, 8)
}
