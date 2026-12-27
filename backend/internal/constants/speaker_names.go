// PBH Ref: include/constants/speaker_names.h
package constants

// SpeakerName identifica el hablante asociado a un diálogo de script.
type SpeakerName uint8

const (
	SpNameNone SpeakerName = iota
	SpNameMom
	SpNamePlayer
	SpNameCount
)