// PBH Ref: include/fpmath.h

package mathutil

// Q4_12 representa un número en punto fijo con signo Q4.12 (int16).
type Q4_12 int16

// UQ4_12 representa un número en punto fijo sin signo UQ4.12 (uint32).
type UQ4_12 uint32

const (
	Q4_12Shift  = 12
	UQ4_12Shift = 12

	// Extensión agregada en Go (no existe como macro con nombre propio en include/fpmath.h):
	// en PBH se escribe UQ_4_12(1.0) / Q_4_12(1.0) como macro constante incluso en etiquetas case;
	// en Go ToUQ4_12(1.0) es una función y no puede usarse en const/case, por lo que se definen
	// aquí las constantes equivalentes de unidad (4096).
	Q4_12One  Q4_12  = 1 << Q4_12Shift
	UQ4_12One UQ4_12 = 1 << UQ4_12Shift

	// Valores de redondeo para formato Q4.12 / UQ4.12 (0.5 en escala 1<<12 = 2048).
	Q4_12Round         = 1 << (Q4_12Shift - 1)
	UQ4_12Round UQ4_12 = 1 << (UQ4_12Shift - 1)
)

// ToQ8_8 convierte un número a formato de punto fijo Q8.8 (int16).
func ToQ8_8(n float64) int16 {
	return int16(n * 256)
}

// ToQ4_12 convierte un número a formato de punto fijo Q4.12 (int16).
func ToQ4_12(n float64) Q4_12 {
	return Q4_12(n * 4096)
}

// ToUQ4_12 convierte un número a formato de punto fijo UQ4.12 redondeando al más cercano.
// Valores <= 0 devuelven 0 para evitar conversiones float64->uint32 dependientes de arquitectura.
func ToUQ4_12(n float64) UQ4_12 {
	if n <= 0 {
		return 0
	}
	return UQ4_12(n*4096 + 0.5)
}

// ToUQ4_12Floored convierte un número a formato de punto fijo UQ4.12 truncando hacia abajo.
// Valores <= 0 devuelven 0 para evitar conversiones float64->uint32 dependientes de arquitectura.
func ToUQ4_12Floored(n float64) UQ4_12 {
	if n <= 0 {
		return 0
	}
	return UQ4_12(n * 4096)
}

// ToQ24_8 convierte un entero a formato de punto fijo Q24.8 (int32).
func ToQ24_8(n int32) int32 {
	return n << 8
}

// Q8_8ToInt convierte un número Q8.8 a entero regular (truncando hacia cero).
func Q8_8ToInt(n int16) int32 {
	return int32(n) / 256
}

// Q4_12ToInt convierte un número Q4.12 a entero regular (truncando hacia cero).
func Q4_12ToInt(n Q4_12) int32 {
	return int32(n) / 4096
}

// UQ4_12ToInt convierte un número UQ4.12 a entero sin signo regular.
func UQ4_12ToInt(n UQ4_12) uint32 {
	return uint32(n) / 4096
}

// Q24_8ToInt convierte un número Q24.8 a entero regular mediante desplazamiento aritmético.
func Q24_8ToInt(n int32) int32 {
	return n >> 8
}

// Aritmética básica para UQ4_12 (sin comprobación de overflow, fiel a include/fpmath.h).

// UQ4_12Add suma dos valores UQ4_12.
func UQ4_12Add(a, b UQ4_12) UQ4_12 {
	return a + b
}

// UQ4_12Subtract resta dos valores UQ4_12.
func UQ4_12Subtract(a, b UQ4_12) UQ4_12 {
	return a - b
}

// UQ4_12Multiply multiplica dos valores UQ4_12 redondeando .5 hacia arriba.
func UQ4_12Multiply(a, b UQ4_12) UQ4_12 {
	product := uint32(a) * uint32(b)
	return UQ4_12((product + uint32(UQ4_12Round)) >> UQ4_12Shift)
}

// UQ4_12MultiplyHalfDown multiplica dos valores UQ4_12 redondeando .5 hacia abajo.
func UQ4_12MultiplyHalfDown(a, b UQ4_12) UQ4_12 {
	product := uint32(a) * uint32(b)
	return UQ4_12((product + uint32(UQ4_12Round) - 1) >> UQ4_12Shift)
}

// UQ4_12Divide divide dos valores UQ4_12 devolviendo 0 si divisor == 0.
func UQ4_12Divide(dividend, divisor UQ4_12) UQ4_12 {
	if divisor == 0 {
		return 0
	}
	return (dividend << UQ4_12Shift) / divisor
}

// UQ4_12MultiplyByIntHalfDown multiplica value por el modificador UQ4_12 y devuelve
// un entero redondeado al más cercano (redondeando n.5 hacia abajo).
func UQ4_12MultiplyByIntHalfDown(modifier UQ4_12, value uint32) uint32 {
	return UQ4_12ToInt(UQ4_12(uint32(modifier)*value) + UQ4_12Round - 1)
}

// UQ4_12MultiplyByIntHalfUp multiplica value por el modificador UQ4_12 y devuelve
// un entero redondeado al más cercano (redondeando n.5 hacia arriba).
func UQ4_12MultiplyByIntHalfUp(modifier UQ4_12, value uint32) uint32 {
	return UQ4_12ToInt(UQ4_12(uint32(modifier)*value) + UQ4_12Round)
}