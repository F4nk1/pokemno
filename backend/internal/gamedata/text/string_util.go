// PBH Ref: include/string_util.h, src/string_util.c
//
// Notas de port:
//   - En el servidor Go se trabaja en UTF-8 nativo (eliminando buffers globales mutables
//     gStringVar1..4 y el charmap propietario de 1 byte de GBA con EOS=0xFF).
//   - Se descartan las funciones exclusivas del charmap binario/fuentes GBA:
//     StringBraille (FONT_BRAILLE), WriteColorChangeControlCode (EXT_CTRL_CODE_* binario),
//     GetExtCtrlCodeLength, StripExtCtrlCodes, StringCompareWithoutExtCtrlCodes,
//     StringCopyN_Multibyte/StringLength_Multibyte (CHAR_EXTRA_SYMBOL),
//     IsStringJapanese/IsStringNJapanese (JAPANESE_CHAR_END) y ConvertInternationalString.
package text

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/F4nk1/pokemno/backend/internal/constants"
)

// StringConvertMode controla el alineado y relleno al formatear enteros
// (enum StringConvertMode en include/string_util.h).
type StringConvertMode uint8

const (
	StrConvModeLeftAlign StringConvertMode = iota
	StrConvModeRightAlign
	StrConvModeLeadingZeros
)

// TextColorType identifica el canal de color en códigos de texto
// (enum TextColorType en include/string_util.h).
type TextColorType uint8

const (
	TextColorTypeForeground TextColorType = iota
	TextColorTypeShadow
	TextColorTypeHighlight // conservado por compatibilidad con PBH
	TextColorTypeAccent
	TextColorTypeBackground
)

const hexDigits = "0123456789ABCDEF"

// powersOfTen replica sPowersOfTen de src/string_util.c (índices 0..9 para 1..10 dígitos).
var powersOfTen = [10]uint32{
	1,
	10,
	100,
	1000,
	10000,
	100000,
	1000000,
	10000000,
	100000000,
	1000000000,
}

// StringVars encapsula las variables de cadena por sesión/combate, reemplazando
// las globales mutables gStringVar1..4, sUnknownStringVar y gSaveBlock2Ptr de PBH.
type StringVars struct {
	Var1         string
	Var2         string
	Var3         string
	Var4         string
	Unknown      string
	PlayerName   string
	PlayerGender constants.Gender
	RivalName    string // Usado si IsFRLG y no está vacío (src/string_util.c:556-559)
	IsFRLG       bool
}

// StringCopyNickname trunca src a como máximo constants.PokemonNameLength runas
// (StringCopy_Nickname / StringGet_Nickname en src/string_util.c).
func StringCopyNickname(src string) string {
	return truncateRunes(src, constants.PokemonNameLength)
}

// StringCopyPlayerName trunca src a como máximo constants.PlayerNameLength runas
// (StringCopy_PlayerName en src/string_util.c).
func StringCopyPlayerName(src string) string {
	return truncateRunes(src, constants.PlayerNameLength)
}

// StringCopy devuelve una copia del string (StringCopy en src/string_util.c).
func StringCopy(src string) string {
	return src
}

// StringAppend concatena src al final de dest (StringAppend en src/string_util.c).
func StringAppend(dest, src string) string {
	return dest + src
}

// StringCopyN devuelve las primeras n runas de src (StringCopyN en src/string_util.c).
func StringCopyN(src string, n uint8) string {
	return truncateRunes(src, int(n))
}

// StringAppendN concatena las primeras n runas de src al final de dest (StringAppendN).
func StringAppendN(dest, src string, n uint8) string {
	return dest + truncateRunes(src, int(n))
}

// StringLength devuelve el número de runas de str (StringLength en src/string_util.c).
func StringLength(str string) uint16 {
	return uint16(utf8.RuneCountInString(str))
}

// StringLineLength devuelve el número de runas hasta el primer salto de línea o pausa
// ('\n', '\f', '\v' o las secuencias literales PBH `\l` y `\p`) (StringLineLength en src/string_util.c).
func StringLineLength(str string) uint16 {
	var length uint16
	runes := []rune(str)
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		if r == '\n' || r == '\f' || r == '\v' {
			return length
		}
		if r == '\\' && i+1 < len(runes) && (runes[i+1] == 'l' || runes[i+1] == 'p') {
			return length
		}
		length++
	}
	return length
}

// StringCompare compara lexicográficamente str1 y str2 (StringCompare en src/string_util.c).
func StringCompare(str1, str2 string) int32 {
	r1 := []rune(str1)
	r2 := []rune(str2)
	limit := min(len(r1), len(r2))
	for i := 0; i < limit; i++ {
		if r1[i] != r2[i] {
			return int32(r1[i]) - int32(r2[i])
		}
	}
	if len(r1) == len(r2) {
		return 0
	}
	if len(r1) < len(r2) {
		return -int32(r2[limit])
	}
	return int32(r1[limit])
}

// StringCompareN compara como máximo las primeras n runas de str1 y str2 (StringCompareN).
func StringCompareN(str1, str2 string, n uint32) int32 {
	if n == 0 {
		return 0
	}
	r1 := []rune(str1)
	r2 := []rune(str2)
	for i := uint32(0); i < n; i++ {
		var c1, c2 rune
		if int(i) < len(r1) {
			c1 = r1[i]
		}
		if int(i) < len(r2) {
			c2 = r2[i]
		}
		if c1 != c2 {
			return int32(c1) - int32(c2)
		}
		if c1 == 0 {
			return 0
		}
	}
	return 0
}

// IsStringLengthAtLeast indica si str tiene al menos n caracteres no nulos
// (IsStringLengthAtLeast en src/string_util.c).
// Preserva el comportamiento de PBH: devuelve true si cualquiera de los primeros n caracteres existe.
func IsStringLengthAtLeast(str string, n int32) bool {
	if n <= 0 {
		return false
	}
	runes := []rune(str)
	limit := int(n)
	if limit > len(runes) {
		limit = len(runes)
	}
	for i := 0; i < limit; i++ {
		if runes[i] != 0 {
			return true
		}
	}
	return false
}

// ConvertIntToDecimalStringN formatea value en base 10 con ancho n y modo mode
// replicando la lógica exacta de ConvertIntToDecimalStringN en src/string_util.c
// (incluyendo '?' si el dígito más significativo excede 9).
func ConvertIntToDecimalStringN(value int32, mode StringConvertMode, n uint8) string {
	if n == 0 {
		return ""
	}
	if n > uint8(len(powersOfTen)) {
		n = uint8(len(powersOfTen))
	}

	const (
		waitingForNonZero = iota
		writingDigits
		writingSpaces
	)

	state := waitingForNonZero
	if mode == StrConvModeRightAlign {
		state = writingSpaces
	}
	if mode == StrConvModeLeadingZeros {
		state = writingDigits
	}

	var b strings.Builder
	b.Grow(int(n))

	largestPower := int32(powersOfTen[n-1])
	for powerOfTen := largestPower; powerOfTen > 0; powerOfTen /= 10 {
		digit := uint16(value / powerOfTen)
		temp := value - (powerOfTen * int32(digit))

		if state == writingDigits {
			if digit <= 9 {
				b.WriteByte(hexDigits[digit])
			} else {
				b.WriteByte('?')
			}
		} else if digit != 0 || powerOfTen == 1 {
			state = writingDigits
			if digit <= 9 {
				b.WriteByte(hexDigits[digit])
			} else {
				b.WriteByte('?')
			}
		} else if state == writingSpaces {
			b.WriteByte(' ')
		}

		value = temp
	}

	return b.String()
}

// ConvertUIntToDecimalStringN formatea value (uint32) en base 10 con ancho n y modo mode
// replicando exactamente ConvertUIntToDecimalStringN en src/string_util.c.
func ConvertUIntToDecimalStringN(value uint32, mode StringConvertMode, n uint8) string {
	if n == 0 {
		return ""
	}
	if n > uint8(len(powersOfTen)) {
		n = uint8(len(powersOfTen))
	}

	const (
		waitingForNonZero = iota
		writingDigits
		writingSpaces
	)

	state := waitingForNonZero
	if mode == StrConvModeRightAlign {
		state = writingSpaces
	}
	if mode == StrConvModeLeadingZeros {
		state = writingDigits
	}

	var b strings.Builder
	b.Grow(int(n))

	largestPower := powersOfTen[n-1]
	for powerOfTen := largestPower; powerOfTen > 0; powerOfTen /= 10 {
		digit := uint16(value / powerOfTen)
		temp := value - (powerOfTen * uint32(digit))

		if state == writingDigits {
			if digit <= 9 {
				b.WriteByte(hexDigits[digit])
			} else {
				b.WriteByte('?')
			}
		} else if digit != 0 || powerOfTen == 1 {
			state = writingDigits
			if digit <= 9 {
				b.WriteByte(hexDigits[digit])
			} else {
				b.WriteByte('?')
			}
		} else if state == writingSpaces {
			b.WriteByte(' ')
		}

		value = temp
	}

	return b.String()
}

// ConvertIntToHexStringN formatea value en hexadecimal con ancho n y modo mode
// replicando exactamente ConvertIntToHexStringN en src/string_util.c.
func ConvertIntToHexStringN(value int32, mode StringConvertMode, n uint8) string {
	if n == 0 {
		return ""
	}
	if n > 8 {
		n = 8
	}

	largestPower := int32(1)
	for i := uint8(1); i < n; i++ {
		largestPower *= 16
	}

	const (
		waitingForNonZero = iota
		writingDigits
		writingSpaces
	)

	state := waitingForNonZero
	if mode == StrConvModeRightAlign {
		state = writingSpaces
	}
	if mode == StrConvModeLeadingZeros {
		state = writingDigits
	}

	var b strings.Builder
	b.Grow(int(n))

	for powerOfSixteen := largestPower; powerOfSixteen > 0; powerOfSixteen /= 16 {
		digit := uint32(value / powerOfSixteen)
		temp := value % powerOfSixteen

		if state == writingDigits {
			if digit <= 0xF {
				b.WriteByte(hexDigits[digit])
			} else {
				b.WriteByte('?')
			}
		} else if digit != 0 || powerOfSixteen == 1 {
			state = writingDigits
			if digit <= 0xF {
				b.WriteByte(hexDigits[digit])
			} else {
				b.WriteByte('?')
			}
		} else if state == writingSpaces {
			b.WriteByte(' ')
		}

		value = temp
	}

	return b.String()
}

// GetExpandedPlaceholder resuelve los placeholders estándar por ID (0x0..0xE)
// replicando exactamente GetExpandedPlaceholder en src/string_util.c:611-637.
func (v *StringVars) GetExpandedPlaceholder(id constants.PlaceholderID) string {
	if v == nil {
		return TextExpandedPlaceholderEmpty
	}

	switch id {
	case constants.PlaceholderIDUnknown:
		return v.Unknown
	case constants.PlaceholderIDPlayer:
		return v.PlayerName
	case constants.PlaceholderIDStringVar1:
		return v.Var1
	case constants.PlaceholderIDStringVar2:
		return v.Var2
	case constants.PlaceholderIDStringVar3:
		return v.Var3
	case constants.PlaceholderIDKun:
		if v.PlayerGender == constants.Male {
			return TextExpandedPlaceholderKun
		}
		return TextExpandedPlaceholderChan
	case constants.PlaceholderIDRival:
		if v.IsFRLG && v.RivalName != "" {
			return v.RivalName
		}
		if v.PlayerGender == constants.Male {
			if v.IsFRLG {
				return TextExpandedPlaceholderGreen
			}
			return TextExpandedPlaceholderMay
		}
		if v.IsFRLG {
			return TextExpandedPlaceholderRed
		}
		return TextExpandedPlaceholderBrendan
	case constants.PlaceholderIDVersion:
		return TextExpandedPlaceholderEmerald
	case constants.PlaceholderIDAqua:
		return TextExpandedPlaceholderAqua
	case constants.PlaceholderIDMagma:
		return TextExpandedPlaceholderMagma
	case constants.PlaceholderIDArchie:
		return TextExpandedPlaceholderArchie
	case constants.PlaceholderIDMaxie:
		return TextExpandedPlaceholderMaxie
	case constants.PlaceholderIDKyogre:
		return TextExpandedPlaceholderKyogre
	case constants.PlaceholderIDGroudon:
		return TextExpandedPlaceholderGroudon
	case constants.PlaceholderIDRegion:
		if v.IsFRLG {
			return TextKanto
		}
		return TextHoenn
	default:
		return TextExpandedPlaceholderEmpty
	}
}

// ExpandNamedPlaceholder resuelve un nombre de placeholder textual (sin llaves),
// cubriendo tanto los placeholders estándar de PBH como los de género en español
// (src/string_util.c:488-609).
func (v *StringVars) ExpandNamedPlaceholder(name string) (string, bool) {
	if v == nil {
		return "", false
	}
	isMale := v.PlayerGender == constants.Male

	switch name {
	case "PLAYER":
		return v.GetExpandedPlaceholder(constants.PlaceholderIDPlayer), true
	case "STR_VAR_1":
		return v.GetExpandedPlaceholder(constants.PlaceholderIDStringVar1), true
	case "STR_VAR_2":
		return v.GetExpandedPlaceholder(constants.PlaceholderIDStringVar2), true
	case "STR_VAR_3":
		return v.GetExpandedPlaceholder(constants.PlaceholderIDStringVar3), true
	case "KUN":
		return v.GetExpandedPlaceholder(constants.PlaceholderIDKun), true
	case "RIVAL":
		return v.GetExpandedPlaceholder(constants.PlaceholderIDRival), true
	case "VERSION":
		return v.GetExpandedPlaceholder(constants.PlaceholderIDVersion), true
	case "AQUA":
		return v.GetExpandedPlaceholder(constants.PlaceholderIDAqua), true
	case "MAGMA":
		return v.GetExpandedPlaceholder(constants.PlaceholderIDMagma), true
	case "ARCHIE":
		return v.GetExpandedPlaceholder(constants.PlaceholderIDArchie), true
	case "MAXIE":
		return v.GetExpandedPlaceholder(constants.PlaceholderIDMaxie), true
	case "KYOGRE":
		return v.GetExpandedPlaceholder(constants.PlaceholderIDKyogre), true
	case "GROUDON":
		return v.GetExpandedPlaceholder(constants.PlaceholderIDGroudon), true
	case "REGION":
		return v.GetExpandedPlaceholder(constants.PlaceholderIDRegion), true
	// Placeholders de género en español de PBH (src/string_util.c:488-551)
	case "OA":
		if isMale {
			return TextExpandedPlaceholderO, true
		}
		return TextExpandedPlaceholderA, true
	case "A":
		if isMale {
			return TextExpandedPlaceholderKun, true
		}
		return TextExpandedPlaceholderA, true
	case "ElLa":
		if isMale {
			return TextExpandedPlaceholderEl, true
		}
		return TextExpandedPlaceholderLa, true
	case "ELLA":
		if isMale {
			return TextExpandedPlaceholderEL, true
		}
		return TextExpandedPlaceholderLA, true
	case "ITA":
		if isMale {
			return TextExpandedPlaceholderKun, true
		}
		return TextExpandedPlaceholderITA, true
	case "ITOITA":
		if isMale {
			return TextExpandedPlaceholderITO, true
		}
		return TextExpandedPlaceholderITA, true
	case "EA":
		if isMale {
			return TextExpandedPlaceholderE, true
		}
		return TextExpandedPlaceholderA, true
	case "COLOR_PLAYER":
		if isMale {
			return TextExpandedPlaceholderColorMale, true
		}
		return TextExpandedPlaceholderColorFemale, true
	case "COLOR_RIVAL":
		if isMale {
			return TextExpandedPlaceholderColorFemale, true
		}
		return TextExpandedPlaceholderColorMale, true
	default:
		return "", false
	}
}

const maxPlaceholderRecursionDepth = 8

// ExpandPlaceholders expande recursivamente los marcadores "{...}" conocidos en src
// (equivalente UTF-8 de StringExpandPlaceholders en src/string_util.c).
// Conserva intactos los marcadores desconocidos (p. ej. "{COLOR BLUE}", "{PAUSE 96}").
func (v *StringVars) ExpandPlaceholders(src string) string {
	return v.expandPlaceholdersDepth(src, 0)
}

func (v *StringVars) expandPlaceholdersDepth(src string, depth int) string {
	if depth >= maxPlaceholderRecursionDepth || !strings.ContainsRune(src, '{') {
		return src
	}

	var b strings.Builder
	b.Grow(len(src))

	for i := 0; i < len(src); {
		if src[i] == '{' {
			end := strings.IndexByte(src[i+1:], '}')
			if end != -1 {
				token := src[i+1 : i+1+end]
				if expanded, ok := v.ExpandNamedPlaceholder(token); ok {
					b.WriteString(v.expandPlaceholdersDepth(expanded, depth+1))
					i += end + 2
					continue
				}
			}
		}
		b.WriteByte(src[i])
		i++
	}

	return b.String()
}

// StringFill devuelve una cadena formada por n repeticiones de c (StringFill en src/string_util.c).
func StringFill(c rune, n uint16) string {
	if n == 0 {
		return ""
	}
	return strings.Repeat(string(c), int(n))
}

// StringCopyPadded copia src y rellena con c hasta alcanzar al menos n runas
// (StringCopyPadded en src/string_util.c).
func StringCopyPadded(src string, c rune, n uint16) string {
	runeLen := utf8.RuneCountInString(src)
	if runeLen >= int(n) {
		return src
	}
	return src + strings.Repeat(string(c), int(n)-runeLen)
}

// StringCopyUppercase devuelve src convertido a mayúsculas (StringCopyUppercase en src/string_util.c,
// adaptado a UTF-8 completo para soportar vocales acentuadas y 'ñ' en español).
func StringCopyUppercase(src string) string {
	return strings.Map(unicode.ToUpper, src)
}

// DoesStringProperlyTerminate verifica que exista un terminador nulo (0) dentro de los
// primeros last bytes de buf (DoesStringProperlyTerminate en src/string_util.c).
func DoesStringProperlyTerminate(buf []byte, last uint32) bool {
	limit := int(last)
	if limit > len(buf) {
		limit = len(buf)
	}
	for i := 0; i < limit; i++ {
		if buf[i] == 0 {
			return true
		}
	}
	return false
}

func truncateRunes(s string, maxRunes int) string {
	if maxRunes <= 0 {
		return ""
	}
	count := 0
	for idx := range s {
		if count == maxRunes {
			return s[:idx]
		}
		count++
	}
	return s
}
