// PBH Ref: include/constants/event_bg.h
package constants

// BGEventKind identifica el tipo y requisito de orientación de un evento de fondo en el mapa.
type BGEventKind uint8

const (
	BGEventPlayerFacingAny   BGEventKind = iota // 0
	BGEventPlayerFacingNorth                    // 1
	BGEventPlayerFacingSouth                    // 2
	BGEventPlayerFacingEast                     // 3
	BGEventPlayerFacingWest                     // 4

	// Hueco intencional en PBH: valores 5 y 6 sin definir.

	BGEventHiddenItem BGEventKind = 7
	BGEventSecretBase BGEventKind = 8
)