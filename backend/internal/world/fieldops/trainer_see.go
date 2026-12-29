// PBH Ref: src/trainer_see.c, include/trainer_see.h (lógica pura de línea de visión y aproximación)
// --- cuidado revisar por ser implementacion de IA
package fieldops

import (
	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
	"github.com/F4nk1/pokemno/backend/internal/world/movement"
	"github.com/F4nk1/pokemno/backend/internal/world/state"
)

// ApproachingTrainer replica struct ApproachingTrainer de include/trainer_see.h.
type ApproachingTrainer struct {
	ObjectEventID   uint8
	Radius          uint8 // distancia en tiles hasta el jugador (se aproxima Radius - 1 pasos)
	ApproachDir     constants.Direction
	TrainerScriptID string
	IsDoubleBattle  bool
	IsNonTrainer    bool // PBH: numTrainers == 0xFF (evento de aproximación sin trainerbattle)
}

// TrainerScriptQuery desacopla la inspección del script del entrenador (que vivirá en scriptvm M6)
// para determinar si el entrenador ya fue derrotado, si es doble o si es un evento no-entrenador.
type TrainerScriptQuery interface {
	InspectTrainerObject(objectEventID uint8, obj *movement.ObjectEvent) TrainerObjectCheck
}

// TrainerObjectCheck describe el resultado de inspeccionar el script del ObjectEvent entrenador.
type TrainerObjectCheck struct {
	CanEngage      bool
	IsNonTrainer   bool
	IsDoubleBattle bool
	ScriptID       string
}

// TrainerSightState mantiene el estado de entrenadores aproximándose al jugador sin globales mutables
// (PBH: gApproachingTrainers, gNoOfApproachingTrainers, gApproachingTrainerId, gTrainerApproachedPlayer).
type TrainerSightState struct {
	ApproachingTrainers     [2]ApproachingTrainer
	NumApproaching          uint8
	ApproachingTrainerID    uint8
	TrainerApproachedPlayer bool
	WhichTrainerToFaceAfter uint16
}

// CountUsablePartyMons devuelve cuántos Pokémon válidos con PS > 0 tiene el jugador (para combates dobles).
func CountUsablePartyMons(party []entity.Pokemon) int {
	count := 0
	limit := len(party)
	if limit > constants.PartySize {
		limit = constants.PartySize
	}
	for i := 0; i < limit; i++ {
		if isMonValidSpecies(&party[i]) && party[i].HP > 0 {
			count++
		}
	}
	return count
}

// Reset limpia el estado de aproximación de entrenadores.
func (ts *TrainerSightState) Reset() {
	ts.ApproachingTrainers = [2]ApproachingTrainer{}
	ts.NumApproaching = 0
	ts.ApproachingTrainerID = 0
	ts.TrainerApproachedPlayer = false
}

// CheckForTrainersWantingBattle busca entrenadores activos cuya línea de visión alcance al jugador,
// ordenados por LocalID ascendente igual que PBH, respetando OW_FLAG_NO_TRAINER_SEE y las reglas
// de combate doble (PBH: CheckForTrainersWantingBattle).
func (ts *TrainerSightState) CheckForTrainersWantingBattle(
	wm *movement.WorldMovement,
	ws *state.WorldState,
	owCfg config.OverworldConfig,
	party []entity.Pokemon,
	frontier state.FrontierWorldPort,
	query TrainerScriptQuery,
) bool {
	if ts == nil || wm == nil {
		return false
	}
	if owCfg.FlagNoTrainerSee != 0 && ws != nil && ws.FlagGet(owCfg.FlagNoTrainerSee) {
		return false
	}

	ts.NumApproaching = 0
	ts.ApproachingTrainerID = 0

	var trainerObjects [movement.ObjectEventsCount]uint8
	trainerCount := 0
	for i := uint8(0); i < movement.ObjectEventsCount; i++ {
		obj := &wm.ObjectEvents[i]
		if !obj.Active || obj.IsPlayer {
			continue
		}
		if obj.TrainerType != constants.TrainerTypeNormal &&
			obj.TrainerType != constants.TrainerTypeSeeAllDirections &&
			obj.TrainerType != constants.TrainerTypeBuried {
			continue
		}
		trainerObjects[trainerCount] = i
		trainerCount++
	}

	// Insertion sort por LocalID ascendente (PBH: src/trainer_see.c:457-467).
	for i := 1; i < trainerCount; i++ {
		x := trainerObjects[i]
		j := i
		for j > 0 && wm.ObjectEvents[trainerObjects[j-1]].LocalID > wm.ObjectEvents[x].LocalID {
			trainerObjects[j] = trainerObjects[j-1]
			j--
		}
		trainerObjects[j] = x
	}

	hasTwoUsable := CountUsablePartyMons(party) >= 2

	for i := 0; i < trainerCount; i++ {
		objID := trainerObjects[i]
		num := ts.checkTrainer(wm, objID, hasTwoUsable, frontier, query)
		if num == 0xFF {
			wm.SelectedObjectEvent = objID
			if ws != nil {
				ws.SpecialVarLastTalked = uint16(wm.ObjectEvents[objID].LocalID)
			}
			ts.TrainerApproachedPlayer = true
			return true
		}
		if num == 2 {
			break
		}
		if num == 0 {
			continue
		}
		if ts.NumApproaching > 1 {
			break
		}
		if !hasTwoUsable {
			break
		}
	}

	if ts.NumApproaching > 0 {
		wm.SelectedObjectEvent = ts.ApproachingTrainers[0].ObjectEventID
		if ws != nil {
			ws.SpecialVarLastTalked = uint16(wm.ObjectEvents[ts.ApproachingTrainers[0].ObjectEventID].LocalID)
		}
		ts.TrainerApproachedPlayer = true
		return true
	}

	ts.TrainerApproachedPlayer = false
	return false
}

func (ts *TrainerSightState) checkTrainer(
	wm *movement.WorldMovement,
	objectEventID uint8,
	hasTwoUsable bool,
	frontier state.FrontierWorldPort,
	query TrainerScriptQuery,
) uint8 {
	obj := &wm.ObjectEvents[objectEventID]
	dist, dir := GetTrainerApproachDistance(wm, obj, frontier)
	if dist == 0 {
		return 0
	}

	check := TrainerObjectCheck{
		CanEngage: true,
	}
	if query != nil {
		check = query.InspectTrainerObject(objectEventID, obj)
	}
	if !check.CanEngage {
		return 0
	}

	numTrainers := uint8(1)
	if check.IsNonTrainer {
		numTrainers = 0xFF
	} else if check.IsDoubleBattle {
		if !hasTwoUsable {
			return 0
		}
		numTrainers = 2
	}

	if int(ts.NumApproaching) >= len(ts.ApproachingTrainers) {
		return 0
	}
	ts.ApproachingTrainers[ts.NumApproaching] = ApproachingTrainer{
		ObjectEventID:   objectEventID,
		Radius:          dist,
		ApproachDir:     dir,
		TrainerScriptID: check.ScriptID,
		IsDoubleBattle:  check.IsDoubleBattle,
		IsNonTrainer:    check.IsNonTrainer,
	}
	ts.NumApproaching++
	return numTrainers
}

// GetTrainerApproachDistance calcula la distancia (en tiles) y dirección en que trainerObj ve al jugador
// tras comprobar obstáculos intermedios; devuelve (0, DirNone) si no hay línea de visión válida
// (PBH: GetTrainerApproachDistance).
func GetTrainerApproachDistance(
	wm *movement.WorldMovement,
	trainerObj *movement.ObjectEvent,
	frontier state.FrontierWorldPort,
) (uint8, constants.Direction) {
	if wm == nil || trainerObj == nil {
		return 0, constants.DirNone
	}
	px, py := wm.PlayerGetDestCoords()
	sightRange := int16(trainerObj.TrainerRangeOrBerryTreeID)
	if frontier != nil {
		if overrideRange, ok := frontier.FrontierTrainerSightRange(uint8(trainerObj.LocalID)); ok {
			sightRange = int16(overrideRange)
		}
	}
	if sightRange <= 0 {
		return 0, constants.DirNone
	}

	if trainerObj.TrainerType == constants.TrainerTypeNormal {
		if trainerObj.FacingDirection < constants.DirSouth || trainerObj.FacingDirection > constants.DirEast {
			return 0, constants.DirNone
		}
		dist := directionalApproachDistance(trainerObj, trainerObj.FacingDirection, sightRange, px, py)
		if CheckPathBetweenTrainerAndPlayer(wm, trainerObj, dist, trainerObj.FacingDirection) != 0 {
			return dist, trainerObj.FacingDirection
		}
		return 0, constants.DirNone
	}

	// TrainerTypeSeeAllDirections / TrainerTypeBuried: comprueba S, N, W, E en ese orden exacto de PBH.
	dirs := [4]constants.Direction{constants.DirSouth, constants.DirNorth, constants.DirWest, constants.DirEast}
	for _, dir := range dirs {
		dist := directionalApproachDistance(trainerObj, dir, sightRange, px, py)
		if CheckPathBetweenTrainerAndPlayer(wm, trainerObj, dist, dir) != 0 {
			return dist, dir
		}
	}
	return 0, constants.DirNone
}

func directionalApproachDistance(trainerObj *movement.ObjectEvent, dir constants.Direction, sightRange, px, py int16) uint8 {
	switch dir {
	case constants.DirSouth:
		if trainerObj.CurrentCoords.X == px && py > trainerObj.CurrentCoords.Y && py <= trainerObj.CurrentCoords.Y+sightRange {
			return uint8(py - trainerObj.CurrentCoords.Y)
		}
	case constants.DirNorth:
		if trainerObj.CurrentCoords.X == px && py < trainerObj.CurrentCoords.Y && py >= trainerObj.CurrentCoords.Y-sightRange {
			return uint8(trainerObj.CurrentCoords.Y - py)
		}
	case constants.DirWest:
		if trainerObj.CurrentCoords.Y == py && px < trainerObj.CurrentCoords.X && px >= trainerObj.CurrentCoords.X-sightRange {
			return uint8(trainerObj.CurrentCoords.X - px)
		}
	case constants.DirEast:
		if trainerObj.CurrentCoords.Y == py && px > trainerObj.CurrentCoords.X && px <= trainerObj.CurrentCoords.X+sightRange {
			return uint8(px - trainerObj.CurrentCoords.X)
		}
	}
	return 0
}

// CheckPathBetweenTrainerAndPlayer verifica que los tiles intermedios entre el entrenador y el jugador
// estén libres (ignorando CollisionOutsideRange) y que la casilla destino sea el jugador
// (PBH: CheckPathBetweenTrainerAndPlayer).
func CheckPathBetweenTrainerAndPlayer(
	wm *movement.WorldMovement,
	trainerObj *movement.ObjectEvent,
	approachDistance uint8,
	dir constants.Direction,
) uint8 {
	if wm == nil || trainerObj == nil || approachDistance == 0 {
		return 0
	}

	x := trainerObj.CurrentCoords.X
	y := trainerObj.CurrentCoords.Y

	movement.MoveCoords(dir, &x, &y)
	outsideRangeBit := uint8(1 << (uint8(movement.CollisionOutsideRange) - 1))
	for i := uint8(0); i < approachDistance-1; i++ {
		flags := wm.GetCollisionFlagsAtCoords(trainerObj, x, y, dir)
		if flags != 0 && (flags&^outsideRangeBit) != 0 {
			return 0
		}
		movement.MoveCoords(dir, &x, &y)
	}

	origRangeX := trainerObj.RangeX
	origRangeY := trainerObj.RangeY
	trainerObj.RangeX = 0
	trainerObj.RangeY = 0
	col := wm.GetCollisionAtCoords(trainerObj, x, y, dir)
	trainerObj.RangeX = origRangeX
	trainerObj.RangeY = origRangeY

	if col == movement.CollisionObjectEvent {
		return approachDistance
	}
	return 0
}
