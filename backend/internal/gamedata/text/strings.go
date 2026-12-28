// PBH Ref: include/strings.h, src/strings.c, src/battle_message.c (gText_BadEgg)
//
// Notas de port:
//   - Se incluyen aquí como constantes UTF-8 las cadenas de placeholders expandidos y
//     textos núcleo referenciados directamente por string_util.go e international_string_util.go.
//   - El resto de las ~1.200 cadenas de UI/menús de src/strings.c viven en el árbol modular
//     data/i18n/es/ (ver docs/06_fase2_arquitectura_y_mapa_modulos_MODIFICADO_propuesta_A.md)
//     y se consultan mediante StringTable sin hardcodearlas en el binario del servidor.
package text

// Textos canónicos de placeholders expandidos (src/strings.c:7-37, 998-999).
const (
	TextExpandedPlaceholderEmpty    = ""
	TextExpandedPlaceholderKun      = ""
	TextExpandedPlaceholderChan     = ""
	TextExpandedPlaceholderSapphire = "Zafiro"
	TextExpandedPlaceholderRuby     = "Rubí"
	TextExpandedPlaceholderEmerald  = "Esmeralda"
	TextExpandedPlaceholderAqua     = "Aqua"
	TextExpandedPlaceholderMagma    = "Magma"
	TextExpandedPlaceholderArchie   = "ARCHIE"
	TextExpandedPlaceholderMaxie    = "MAXIE"
	TextExpandedPlaceholderKyogre   = "Kyogre"
	TextExpandedPlaceholderGroudon  = "Groudon"
	TextExpandedPlaceholderBrendan  = "Bruno"
	TextExpandedPlaceholderMay      = "Aura"
	TextExpandedPlaceholderRed      = "Rojo"
	TextExpandedPlaceholderGreen    = "Hoja"
	TextEggNickname                 = "Huevo"
	TextBadEgg                      = "Huevo malo" // PBH: src/battle_message.c:1423 (gText_BadEgg)
	TextPokemon                     = "Pokémon"

	// Placeholders de género en español propios de PBH (src/strings.c:26-37).
	TextExpandedPlaceholderO           = "o"
	TextExpandedPlaceholderA           = "a"
	TextExpandedPlaceholderE           = "e"
	TextExpandedPlaceholderEL          = "el"
	TextExpandedPlaceholderLA          = "la"
	TextExpandedPlaceholderEl          = "El"
	TextExpandedPlaceholderLa          = "La"
	TextExpandedPlaceholderITA         = "ita"
	TextExpandedPlaceholderITO         = "ito"
	TextExpandedPlaceholderColorMale   = "{COLOR BLUE}"
	TextExpandedPlaceholderColorFemale = "{COLOR RED}"

	// Regiones (src/strings.c:998-999).
	TextHoenn = "Hoenn"
	TextKanto = "KANTO"
)

// StringTable almacena un mapa inmutable clave -> cadena UTF-8 cargado desde data/i18n/<lang>/.
type StringTable struct {
	entries map[string]string
}

// NewStringTable crea una StringTable copiando entries para garantizar inmutabilidad.
func NewStringTable(entries map[string]string) StringTable {
	copied := make(map[string]string, len(entries))
	for k, v := range entries {
		copied[k] = v
	}
	return StringTable{entries: copied}
}

// Get devuelve el texto asociado a key y si existe en la tabla.
func (t StringTable) Get(key string) (string, bool) {
	v, ok := t.entries[key]
	return v, ok
}

// GetOrDefault devuelve el texto asociado a key o fallback si no existe.
func (t StringTable) GetOrDefault(key, fallback string) string {
	if v, ok := t.entries[key]; ok {
		return v
	}
	return fallback
}

// Len devuelve la cantidad de entradas cargadas en la tabla.
func (t StringTable) Len() int {
	return len(t.entries)
}
