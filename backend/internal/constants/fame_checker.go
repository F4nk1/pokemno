// PBH Ref: include/constants/fame_checker.h
package constants

// FameCheckerPerson identifica a cada personaje registrado en el Fame Checker.
type FameCheckerPerson uint8

const (
	FameCheckerOak FameCheckerPerson = iota
	FameCheckerDaisy
	FameCheckerBrock
	FameCheckerMisty
	FameCheckerLtSurge
	FameCheckerErika
	FameCheckerKoga
	FameCheckerSabrina
	FameCheckerBlaine
	FameCheckerLorelei
	FameCheckerBruno
	FameCheckerAgatha
	FameCheckerLance
	FameCheckerBill
	FameCheckerMrFuji
	FameCheckerGiovanni
	NumFameCheckerPersons
)

// FameCheckerPickState representa el estado de descubrimiento/visualización de un personaje en el Fame Checker.
type FameCheckerPickState uint8

const (
	FCPickStateNoDraw FameCheckerPickState = iota
	FCPickStateSilhouette
	FCPickStateColored
)