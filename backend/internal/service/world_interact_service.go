package service

import (
	"context"
	"fmt"
	"math/rand"
	"strings"

	"github.com/F4nk1/pokemno/backend/internal/common"
	"github.com/F4nk1/pokemno/backend/internal/gamedata"
	"github.com/F4nk1/pokemno/backend/internal/model"
	"github.com/F4nk1/pokemno/backend/internal/randomizer"
)

// InteractResult captures all possible outcomes of pressing Interact facing a tile or NPC.
type InteractResult struct {
	OpenPC           bool
	StarterChoices   []randomizer.StarterOption
	ShopNPC          *gamedata.MapNPC
	Ferry            *FerryOffer
	Dialog           *DialogNotice
	InventoryUpdated bool
	StartTrainer     *gamedata.MapNPC
	SpecialWildKind  string
	SurfMoved        bool
	RouteLocked      bool
	Err              *ServiceError
}

func facingDelta(facing string) (int, int) {
	switch facing {
	case "up":
		return 0, -1
	case "left":
		return -1, 0
	case "right":
		return 1, 0
	default:
		return 0, 1
	}
}

func (w *WorldService) HasFieldHM(ctx context.Context, charID, hm string) bool {
	moveMap := map[string]struct {
		moveID  string
		itemIDs []string
	}{
		"cut":        {"MOVE_CUT", []string{"ITEM_HM_CUT", "ITEM_HM01"}},
		"fly":        {"MOVE_FLY", []string{"ITEM_HM_FLY", "ITEM_HM02"}},
		"surf":       {"MOVE_SURF", []string{"ITEM_HM_SURF", "ITEM_HM03"}},
		"strength":   {"MOVE_STRENGTH", []string{"ITEM_HM_STRENGTH", "ITEM_HM04"}},
		"flash":      {"MOVE_FLASH", []string{"ITEM_HM_FLASH", "ITEM_HM05"}},
		"rock_smash": {"MOVE_ROCK_SMASH", []string{"ITEM_HM_ROCK_SMASH", "ITEM_HM06"}},
		"waterfall":  {"MOVE_WATERFALL", []string{"ITEM_HM_WATERFALL", "ITEM_HM07"}},
		"dive":       {"MOVE_DIVE", []string{"ITEM_HM_DIVE", "ITEM_HM08"}},
	}
	spec, ok := moveMap[hm]
	if !ok {
		return false
	}
	for _, itemID := range spec.itemIDs {
		if has, _ := w.repo.HasItem(ctx, charID, itemID); has {
			return true
		}
	}
	party, _ := w.repo.ListParty(ctx, charID)
	for _, mon := range party {
		for _, mv := range mon.Moves {
			if mv.MoveID == spec.moveID {
				return true
			}
		}
	}
	return false
}

func (w *WorldService) Interact(ctx context.Context, sess PlayerSession, room *model.Room, ch *model.Character, facing string, rng *rand.Rand) InteractResult {
	if w.battles.InAnyBattle(ch.ID) {
		return InteractResult{}
	}
	if facing != "" {
		ch.Facing = facing
	}
	dx, dy := facingDelta(ch.Facing)
	fx, fy := ch.X+dx, ch.Y+dy

	behAhead := w.cat.BehaviorAt(ch.MapID, fx, fy)
	if behAhead == gamedata.MBPC || behAhead == gamedata.MBPlayerRoomPCOn {
		return InteractResult{OpenPC: true}
	}

	if sign := w.cat.SignAt(ch.MapID, fx, fy); sign != nil {
		return InteractResult{Dialog: &DialogNotice{Speaker: "Cartel", Text: sign.Text}}
	}

	collectedFlags := w.collectedFlagsFor(ctx, sess, ch.ID)
	if hid := w.cat.HiddenItemAt(ch.MapID, fx, fy, collectedFlags); hid != nil {
		res := w.collectHiddenItem(ctx, room, ch, hid, fx, fy)
		sess.InvalidateFlagsCache()
		return res
	}

	flags, _ := w.repo.ListFlags(ctx, ch.ID)
	for dist := 1; dist <= 2; dist++ {
		npc := w.cat.NpcAt(ch.MapID, ch.X+dx*dist, ch.Y+dy*dist)
		if npc == nil {
			continue
		}
		if dist == 2 && npc.Action != "heal" && npc.Action != "shop" {
			continue
		}
		if (npc.Action == "item_ball" || npc.Action == "obstacle") && npc.FlagKey != "" && flags[npc.FlagKey] > 0 {
			continue
		}
		res := w.interactWithNPC(ctx, room, ch, npc, flags, rng)
		if npc.Action == "item_ball" || npc.Action == "obstacle" {
			sess.InvalidateFlagsCache()
		}
		return res
	}

	surfing, _, _ := sess.MovementFlags()
	if !surfing && w.cat.IsSurfWater(ch.MapID, fx, fy) {
		return w.startSurfInteract(ctx, sess, ch, fx, fy)
	}
	return InteractResult{}
}

func (w *WorldService) collectHiddenItem(ctx context.Context, room *model.Room, ch *model.Character, hid *gamedata.MapHiddenItem, fx, fy int) InteractResult {
	actualItem := randomizer.RollGroundItem(w.cat, room.Seed, ch.MapID, hid.FlagKey, hid.ItemID, room.Rules)
	if hid.FlagKey != "" {
		_ = w.repo.SetFlag(ctx, ch.ID, hid.FlagKey, 1)
	}
	_ = w.repo.GrantItem(ctx, ch.ID, actualItem, 1)
	itemName := actualItem
	if def, ok := w.cat.Items[actualItem]; ok && def.Name != "" {
		itemName = def.Name
	}
	return InteractResult{
		InventoryUpdated: true,
		Dialog: &DialogNotice{
			Speaker: "Objeto oculto",
			Text:    fmt.Sprintf("¡Encontraste un objeto oculto: %s!", itemName),
			FxKind:  "item_found", FxX: fx, FxY: fy,
		},
	}
}

func (w *WorldService) interactWithNPC(ctx context.Context, room *model.Room, ch *model.Character, npc *gamedata.MapNPC, flags map[string]int, rng *rand.Rand) InteractResult {
	switch npc.Action {
	case "starter":
		if !ch.HasStarter {
			if opts, err := w.repo.GetOrCreateStarters(ctx, room, ch.ID); err == nil {
				return InteractResult{StarterChoices: opts}
			}
		}
		return InteractResult{Dialog: &DialogNotice{Speaker: npc.Name, Text: "¡Cuida bien de tu compañero! Explora Hoenn y desafía los gimnasios.", NpcID: npc.ID}}
	case "heal":
		if err := w.repo.HealParty(ctx, ch.ID); err != nil {
			return InteractResult{Err: &ServiceError{Code: common.DATABASE_ERROR, Message: "No se pudo curar al equipo"}}
		}
		_ = w.repo.SaveRespawnPoint(ctx, ch, ch.MapID, ch.X, ch.Y)
		return InteractResult{
			InventoryUpdated: true,
			Dialog: &DialogNotice{
				Speaker: npc.Name, Text: npc.Dialog,
				FxKind: "heal_center", FxX: npc.X, FxY: npc.Y, NpcID: npc.ID,
			},
		}
	case "shop":
		return InteractResult{ShopNPC: npc}
	case "obstacle":
		return w.interactWithObstacle(ctx, ch, npc, rng)
	case "item_ball":
		actualItem := randomizer.RollGroundItem(w.cat, room.Seed, ch.MapID, npc.FlagKey, npc.ItemID, room.Rules)
		qty := max(1, npc.Quantity)
		if npc.FlagKey != "" {
			_ = w.repo.SetFlag(ctx, ch.ID, npc.FlagKey, 1)
		}
		_ = w.repo.GrantItem(ctx, ch.ID, actualItem, qty)
		itemName := actualItem
		if def, ok := w.cat.Items[actualItem]; ok && def.Name != "" {
			itemName = def.Name
		}
		return InteractResult{
			InventoryUpdated: true,
			Dialog: &DialogNotice{
				Speaker: "Objeto",
				Text:    fmt.Sprintf("¡Encontraste %s (x%d) y lo guardaste en la mochila!", itemName, qty),
				FxKind:  "item_found", FxX: npc.X, FxY: npc.Y,
			},
		}
	case "ferry":
		parts := strings.Split(npc.Dialog, ":")
		if len(parts) < 3 {
			return InteractResult{}
		}
		destID := parts[0]
		vessel := "boat"
		if len(parts) >= 4 && parts[3] != "" {
			vessel = parts[3]
		}
		destName := destID
		if len(parts) >= 5 && parts[4] != "" {
			destName = parts[4]
		} else if dest, ok := w.cat.World.Maps[destID]; ok && dest.Name != "" {
			destName = dest.Name
		}
		return InteractResult{Ferry: &FerryOffer{NpcID: npc.ID, CaptainName: npc.Name, DestMapID: destID, DestName: destName, Vessel: vessel}}
	case "trainer":
		if !ch.HasStarter {
			return InteractResult{Dialog: &DialogNotice{Speaker: npc.Name, Text: "Primero elige tu Pokémon inicial con el Prof. Abedul."}}
		}
		if flags["trainer:"+npc.TrainerID] > 0 {
			return InteractResult{Dialog: &DialogNotice{Speaker: npc.Name, Text: "¡Ya me derrotaste! Sigue entrenando tu equipo.", NpcID: npc.ID}}
		}
		return InteractResult{StartTrainer: npc}
	default:
		return InteractResult{Dialog: &DialogNotice{Speaker: npc.Name, Text: npc.Dialog, NpcID: npc.ID}}
	}
}

func (w *WorldService) interactWithObstacle(ctx context.Context, ch *model.Character, npc *gamedata.MapNPC, rng *rand.Rand) InteractResult {
	if w.HasFieldHM(ctx, ch.ID, npc.HMRequired) {
		if npc.FlagKey != "" {
			_ = w.repo.SetFlag(ctx, ch.ID, npc.FlagKey, 1)
		}
		verb := map[string]string{
			"cut":        "¡Cortaste el árbol con Corte!",
			"rock_smash": "¡Destrozaste la roca con Golpe Roca!",
			"strength":   "¡Apartaste la roca pesada con Fuerza!",
		}[npc.HMRequired]
		if verb == "" {
			verb = "¡Despejaste el obstáculo!"
		}
		res := InteractResult{
			InventoryUpdated: true,
			Dialog: &DialogNotice{
				Speaker: "MO", Text: verb,
				FxKind: "hm_" + npc.HMRequired, FxX: npc.X, FxY: npc.Y,
			},
		}
		if npc.HMRequired == "rock_smash" && ch.HasStarter && rng.Intn(100) < 35 {
			res.SpecialWildKind = "rock_smash"
		}
		return res
	}
	reqTxt := map[string]string{
		"cut":        "Este árbol puede cortarse con la MO01 (Corte).",
		"rock_smash": "Esta roca puede romperse con la MO06 (Golpe Roca).",
		"strength":   "Esta roca pesada puede moverse con la MO04 (Fuerza).",
	}[npc.HMRequired]
	return InteractResult{Dialog: &DialogNotice{Speaker: npc.Name, Text: reqTxt, NpcID: npc.ID}}
}

func (w *WorldService) startSurfInteract(ctx context.Context, sess PlayerSession, ch *model.Character, fx, fy int) InteractResult {
	if !w.HasFieldHM(ctx, ch.ID, "surf") {
		return InteractResult{Dialog: &DialogNotice{Speaker: "Agua", Text: "El agua es profunda. Necesitas la MO03 (Surf) para navegar."}}
	}
	_, _, running := sess.MovementFlags()
	sess.SetMovementFlags(true, false, running)
	ch.X, ch.Y = fx, fy
	ch.Surfing, ch.Biking = true, false
	sess.SetPosition(ch.MapID, fx, fy, ch.Facing)
	_ = w.repo.SaveCharacterPosition(ctx, ch)
	locked, _ := w.repo.IsRouteLocked(ctx, ch.ID, ch.MapID)
	return InteractResult{SurfMoved: true, RouteLocked: locked}
}

func (w *WorldService) ExecuteFieldAction(ctx context.Context, sess PlayerSession, ch *model.Character, action string, rng *rand.Rand) FieldActionResult {
	if w.battles.InAnyBattle(ch.ID) {
		return FieldActionResult{}
	}
	surfing, biking, running := sess.MovementFlags()
	dx, dy := facingDelta(ch.Facing)
	fx, fy := ch.X+dx, ch.Y+dy
	switch action {
	case "bike":
		if md, ok := w.cat.Maps[ch.MapID]; ok && md.IsInterior {
			return FieldActionResult{Err: &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: "No puedes usar la Bicicleta en interiores."}}
		}
		if surfing {
			return FieldActionResult{Err: &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: "No puedes usar la Bicicleta sobre el agua."}}
		}
		hasMach, _ := w.repo.HasItem(ctx, ch.ID, "ITEM_MACH_BIKE")
		hasAcro, _ := w.repo.HasItem(ctx, ch.ID, "ITEM_ACRO_BIKE")
		if !hasMach && !hasAcro {
			return FieldActionResult{Err: &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: "Necesitas una Bicicleta en tu mochila."}}
		}
		sess.SetMovementFlags(surfing, !biking, running)
		locked, _ := w.repo.IsRouteLocked(ctx, ch.ID, ch.MapID)
		return FieldActionResult{SendMoveAck: true, RouteLocked: locked}
	case "fish":
		if !ch.HasStarter {
			return FieldActionResult{}
		}
		if !w.cat.IsSurfWater(ch.MapID, fx, fy) && !surfing {
			return FieldActionResult{Dialog: &DialogNotice{Speaker: "Pesca", Text: "Acércate al borde del agua y mira hacia ella para pescar."}}
		}
		hasOld, _ := w.repo.HasItem(ctx, ch.ID, "ITEM_OLD_ROD")
		hasGood, _ := w.repo.HasItem(ctx, ch.ID, "ITEM_GOOD_ROD")
		hasSuper, _ := w.repo.HasItem(ctx, ch.ID, "ITEM_SUPER_ROD")
		if !hasOld && !hasGood && !hasSuper {
			return FieldActionResult{Err: &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: "Necesitas una Caña de Pescar en tu mochila."}}
		}
		if rng.Intn(100) < 75 {
			return FieldActionResult{SpecialWildKind: "fish"}
		}
		return FieldActionResult{Dialog: &DialogNotice{Speaker: "Pesca", Text: "Ni un solo mordisco... ¡Inténtalo de nuevo!", FxKind: "fish_fail", FxX: fx, FxY: fy}}
	case "surf":
		if !surfing && w.cat.IsSurfWater(ch.MapID, fx, fy) {
			if !w.HasFieldHM(ctx, ch.ID, "surf") {
				return FieldActionResult{Err: &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: "Necesitas Surf o la MO03."}}
			}
			sess.SetMovementFlags(true, false, running)
			ch.X, ch.Y = fx, fy
			ch.Surfing, ch.Biking = true, false
			sess.SetPosition(ch.MapID, fx, fy, ch.Facing)
			_ = w.repo.SaveCharacterPosition(ctx, ch)
			locked, _ := w.repo.IsRouteLocked(ctx, ch.ID, ch.MapID)
			return FieldActionResult{SendMoveAck: true, Jumped: true, RouteLocked: locked}
		}
	case "unstuck":
		destMap, destX, destY := ch.RespawnMapID, ch.RespawnX, ch.RespawnY
		if _, ok := w.cat.World.Maps[destMap]; !ok || destMap == "" {
			destMap, destX, destY = "MAP_LITTLEROOT_TOWN", 10, 9
		}
		oldMap := ch.MapID
		sess.SetMovementFlags(false, false, running)
		ch.MapID, ch.X, ch.Y, ch.Facing = destMap, destX, destY, "down"
		ch.Surfing, ch.Biking = false, false
		sess.SetPosition(ch.MapID, ch.X, ch.Y, ch.Facing)
		_ = w.repo.SaveCharacterPosition(ctx, ch)
		locked, _ := w.repo.IsRouteLocked(ctx, ch.ID, ch.MapID)
		return FieldActionResult{
			SendMoveAck: true, MapChanged: true, Warped: true, RouteLocked: locked, OldMapID: oldMap,
			Dialog: &DialogNotice{Speaker: "Asistencia", Text: "Te hemos llevado de vuelta a tu punto seguro más reciente."},
		}
	case "flash":
		if !w.HasFieldHM(ctx, ch.ID, "flash") {
			return FieldActionResult{Err: &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: "Necesitas un Pokémon con Destello o la MO05."}}
		}
		return FieldActionResult{
			Dialog: &DialogNotice{
				Speaker: "MO",
				Text:    "¡Un destello cegador iluminó toda la cueva!",
				FxKind:  "hm_flash",
				FxX:     ch.X,
				FxY:     ch.Y,
			},
		}
	}
	return FieldActionResult{}
}
