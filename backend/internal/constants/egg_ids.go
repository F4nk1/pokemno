// PBH Ref: include/constants/egg_ids.h
package constants

// EggID representa los IDs de especies con huevos personalizados.
// IDs for species with custom eggs
type EggID uint8

const (
	EggIDNone    EggID = iota // 0
	EggIDManaphy              // 1
	EggIDCount                // 2
)