// PBH Ref: include/config/general.h

package config

// MeasurementSystem define el sistema de unidades para medidas (Pokédex, peso, altura).
// Candidato a promoción a package constants.
type MeasurementSystem uint8

const (
	UnitsImperial MeasurementSystem = iota // Pulgadas, pies, libras
	UnitsMetric                            // Metros, kilogramos
)

// GeneralConfig agrupa las configuraciones generales de núcleo del juego.
//
// Notas de port:
//   - GEN_1..GEN_9, GEN_COUNT y GEN_LATEST ya fueron promovidos a package constants (constants.Gen).
//   - Se descartan flags de compilación/hardware/debug/UI/audio de GBA: NDEBUG, PRETTY_PRINT_*,
//     LOG_HANDLER_*, BUGFIX, UBFIX, RHH_EXPANSION, BATTLE_ENGINE, POKEMON_EXPANSION,
//     ITEM_EXPANSION, EXPANSION_INTRO, PHONEMES_SHARED y AUTO_LOWERCASE_KEYBOARD.
type GeneralConfig struct {
	// HQRandom habilita el generador SFC32 en [P03] rng en lugar del LCG clásico de Gen 3.
	HQRandom bool

	// Units selecciona el sistema de medidas (imperial o métrico).
	Units MeasurementSystem

	// DecimalSeparator reemplaza a CHAR_DEC_SEPARATOR (CHAR_COMMA) sin depender de characters.h de GBA.
	DecimalSeparator rune
}

// DefaultGeneralConfig devuelve la configuración general por defecto de PBH.
func DefaultGeneralConfig() GeneralConfig {
	return GeneralConfig{
		HQRandom:         true,
		Units:            UnitsMetric,
		DecimalSeparator: ',',
	}
}