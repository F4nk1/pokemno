// PBH Ref: include/random.h, src/random.c

package rng

import "math/bits"

// Streams permiten que generadores sembrados con la misma semilla produzcan
// secuencias independientes (cualquier número impar es válido en SFC32).
const (
	Stream1 uint8 = 1
	Stream2 uint8 = 29
)

// ISORandomize1 aplica el LCG clásico de Emerald (1103515245*val + 24691).
func ISORandomize1(val uint32) uint32 {
	return 1103515245*val + 24691
}

// ISORandomize2 aplica el LCG estándar ISO C (1103515245*val + 12345).
func ISORandomize2(val uint32) uint32 {
	return 1103515245*val + 12345
}

// Sfc32State almacena el estado de 128 bits del generador SFC32 (equivalente a rng_value_t).
type Sfc32State struct {
	A   uint32
	B   uint32
	C   uint32
	Ctr uint32
}

// NextStream avanza el estado SFC32 usando el stream impar indicado y devuelve 32 bits.
// Bit-a-bit idéntico a _SFC32_Next_Stream y a la versión ASM Thumb de Random32.
func (s *Sfc32State) NextStream(stream uint8) uint32 {
	result := s.A + s.B + s.Ctr
	s.Ctr += uint32(stream)
	s.A = s.B ^ (s.B >> 9)
	s.B = s.C * 9
	s.C = result + bits.RotateLeft32(s.C, 21)
	return result
}

// Next avanza el estado SFC32 usando Stream1 (equivalente a _SFC32_Next / LocalRandom32).
func (s *Sfc32State) Next() uint32 {
	return s.NextStream(Stream1)
}

// LocalRandom32 devuelve un valor pseudoaleatorio de 32 bits desde un estado local.
func (s *Sfc32State) LocalRandom32() uint32 {
	return s.Next()
}

// LocalRandom devuelve los 16 bits altos del siguiente valor SFC32 de un estado local.
func (s *Sfc32State) LocalRandom() uint16 {
	return uint16(s.Next() >> 16)
}

// SeedSfc32 inicializa un estado SFC32 con seed y stream ejecutando las 16 rondas de calentamiento.
func SeedSfc32(seed uint32, stream uint8) Sfc32State {
	state := Sfc32State{
		C:   seed,
		Ctr: uint32(stream),
	}
	for range 16 {
		state.NextStream(stream)
	}
	return state
}

// LocalRandomSeed crea un estado SFC32 local sembrado en Stream1.
func LocalRandomSeed(seed uint32) Sfc32State {
	return SeedSfc32(seed, Stream1)
}

// RandomTag identifica el propósito de una tirada en el generador estructurado,
// permitiendo que [P12] test intercepte o pruebe exhaustivamente cada tirada.
type RandomTag uint16

const (
	RNGNone RandomTag = iota
	RNGAccuracy
	RNGConfusion
	RNGConfusionTurns
	RNGCriticalHit
	RNGCursedBody
	RNGCuteCharm
	RNGDamageModifier
	RNGDireClaw
	RNGEffectSpore
	RNGFlameBody
	RNGForceRandomSwitch
	RNGFrozen
	RNGGMaxStunShock
	RNGGMaxBefuddle
	RNGGMaxReplenish
	RNGGMaxSnooze
	RNGHarvest
	RNGHits
	RNGHoldEffectFlinch
	RNGInfatuation
	RNGLoadedDice
	RNGMetronome
	RNGMoodyIncrease
	RNGMoodyDecrease
	RNGParalysis
	RNGPickup
	RNGPoisonPoint
	RNGPoisonTouch
	RNGRampageTurns
	RNGRandomStatUp
	RNGSecondaryEffect
	RNGSecondaryEffect2
	RNGSecondaryEffect3
	RNGShedSkin
	RNGSleepTurns
	RNGSpeedTie
	RNGStatic
	RNGStench
	RNGToxicChain
	RNGTriAttack
	RNGQuickDraw
	RNGQuickClaw
	RNGTrace
	RNGForewarn
	RNGFickleBeam
	RNGAIAbility
	RNGAIScoreTieDoublesMove
	RNGAIScoreTieDoublesTarget
	RNGAIScoreTieSingles
	RNGAISwitchHasbadodds
	RNGAISwitchBadlyPoisoned
	RNGAISwitchCursed
	RNGAISwitchNightmare
	RNGAISwitchSeeded
	RNGAISwitchYawn
	RNGAISwitchPerishSong
	RNGAISwitchInfatuation
	RNGAISwitchAbsorbing
	RNGAISwitchAbsorbingStayIn
	RNGAISwitchNaturalCure
	RNGAISwitchRegenerator
	RNGAISwitchEncore
	RNGAISwitchChoiceLocked
	RNGAISwitchStatsLowered
	RNGAISwitchSEDefensive
	RNGAISwitchTruant
	RNGAISwitchWonderGuard
	RNGAISwitchTrapper
	RNGAISwitchFreeTurn
	RNGAISwitchAllMovesBad
	RNGAISwitchDynFunc
	RNGAIConserveTera
	RNGAISwitchAllScoresBad
	RNGAISwitchAbsorbingHiddenPower
	RNGAIPPStallDisregardMove
	RNGAISuckerPunch
	RNGAIConsiderExplosion
	RNGAIFinalGambit
	RNGAIShouldPivotBreakSash
	RNGShellSideArm
	RNGRandomTarget
	RNGAIPredictAbility
	RNGAIPredictSwitch
	RNGAIPredictMove
	RNGAIStatusFocusPunch
	RNGAIBoostIntoHaze
	RNGAIShouldRecover
	RNGAIPrioritizeLastChance
	RNGAIRandomSwitchinPostKO
	RNGAIRandomSwitchinMidBattle
	RNGAIRandomValidSwitchinPostKO
	RNGAIRandomValidSwitchinMidBattle
	RNGHealer
	RNGDexnavEncounterLevel
	RNGPokerusPartyMember
	RNGPokerusInfection
	RNGPokerusStrainDistribution
	RNGPokerusSpread
	RNGPokerusSpreadSide
	RNGAIAssumeStatusSleep
	RNGAIAssumeStatusNonvolatile
	RNGAIAssumeStatusHighOdds
	RNGAIAssumeStatusMediumOdds
	RNGAIAssumeStatusLowOdds
	RNGAIAssumeAllStatus
	RNGAIRefreshTrickRoomOnLastTurn
	RNGAIApplyTailwindOnLastTurnOfTrickRoom
	RNGWrap
	RNGBallthrowCritical
	RNGBallthrowShake
	RNGProtectFail
	RNGPresent
	RNGMagnitude
	RNGFishingBite
	RNGFishingGen3Sticky
	RNGWildMonTarget
	RNGTaunt
)

// OverrideHook permite inyectar overrides deterministas o exhaustivos en [P12] test,
// reemplazando los 4 símbolos __attribute__((weak)) de C (RandomUniform, RandomUniformExcept,
// RandomWeightedArray y RandomElementArray) sin estado global mutable.
type OverrideHook interface {
	RandomUniform(tag RandomTag, lo, hi uint32) (uint32, bool)
	RandomUniformExcept(tag RandomTag, lo, hi uint32, reject func(uint32) bool) (uint32, bool)
	RandomWeightedArray(tag RandomTag, sum uint32, weights []uint16) (uint32, bool)
	RandomElementIndex(tag RandomTag, count uint32) (uint32, bool)
}

// RNG encapsula los dos streams SFC32 (equivalentes a gRngValue y gRng2Value)
// en una instancia aislada y segura para múltiples sesiones/combates concurrentes.
type RNG struct {
	Main      Sfc32State
	Secondary Sfc32State
	Hook      OverrideHook
}

// New crea una nueva instancia RNG con Main (Stream1) y Secondary (Stream2) sembrados.
func New(seed uint32) *RNG {
	return &RNG{
		Main:      SeedSfc32(seed, Stream1),
		Secondary: SeedSfc32(seed, Stream2),
	}
}

// Seed reinicializa el generador principal (Stream1).
func (r *RNG) Seed(seed uint32) {
	r.Main = SeedSfc32(seed, Stream1)
}

// Seed2 reinicializa el generador secundario (Stream2).
func (r *RNG) Seed2(seed uint32) {
	r.Secondary = SeedSfc32(seed, Stream2)
}

// Random32 devuelve 32 bits pseudoaleatorios del stream principal.
func (r *RNG) Random32() uint32 {
	return r.Main.NextStream(Stream1)
}

// Random devuelve los 16 bits altos de Random32.
func (r *RNG) Random() uint16 {
	return uint16(r.Random32() >> 16)
}

// Random2_32 devuelve 32 bits pseudoaleatorios del stream secundario.
func (r *RNG) Random2_32() uint32 {
	return r.Secondary.NextStream(Stream2)
}

// Random2 devuelve los 16 bits altos de Random2_32.
func (r *RNG) Random2() uint16 {
	return uint16(r.Random2_32() >> 16)
}

// AdvanceRandom consume un paso del generador principal.
func (r *RNG) AdvanceRandom() {
	r.Random32()
}

// Shuffle baraja un slice in-place replicando exactamente SHUFFLE_IMPL de src/random.c
// (reemplaza a Shuffle8, Shuffle16, Shuffle32 y ShuffleN con genéricos de Go).
// Nota de fidelidad: conserva la condición `n > 1` tras `--n` de PBH.
func Shuffle[T any](r *RNG, data []T) {
	n := len(data)
	if n <= 2 {
		return
	}
	n--
	for n > 1 {
		j := int((uint64(r.Random()) * uint64(n+1)) >> 16)
		data[n], data[j] = data[j], data[n]
		n--
	}
}

// ShuffleList baraja un slice de uint16 usando Fisher-Yates completo con módulo
// (fiel a ShuffleList en src/random.c).
func (r *RNG) ShuffleList(list []uint16) {
	for i := len(list) - 1; i > 0; i-- {
		j := int(r.Random()) % (i + 1)
		list[j], list[i] = list[i], list[j]
	}
}

// RandomUniformDefault devuelve un entero uniforme en [lo, hi] inclusivo.
// Cuando lo == hi consume 1 tirada de Random() y devuelve lo, igual que src/random.c.
func (r *RNG) RandomUniformDefault(tag RandomTag, lo, hi uint32) uint32 {
	if lo > hi {
		return lo
	}
	return lo + uint32(((uint64(hi)-uint64(lo)+1)*uint64(r.Random()))>>16)
}

// RandomUniform devuelve un entero uniforme en [lo, hi] inclusivo, consultando Hook si existe.
func (r *RNG) RandomUniform(tag RandomTag, lo, hi uint32) uint32 {
	if r.Hook != nil {
		if v, ok := r.Hook.RandomUniform(tag, lo, hi); ok {
			return v
		}
	}
	return r.RandomUniformDefault(tag, lo, hi)
}

// RandomUniformExceptDefault devuelve un entero uniforme en [lo, hi] excluyendo los rechazados por reject.
// Cuando lo == hi consume 1 tirada de Random() y devuelve lo (evita bucle infinito si reject(lo) es true).
func (r *RNG) RandomUniformExceptDefault(tag RandomTag, lo, hi uint32, reject func(uint32) bool) uint32 {
	if lo > hi {
		return lo
	}
	if lo == hi {
		_ = r.Random()
		return lo
	}
	for {
		n := lo + uint32(((uint64(hi)-uint64(lo)+1)*uint64(r.Random()))>>16)
		if reject == nil || !reject(n) {
			return n
		}
	}
}

// RandomUniformExcept devuelve un entero uniforme en [lo, hi] excluyendo valores rechazados, consultando Hook si existe.
func (r *RNG) RandomUniformExcept(tag RandomTag, lo, hi uint32, reject func(uint32) bool) uint32 {
	if r.Hook != nil {
		if v, ok := r.Hook.RandomUniformExcept(tag, lo, hi, reject); ok {
			return v
		}
	}
	return r.RandomUniformExceptDefault(tag, lo, hi, reject)
}

// RandomWeightedArrayDefault elige un índice [0, len(weights)-1] proporcional a weights con suma sum.
func (r *RNG) RandomWeightedArrayDefault(tag RandomTag, sum uint32, weights []uint16) uint32 {
	n := len(weights)
	if n == 0 {
		return 0
	}
	targetSum := uint32((uint64(sum) * uint64(r.Random())) >> 16)
	for i := 0; i < n-1; i++ {
		if targetSum < uint32(weights[i]) {
			return uint32(i)
		}
		targetSum -= uint32(weights[i])
	}
	return uint32(n - 1)
}

// RandomWeightedArray elige un índice ponderado consultando Hook si existe.
func (r *RNG) RandomWeightedArray(tag RandomTag, sum uint32, weights []uint16) uint32 {
	if r.Hook != nil {
		if v, ok := r.Hook.RandomWeightedArray(tag, sum, weights); ok {
			return v
		}
	}
	return r.RandomWeightedArrayDefault(tag, sum, weights)
}

// RandomWeighted devuelve un índice en [0, len(weights)-1] proporcional a los pesos indicados.
func (r *RNG) RandomWeighted(tag RandomTag, weights ...uint16) uint32 {
	var sum uint32
	for _, w := range weights {
		sum += uint32(w)
	}
	return r.RandomWeightedArray(tag, sum, weights)
}

// RandomChance devuelve true con probabilidad successes/total y false con 1-successes/total.
// Alineado con PBH (include/random.h): siempre delega en RandomWeighted(tag, total-successes, successes)
// sin short-circuit en 0 ni en successes==total para mantener sincronizado el estado del RNG
// y los hooks de prueba (acota successes > total para evitar underflow en uint16).
func (r *RNG) RandomChance(tag RandomTag, successes, total uint16) bool {
	if successes > total {
		successes = total
	}
	return r.RandomWeighted(tag, total-successes, successes) != 0
}

// RandomPercentage devuelve true con probabilidad t/100 y false con 1-t/100.
func (r *RNG) RandomPercentage(tag RandomTag, t int) bool {
	if t <= 0 {
		return false
	}
	if t >= 100 {
		return true
	}
	weights := [2]uint16{uint16(100 - t), uint16(t)}
	return r.RandomWeightedArray(tag, 100, weights[:]) != 0
}

// RandomElement devuelve un elemento uniforme del slice (reemplaza a RandomElementArray).
// Fiel a PBH (src/random.c): consulta primero Hook.RandomElementIndex y, si no hay override,
// delega en RandomUniformDefault sin pasar por el hook de RandomUniform.
func RandomElement[T any](r *RNG, tag RandomTag, slice []T) T {
	var zero T
	n := uint32(len(slice))
	if n == 0 {
		return zero
	}
	if r.Hook != nil {
		if idx, ok := r.Hook.RandomElementIndex(tag, n); ok && idx < n {
			return slice[idx]
		}
	}
	idx := r.RandomUniformDefault(tag, 0, n-1)
	return slice[idx]
}

// RandomWeightedIndex devuelve un índice aleatorio según una lista de pesos uint8.
// Preserva exactamente la lógica (incluyendo `<= weightSum`) de src/random.c.
func (r *RNG) RandomWeightedIndex(weights []uint8) uint8 {
	var weightSum uint16
	for _, w := range weights {
		weightSum += uint16(w)
	}
	var randomValue uint16
	if weightSum > 0 {
		randomValue = r.Random() % weightSum
	}
	weightSum = 0
	for i, w := range weights {
		weightSum += uint16(w)
		if randomValue <= weightSum {
			return uint8(i)
		}
	}
	return 0
}

// RandomBit devuelve una palabra uint32 con un único bit encendido elegido uniformemente
// entre los bits activos de bits (devuelve 0 si bits == 0).
func (r *RNG) RandomBit(tag RandomTag, bitmask uint32) uint32 {
	var setBits [32]uint32
	var n uint32
	for mask := uint32(1); mask != 0; mask <<= 1 {
		if bitmask&mask != 0 {
			setBits[n] = mask
			n++
		}
	}
	if n == 0 {
		return 0
	}
	return setBits[r.RandomUniform(tag, 0, n-1)]
}

// RandomBitIndex devuelve el índice (0..31) de un bit activo elegido uniformemente
// en bitmask (devuelve 0 si bitmask == 0).
func (r *RNG) RandomBitIndex(tag RandomTag, bitmask uint32) uint32 {
	var setIndexes [32]uint8
	var n uint32
	for i := uint32(0); i < 32; i++ {
		if bitmask&(1<<i) != 0 {
			setIndexes[n] = uint8(i)
			n++
		}
	}
	if n == 0 {
		return 0
	}
	return uint32(setIndexes[r.RandomUniform(tag, 0, n-1)])
}

// RandomMinMax devuelve un uint8 aleatorio en [minVal, maxVal] inclusivo.
// Cuando minVal == maxVal consume 1 tirada de Random() y devuelve minVal, igual que src/random.c.
func (r *RNG) RandomMinMax(minVal, maxVal uint8) uint8 {
	if minVal > maxVal {
		return minVal
	}
	return uint8(r.Random()%(uint16(maxVal)-uint16(minVal)+1)) + minVal
}