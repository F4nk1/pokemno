// PBH Ref: include/config/contest.h
package config

import "github.com/F4nk1/pokemno/backend/internal/constants"

// ContestConfig agrupa las reglas configurables de Concursos de include/config/contest.h.
type ContestConfig struct {
	UpdatedMoveCategories constants.Gen // Actualiza la categoría de concurso de los movimientos.
	UpdatedMoveEffects    constants.Gen // Actualiza los efectos de concurso de los movimientos.
}

// DefaultContestConfig devuelve la configuración de concursos por defecto de PBH.
func DefaultContestConfig() ContestConfig {
	return ContestConfig{
		UpdatedMoveCategories: constants.GenLatest,
		UpdatedMoveEffects:    constants.GenLatest,
	}
}