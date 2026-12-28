// PBH Ref: include/mon_markings.h, src/mon_markings.c
// Nota de portado: toda la lógica de sprites, tiles 4bpp, DMA y menú GBA de src/mon_markings.c
// pertenece al cliente y se descarta; aquí se conserva el modelo de marcas de 4 bits de servidor.
package entity

// NumMonMarkings es el número de marcas soportadas por BoxPokemon (círculo, cuadrado, triángulo, corazón).
const (
	NumMonMarkings       = 4
	MarkingsMask   uint8 = (1 << NumMonMarkings) - 1
)

// MonMarking identifica cada uno de los 4 símbolos de marca de Pokémon (PBH: sAnims_MenuSprite).
type MonMarking uint8

const (
	MarkingCircle MonMarking = iota
	MarkingSquare
	MarkingTriangle
	MarkingHeart
)

// HasMarking indica si la marca especificada está activa en la máscara de bits.
func HasMarking(markings uint8, m MonMarking) bool {
	if m >= NumMonMarkings {
		return false
	}
	return (markings & (1 << m)) != 0
}

// SetMarking activa o desactiva una marca individual en la máscara de 4 bits.
func SetMarking(markings uint8, m MonMarking, active bool) uint8 {
	markings &= MarkingsMask
	if m >= NumMonMarkings {
		return markings
	}
	if active {
		return markings | (1 << m)
	}
	return markings &^ (1 << m)
}

// ToggleMarking invierte el estado de una marca individual (PBH: HandleMonMarkingsMenuInput).
func ToggleMarking(markings uint8, m MonMarking) uint8 {
	markings &= MarkingsMask
	if m >= NumMonMarkings {
		return markings
	}
	return markings ^ (1 << m)
}

// UnpackMarkings expande la máscara de 4 bits en un arreglo booleano (PBH: OpenMonMarkingsMenu).
func UnpackMarkings(markings uint8) [NumMonMarkings]bool {
	var out [NumMonMarkings]bool
	for i := 0; i < NumMonMarkings; i++ {
		out[i] = ((markings >> i) & 1) != 0
	}
	return out
}

// PackMarkings compacta el arreglo de 4 marcas en la máscara de bits de BoxPokemon (PBH: SELECTION_OK).
func PackMarkings(arr [NumMonMarkings]bool) uint8 {
	var markings uint8
	for i := 0; i < NumMonMarkings; i++ {
		if arr[i] {
			markings |= 1 << i
		}
	}
	return markings
}
