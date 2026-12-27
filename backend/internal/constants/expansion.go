// PBH Ref: include/constants/expansion.h
package constants

// Last version: 1.15.0
const (
	ExpansionVersionMajor uint8 = 1
	ExpansionVersionMinor uint8 = 15
	ExpansionVersionPatch uint8 = 0

	// FALSE if this this version of Expansion is not a tagged commit, i.e.
	// it contains unreleased changes.
	ExpansionTaggedRelease bool = true
)