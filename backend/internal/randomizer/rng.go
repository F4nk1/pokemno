package randomizer

import (
	"hash/fnv"
	"math/rand"
)

// NewSeededRNG produces a deterministic pseudo-random generator from arbitrary string parts.
// Using (roomSeed, characterId) guarantees unique starters per player while remaining reproducible.
func NewSeededRNG(parts ...string) *rand.Rand {
	h := fnv.New64a()
	for _, p := range parts {
		_, _ = h.Write([]byte(p))
		_, _ = h.Write([]byte{0})
	}
	return rand.New(rand.NewSource(int64(h.Sum64())))
}
