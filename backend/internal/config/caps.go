// PBH Ref: include/config/caps.h

package config

import "github.com/F4nk1/pokemno/backend/internal/constants"

// ExpCapType define cómo se comporta la ganancia de experiencia al alcanzar el límite de nivel.
// Candidato a promoción a package constants.
type ExpCapType uint8

const (
	ExpCapNone ExpCapType = iota // Comportamiento regular, no se aplican límites de nivel
	ExpCapHard                   // Los Pokémon con nivel >= límite de nivel no pueden ganar experiencia
	ExpCapSoft                   // Los Pokémon con nivel >= límite de nivel ganan experiencia reducida
)

// LevelCapType define el método utilizado para derivar el límite de nivel actual.
// Candidato a promoción a package constants.
type LevelCapType uint8

const (
	LevelCapNone     LevelCapType = iota // Sin límite de nivel (solo aplicable si ExpCapType es ExpCapNone)
	LevelCapFlagList                     // Límite elegido según la primera flag no establecida en sLevelCapFlagMap
	LevelCapVariable                     // Límite elegido según el valor de la variable de evento LevelCapVariable
)

// EVCapType define el método utilizado para derivar el límite de EVs actual.
// Candidato a promoción a package constants.
type EVCapType uint8

const (
	EVCapNone     EVCapType = iota // Comportamiento regular, no se aplican límites de EV
	EVCapFlagList                  // Límite elegido según la primera flag no establecida en sEVCapFlagMap
	EVCapVariable                  // Límite elegido según el valor de la variable de evento EVCapVariable
	EVCapNoGain                    // No se pueden ganar EVs
)

// CapsConfig agrupa las configuraciones de límites de nivel, experiencia y EVs
// (especialmente útil para reglas de Randomlocke/Nuzlocke por servidor o temporada).
type CapsConfig struct {
	ExpCapType       ExpCapType      // Tipo de límite de experiencia/nivel a aplicar
	LevelCapType     LevelCapType    // Método para derivar el límite de nivel
	LevelCapVariable constants.VarID // Variable de evento usada si LevelCapType == LevelCapVariable
	RareCandyCap     bool            // Si true, los Caramelos Raros no pueden superar el límite de nivel
	LevelCapExpUp    bool            // Si true, los Pokémon por debajo del límite de nivel reciben más experiencia

	EVCapType     EVCapType       // Tipo de límite de EVs a aplicar
	EVCapVariable constants.VarID // Variable de evento usada si EVCapType == EVCapVariable
	EVItemsCap    bool            // Si true, los objetos de EVs no pueden superar el límite de EVs
}

// DefaultCapsConfig devuelve la configuración de límites por defecto de PBH.
func DefaultCapsConfig() CapsConfig {
	return CapsConfig{
		ExpCapType:       ExpCapNone,
		LevelCapType:     LevelCapNone,
		LevelCapVariable: 0,
		RareCandyCap:     false,
		LevelCapExpUp:    false,
		EVCapType:        EVCapNone,
		EVCapVariable:    8,
		EVItemsCap:       false,
	}
}