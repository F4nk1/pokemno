// PBH Ref: include/walda_phrase.h, src/walda_phrase.c, src/pokemon_storage_system.c:9767-9836
package lobby

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/mon/storage"
)

// Constantes del algoritmo de 75 bits de la frase secreta de Walda (PBH: src/walda_phrase.c:18-40).
const (
	waldaBitsPerLetter         = 5
	waldaNumWallpaperDataBytes = 9

	WaldaPhraseChanged  uint16 = 0
	WaldaPhraseNoChange uint16 = 1
	WaldaPhraseEmpty    uint16 = 2

	// Frase por defecto en PBH cuando la frase guardada está vacía (gText_Peekaboo en src/strings.c:949).
	WaldaDefaultPeekabooPhrase = "Bebita linda"
)

// sWaldaLettersTable: alfabeto de 32 símbolos (5 bits cada uno), excluyendo vocales y X/Y/l/r/t/v/w/z
// (PBH: src/walda_phrase.c:23-33).
var waldaLettersTable = [32]byte{
	'B', 'C', 'D', 'F', 'G', 'H', 'J', 'K', 'L', 'M', 'N', 'P', 'Q', 'R', 'S', 'T', 'V', 'W', 'Z',
	'b', 'c', 'd', 'f', 'g', 'h', 'j', 'k', 'm', 'n', 'p', 'q', 's',
}

// WaldaWallpaperResult almacena los parámetros decodificados de una frase secreta válida de Walda.
type WaldaWallpaperResult struct {
	BackgroundColor uint16 // RGB555 little-endian (data[0..1])
	ForegroundColor uint16 // RGB555 little-endian (data[2..3])
	IconID          uint8  // data[4] (0..29 aplicados por PokemonStorage)
	PatternID       uint8  // data[5] (0..15 aplicados por PokemonStorage)
}

// TryBufferWaldaPhrase devuelve la frase guardada de Walda o false si está vacía
// (PBH: TryBufferWaldaPhrase en src/walda_phrase.c:57-67).
func TryBufferWaldaPhrase(ps *storage.PokemonStorage) (string, bool) {
	if ps == nil || ps.IsWaldaPhraseEmpty() {
		return "", false
	}
	return ps.GetWaldaPhrase(), true
}

// HandleWaldaPhraseInput evalúa la entrada del jugador al cambiar la frase de Walda
// (PBH: CB2_HandleGivenWaldaPhrase en src/walda_phrase.c:76-94).
func HandleWaldaPhraseInput(ps *storage.PokemonStorage, input string) (caseResult uint16, savedPhrase string) {
	if input == "" {
		if ps == nil || ps.IsWaldaPhraseEmpty() {
			return WaldaPhraseEmpty, WaldaDefaultPeekabooPhrase
		}
		return WaldaPhraseNoChange, ps.GetWaldaPhrase()
	}
	if ps != nil && !ps.IsWaldaPhraseEmpty() && ps.GetWaldaPhrase() == input {
		return WaldaPhraseNoChange, input
	}
	if ps != nil {
		ps.SetWaldaPhrase(input)
	}
	return WaldaPhraseChanged, input
}

// TryGetWallpaperWithWaldaPhrase valida la frase almacenada contra los 16 bits bajos del Trainer ID
// y, si es válida, desbloquea y guarda colores, icono y patrón en PokemonStorage
// (PBH: TryGetWallpaperWithWaldaPhrase en src/walda_phrase.c:96-114).
func TryGetWallpaperWithWaldaPhrase(ps *storage.PokemonStorage, trainerID uint32) (WaldaWallpaperResult, bool) {
	if ps == nil {
		return WaldaWallpaperResult{}, false
	}
	res, ok := TryCalculateWaldaWallpaper(ps.GetWaldaPhrase(), uint16(trainerID))
	if !ok {
		return WaldaWallpaperResult{}, false
	}
	// Nota PBH: SetWaldaWallpaperPatternID / SetWaldaWallpaperIconID ignoran silenciosamente IDs fuera de rango
	// (>=16 / >=30), mientras patternUnlocked y los colores siempre se actualizan.
	ps.SetWaldaWallpaperLockedOrUnlocked(true)
	ps.SetWaldaWallpaperColors(res.BackgroundColor, res.ForegroundColor)
	ps.SetWaldaWallpaperIconID(res.IconID)
	ps.SetWaldaWallpaperPatternID(res.PatternID)
	return res, true
}

// TryCalculateWaldaWallpaper ejecuta el algoritmo exacto de 75 bits -> 72 bits, rotaciones, XOR y checksum TID
// (PBH: TryCalculateWallpaper en src/walda_phrase.c:129-197).
func TryCalculateWaldaWallpaper(phrase string, trainerID uint16) (WaldaWallpaperResult, bool) {
	if len(phrase) != constants.WaldaPhraseLength {
		return WaldaWallpaperResult{}, false
	}

	// Paso 1: mapear cada carácter a su índice de 5 bits en waldaLettersTable.
	var charsByTableID [constants.WaldaPhraseLength]byte
	for i := 0; i < constants.WaldaPhraseLength; i++ {
		idx := lookupWaldaLetter(phrase[i])
		if idx < 0 {
			return WaldaWallpaperResult{}, false
		}
		charsByTableID[i] = byte(idx)
	}

	// Paso 2: empaquetar 72 bits (14 * 5 + 2) y verificar los 3 bits de envoltura.
	var data [waldaNumWallpaperDataBytes]byte
	for i := 0; i < constants.WaldaPhraseLength-1; i++ {
		bits := getWallpaperDataBits(charsByTableID[:], 3+8*i, waldaBitsPerLetter)
		setWallpaperDataBits(data[:], waldaBitsPerLetter*i, waldaBitsPerLetter, bits)
	}
	top2 := getWallpaperDataBits(charsByTableID[:], 3+8*(constants.WaldaPhraseLength-1), 2)
	setWallpaperDataBits(data[:], waldaBitsPerLetter*(constants.WaldaPhraseLength-1), 2, top2)

	// Verificación de los 3 bits de wrap-around: top 3 bits de data[0] == bottom 3 bits de charsByTableID[14].
	if getWallpaperDataBits(data[:], 0, 3) != getWallpaperDataBits(charsByTableID[:], 117, 3) {
		return WaldaWallpaperResult{}, false
	}

	// Paso 3: rotaciones circulares a la izquierda y desenmascarado XOR.
	rotateWallpaperDataLeft(data[:], waldaNumWallpaperDataBytes, 21)
	key := data[8]
	rotateWallpaperDataLeft(data[:], waldaNumWallpaperDataBytes-1, int(key&0x0F))
	maskWallpaperData(data[:], waldaNumWallpaperDataBytes-1, key>>4)

	// Paso 4: verificación de checksum de 16 bits con Trainer ID.
	expectedHi := data[0] ^ data[2] ^ data[4] ^ byte(trainerID>>8)
	expectedLo := data[1] ^ data[3] ^ data[5] ^ byte(trainerID&0xFF)
	if data[6] != expectedHi || data[7] != expectedLo {
		return WaldaWallpaperResult{}, false
	}

	// Paso 5: extraer colores RGB555 (LE), icono y patrón.
	return WaldaWallpaperResult{
		BackgroundColor: uint16(data[0]) | (uint16(data[1]) << 8),
		ForegroundColor: uint16(data[2]) | (uint16(data[3]) << 8),
		IconID:          data[4],
		PatternID:       data[5],
	}, true
}

// EncodeWaldaPhrase implementa la transformación inversa exacta para generar frases válidas de Walda
// (extensión auxiliar Go útil para tests de ida y vuelta y generadores; 100% compatible con TryCalculateWaldaWallpaper).
func EncodeWaldaPhrase(res WaldaWallpaperResult, trainerID uint16, key byte) string {
	var data [waldaNumWallpaperDataBytes]byte
	data[0] = byte(res.BackgroundColor & 0xFF)
	data[1] = byte(res.BackgroundColor >> 8)
	data[2] = byte(res.ForegroundColor & 0xFF)
	data[3] = byte(res.ForegroundColor >> 8)
	data[4] = res.IconID
	data[5] = res.PatternID
	data[6] = data[0] ^ data[2] ^ data[4] ^ byte(trainerID>>8)
	data[7] = data[1] ^ data[3] ^ data[5] ^ byte(trainerID&0xFF)
	data[8] = key

	// Inversa del Paso 3: XOR -> rotar derecha 8 bytes por (key & 0xF) -> rotar derecha 9 bytes por 21.
	maskWallpaperData(data[:], waldaNumWallpaperDataBytes-1, key>>4)
	rotateWallpaperDataRight(data[:], waldaNumWallpaperDataBytes-1, int(key&0x0F))
	rotateWallpaperDataRight(data[:], waldaNumWallpaperDataBytes, 21)

	// Inversa del Paso 2: desempaquetar 14 símbolos de 5 bits + último símbolo (2 bits + 3 bits wrap).
	var out [constants.WaldaPhraseLength]byte
	for i := 0; i < constants.WaldaPhraseLength-1; i++ {
		idx := getWallpaperDataBits(data[:], waldaBitsPerLetter*i, waldaBitsPerLetter)
		out[i] = waldaLettersTable[idx&0x1F]
	}
	top2 := getWallpaperDataBits(data[:], waldaBitsPerLetter*(constants.WaldaPhraseLength-1), 2)
	wrap3 := getWallpaperDataBits(data[:], 0, 3)
	lastIdx := (top2 << 3) | wrap3
	out[constants.WaldaPhraseLength-1] = waldaLettersTable[lastIdx&0x1F]
	return string(out[:])
}

func lookupWaldaLetter(ch byte) int {
	for i, c := range waldaLettersTable {
		if c == ch {
			return i
		}
	}
	return -1
}

// getWallpaperDataBits lee numBits consecutivos (MSB-first dentro de cada byte) desde bitStart
// (PBH: GetWallpaperDataBits en src/walda_phrase.c:234-253).
func getWallpaperDataBits(buf []byte, bitStart, numBits int) byte {
	var out byte
	for i := 0; i < numBits; i++ {
		bitPos := bitStart + i
		byteIdx := bitPos / 8
		bitMask := byte(1<<7) >> (bitPos % 8)
		out <<= 1
		if (buf[byteIdx] & bitMask) != 0 {
			out |= 1
		}
	}
	return out
}

// setWallpaperDataBits escribe los numBits más bajos de val (MSB-first) a partir de bitStart
// (PBH: SetWallpaperDataBits en src/walda_phrase.c:255-278).
func setWallpaperDataBits(buf []byte, bitStart, numBits int, val byte) {
	for i := 0; i < numBits; i++ {
		bitPos := bitStart + i
		byteIdx := bitPos / 8
		bitMask := byte(1<<7) >> (bitPos % 8)
		srcBit := (val >> (numBits - 1 - i)) & 1
		if srcBit != 0 {
			buf[byteIdx] |= bitMask
		} else {
			buf[byteIdx] &^= bitMask
		}
	}
}

// rotateWallpaperDataLeft rota circularmente a la izquierda los primeros size bytes en numShifts bits
// (PBH: RotateWallpaperDataLeft en src/walda_phrase.c:200-221).
func rotateWallpaperDataLeft(buf []byte, size, numShifts int) {
	for s := 0; s < numShifts; s++ {
		carry := (buf[0] & 0x80) >> 7
		for j := size - 1; j >= 0; j-- {
			nextCarry := (buf[j] & 0x80) >> 7
			buf[j] = (buf[j] << 1) | carry
			carry = nextCarry
		}
	}
}

func rotateWallpaperDataRight(buf []byte, size, numShifts int) {
	totalBits := size * 8
	leftShifts := (totalBits - (numShifts % totalBits)) % totalBits
	rotateWallpaperDataLeft(buf, size, leftShifts)
}

// maskWallpaperData aplica XOR con (keyNibble | keyNibble<<4) a los primeros size bytes
// (PBH: MaskWallpaperData en src/walda_phrase.c:223-232).
func maskWallpaperData(buf []byte, size int, keyNibble byte) {
	mask := (keyNibble & 0x0F) | ((keyNibble & 0x0F) << 4)
	for i := 0; i < size; i++ {
		buf[i] ^= mask
	}
}
