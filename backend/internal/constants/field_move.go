// PBH Ref: include/constants/field_move.h
package constants

// FieldMove identifica cada movimiento utilizable en el overworld.
// Nota PBH: FieldMoveRockClimb (OW_ROCK_CLIMB_FIELD_MOVE) y FieldMoveDefog
// (OW_DEFOG_FIELD_MOVE) son condicionales en C; aquí se incluyen siempre para
// mantener IDs estables sin acoplar constants a config.
type FieldMove uint8

const (
	FieldMoveCut FieldMove = iota
	FieldMoveFlash
	FieldMoveRockSmash
	FieldMoveStrength
	FieldMoveSurf
	FieldMoveFly
	FieldMoveDive
	FieldMoveWaterfall
	FieldMoveTeleport
	FieldMoveDig
	FieldMoveSecretPower
	FieldMoveMilkDrink
	FieldMoveSoftBoiled
	FieldMoveSweetScent
	FieldMoveHeadbutt
	FieldMoveRockClimb // PBH: #if OW_ROCK_CLIMB_FIELD_MOVE == TRUE
	FieldMoveDefog     // PBH: #if OW_DEFOG_FIELD_MOVE == TRUE
	FieldMovesCount
)

// IsFieldMoveEnabled evalúa si un FieldMove está habilitado según los flags de
// configuración equivalentes a OW_ROCK_CLIMB_FIELD_MOVE y OW_DEFOG_FIELD_MOVE.
func IsFieldMoveEnabled(move FieldMove, rockClimbEnabled, defogEnabled bool) bool {
	switch move {
	case FieldMoveRockClimb:
		return rockClimbEnabled
	case FieldMoveDefog:
		return defogEnabled
	default:
		return move < FieldMovesCount
	}
}