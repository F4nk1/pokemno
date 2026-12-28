// PBH Ref: include/constants/characters.h
package constants

// PlaceholderID identifica los marcadores de sustitución dinámica de texto
// (PLACEHOLDER_ID_* en include/constants/characters.h, usados por src/string_util.c).
//
// Notas de port:
//   - Se descartan los códigos de bytes de charmap propietario GBA (CHAR_*, EOS,
//     EXT_CTRL_CODE_*, TEXT_COLOR_*, TEXT_DYNAMIC_COLOR_*, BRAILLE_CHAR_*, JAPANESE_CHAR_END),
//     ya que el servidor Go y el cliente Kotlin operan en UTF-8 nativo.
//   - Se conservan los valores exactos de PBH, incluyendo la colisión existente en PBH
//     entre PLACEHOLDER_ID_REGION (0xE) y PLACEHOLDER_ID_OA (0xE).
type PlaceholderID uint8

const (
	PlaceholderIDUnknown    PlaceholderID = 0x0
	PlaceholderIDPlayer     PlaceholderID = 0x1
	PlaceholderIDStringVar1 PlaceholderID = 0x2
	PlaceholderIDStringVar2 PlaceholderID = 0x3
	PlaceholderIDStringVar3 PlaceholderID = 0x4
	PlaceholderIDKun        PlaceholderID = 0x5
	PlaceholderIDRival      PlaceholderID = 0x6
	PlaceholderIDVersion    PlaceholderID = 0x7
	PlaceholderIDAqua       PlaceholderID = 0x8
	PlaceholderIDMagma      PlaceholderID = 0x9
	PlaceholderIDArchie     PlaceholderID = 0xA
	PlaceholderIDMaxie      PlaceholderID = 0xB
	PlaceholderIDKyogre     PlaceholderID = 0xC
	PlaceholderIDGroudon    PlaceholderID = 0xD
	PlaceholderIDRegion     PlaceholderID = 0xE

	// Placeholders de género en español propios de PBH (include/constants/characters.h:275-284).
	PlaceholderIDOA          PlaceholderID = 0xE
	PlaceholderIDA           PlaceholderID = 0xF
	PlaceholderIDElla        PlaceholderID = 0x10
	PlaceholderIDElLa        PlaceholderID = 0x11
	PlaceholderIDIta         PlaceholderID = 0x12
	PlaceholderIDItoIta      PlaceholderID = 0x13
	PlaceholderIDEA          PlaceholderID = 0x14
	PlaceholderIDColorPlayer PlaceholderID = 0x15
	PlaceholderIDColorRival  PlaceholderID = 0x16
)
