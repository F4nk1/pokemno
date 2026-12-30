// PBH Ref: include/test/test.h (struct RiggedRNG, SetupRiggedRng, ClearRiggedRng), include/test/battle.h,
// backend/internal/core/rng/random.go (OverrideHook)
// Implementación determinista de rng.OverrideHook para fijar tiradas por RandomTag o aplicar los
// defaults de combate del test runner de PBH (sin globales mutables).
// --- cuidado revisar por ser implementacion de IA
package testutil

import "github.com/F4nk1/pokemno/backend/internal/core/rng"

// RiggedRNGCount replica RIGGED_RNG_COUNT de include/test/test.h:8.
const RiggedRNGCount = 8

// RiggedRNGEntry asocia un RandomTag con el valor forzado (PBH: struct RiggedRNG).
type RiggedRNGEntry struct {
	Tag   rng.RandomTag
	Value uint32
}

// RiggedRNGHook implementa core/rng.OverrideHook permitiendo fijar resultados por RandomTag
// y opcionalmente habilitar los valores deterministas por defecto de PBH en tests de combate.
type RiggedRNGHook struct {
	overrides      map[rng.RandomTag]uint32
	BattleDefaults bool
	CallCount      map[rng.RandomTag]int
}

// Verificación en tiempo de compilación contra core/rng.OverrideHook.
var _ rng.OverrideHook = (*RiggedRNGHook)(nil)

// NewRiggedRNGHook crea un hook vacío de RNG riggeado.
func NewRiggedRNGHook() *RiggedRNGHook {
	return &RiggedRNGHook{
		overrides: make(map[rng.RandomTag]uint32),
		CallCount: make(map[rng.RandomTag]int),
	}
}

// NewBattleDefaultRNGHook crea un hook con las reglas deterministas de PBH para tests de combate:
// los movimientos aciertan, no producen golpe crítico, activan efectos secundarios y usan roll fijo de daño.
func NewBattleDefaultRNGHook() *RiggedRNGHook {
	h := NewRiggedRNGHook()
	h.BattleDefaults = true
	return h
}

// SetRNG fuerza el resultado de tag a value (PBH: SetupRiggedRng / SET_RNG).
func (h *RiggedRNGHook) SetRNG(tag rng.RandomTag, value uint32) {
	if h == nil {
		return
	}
	if h.overrides == nil {
		h.overrides = make(map[rng.RandomTag]uint32)
	}
	h.overrides[tag] = value
}

// ClearRiggedRNG elimina todos los overrides explícitos (PBH: ClearRiggedRng).
func (h *RiggedRNGHook) ClearRiggedRNG() {
	if h == nil {
		return
	}
	clear(h.overrides)
}

func (h *RiggedRNGHook) recordCall(tag rng.RandomTag) {
	if h.CallCount == nil {
		h.CallCount = make(map[rng.RandomTag]int)
	}
	h.CallCount[tag]++
}

func clampRange(val, lo, hi uint32) uint32 {
	if val < lo {
		return lo
	}
	if val > hi {
		return hi
	}
	return val
}

// battleDefaultUniform replica los defaults de RandomUniform del test runner de combate de PBH.
func (h *RiggedRNGHook) battleDefaultUniform(tag rng.RandomTag, lo, hi uint32) (uint32, bool) {
	if !h.BattleDefaults {
		return 0, false
	}
	switch tag {
	case rng.RNGAccuracy, rng.RNGSecondaryEffect, rng.RNGSecondaryEffect2, rng.RNGSecondaryEffect3:
		// Valor mínimo (0/lo) garantiza acierto y activación de efectos secundarios.
		return lo, true
	case rng.RNGCriticalHit:
		// Valor máximo evita críticos inesperados salvo que el test lo fuerce.
		return hi, true
	case rng.RNGDamageModifier:
		// Roll de daño determinista (PBH fija 100 / hi para consistencia).
		return hi, true
	case rng.RNGSpeedTie:
		return lo, true
	case rng.RNGParalysis, rng.RNGConfusion, rng.RNGInfatuation, rng.RNGFrozen:
		// Evita interrupciones aleatorias salvo override explícito.
		return hi, true
	default:
		return 0, false
	}
}

// RandomUniform satisface core/rng.OverrideHook.
func (h *RiggedRNGHook) RandomUniform(tag rng.RandomTag, lo, hi uint32) (uint32, bool) {
	if h == nil {
		return 0, false
	}
	h.recordCall(tag)
	if v, ok := h.overrides[tag]; ok {
		return clampRange(v, lo, hi), true
	}
	return h.battleDefaultUniform(tag, lo, hi)
}

// RandomUniformExcept satisface core/rng.OverrideHook.
func (h *RiggedRNGHook) RandomUniformExcept(tag rng.RandomTag, lo, hi uint32, reject func(uint32) bool) (uint32, bool) {
	if h == nil {
		return 0, false
	}
	h.recordCall(tag)
	if v, ok := h.overrides[tag]; ok {
		clamped := clampRange(v, lo, hi)
		if reject == nil || !reject(clamped) {
			return clamped, true
		}
	}
	if v, ok := h.battleDefaultUniform(tag, lo, hi); ok {
		if reject == nil || !reject(v) {
			return v, true
		}
	}
	return 0, false
}

// RandomWeightedArray satisface core/rng.OverrideHook.
func (h *RiggedRNGHook) RandomWeightedArray(tag rng.RandomTag, sum uint32, weights []uint16) (uint32, bool) {
	if h == nil || len(weights) == 0 {
		return 0, false
	}
	h.recordCall(tag)
	if v, ok := h.overrides[tag]; ok {
		if int(v) < len(weights) {
			return v, true
		}
		return uint32(len(weights) - 1), true
	}
	return 0, false
}

// RandomElementIndex satisface core/rng.OverrideHook.
func (h *RiggedRNGHook) RandomElementIndex(tag rng.RandomTag, count uint32) (uint32, bool) {
	if h == nil || count == 0 {
		return 0, false
	}
	h.recordCall(tag)
	if v, ok := h.overrides[tag]; ok {
		if v >= count {
			return count - 1, true
		}
		return v, true
	}
	return 0, false
}
