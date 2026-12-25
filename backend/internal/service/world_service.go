package service

import (
	"context"
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"time"

	"github.com/F4nk1/pokemno/backend/internal/common"
	"github.com/F4nk1/pokemno/backend/internal/gamedata"
	"github.com/F4nk1/pokemno/backend/internal/model"
	"github.com/F4nk1/pokemno/backend/internal/tracer"
	"github.com/F4nk1/pokemno/backend/internal/world"
)

const (
	MinWalkStep           = 155 * time.Millisecond
	MinRunStep            = 80 * time.Millisecond
	MinBikeStep           = 48 * time.Millisecond
	PositionFlushInterval = 2500 * time.Millisecond
)

// ServiceError carries an application error code and user-facing Spanish message.
type ServiceError struct {
	Code    int
	Message string
}

func (e *ServiceError) Error() string { return e.Message }

// DialogNotice represents a dialog/FX prompt returned by a domain service.
type DialogNotice struct {
	Speaker string
	Text    string
	FxKind  string
	FxX     int
	FxY     int
	NpcID   string
}

// FerryOffer represents an interactive ferry boarding prompt.
type FerryOffer struct {
	NpcID       string
	CaptainName string
	DestMapID   string
	DestName    string
	Vessel      string
}

// FeedNotice represents a room-wide feed announcement.
type FeedNotice struct {
	RoomID      string
	CharacterID string
	Kind        string
	Message     string
}

// MoveStepResult captures all outcomes of processing a player's movement step.
type MoveStepResult struct {
	Accepted         bool
	Warped           bool
	MapChanged       bool
	Jumped           bool
	RouteLocked      bool
	OldMapID         string
	InventoryUpdated bool
	Dialog           *DialogNotice
	StoryEvent       *gamedata.StoryEventSpec
	SpottedTrainer   *gamedata.MapNPC
	WildKind         string // "" | "land" | "water"
}

// MapTransferResult captures the outcome of a ferry or Fly map transition.
type MapTransferResult struct {
	OldMapID    string
	Transferred bool
	Dialog      *DialogNotice
	Err         *ServiceError
}

// FieldActionResult captures the outcome of bike, fish, surf, or unstuck actions.
type FieldActionResult struct {
	SendMoveAck     bool
	MapChanged      bool
	Warped          bool
	Jumped          bool
	RouteLocked     bool
	OldMapID        string
	Dialog          *DialogNotice
	SpecialWildKind string
	Err             *ServiceError
}

// WorldService encapsulates overworld movement, collision/warp validation, ferry, Fly, field actions, and NPC interaction.
type WorldService struct {
	repo    Service
	cat     *gamedata.Catalog
	battles BattleRegistry
}

func NewWorldService(repo Service, cat *gamedata.Catalog, battles BattleRegistry) *WorldService {
	return &WorldService{repo: repo, cat: cat, battles: battles}
}

func (w *WorldService) CollectedFlags(ctx context.Context, charID string) map[string]bool {
	raw, _ := w.repo.ListFlags(ctx, charID)
	out := make(map[string]bool, len(raw))
	for k, v := range raw {
		if v > 0 {
			out[k] = true
		}
	}
	return out
}

func (w *WorldService) HiddenItemFlags(ctx context.Context, charID string) []string {
	raw, _ := w.repo.ListFlags(ctx, charID)
	out := make([]string, 0, len(raw))
	for k, v := range raw {
		if v > 0 && !strings.HasPrefix(k, "trainer:") {
			out = append(out, k)
		}
	}
	return out
}

// HiddenItemFlagsForMap returns all non-trainer active flags plus FlagKeys of any NPCs on mapID
// currently hidden for this player by StoryCondition (ShowIf) or StaticEncounter.DefeatedFlag.
func (w *WorldService) HiddenItemFlagsForMap(ctx context.Context, charID, mapID string) []string {
	return w.HiddenItemFlagsForSession(ctx, charID, mapID, nil)
}

// HiddenItemFlagsForSession extends HiddenItemFlagsForMap with ephemeral gym puzzle visual flags
// (Dewford light level, Mauville electric barriers/switches, Sootopolis cracked ice/stairs).
func (w *WorldService) HiddenItemFlagsForSession(ctx context.Context, charID, mapID string, gymState *world.GymSessionState) []string {
	raw, _ := w.repo.ListFlags(ctx, charID)
	seen := make(map[string]bool, len(raw)+16)
	out := make([]string, 0, len(raw)+16)
	add := func(k string) {
		if k != "" && !seen[k] {
			seen[k] = true
			out = append(out, k)
		}
	}
	for k, v := range raw {
		if v > 0 && !strings.HasPrefix(k, "trainer:") {
			add(k)
		}
	}
	for _, gf := range world.GymVisualFlags(mapID, raw, gymState) {
		add(gf)
	}
	md, ok := w.cat.Maps[mapID]
	if !ok {
		return out
	}
	needBadges := false
	needItems := false
	for i := range md.NPCs {
		n := &md.NPCs[i]
		if n.ShowIf != nil {
			if n.ShowIf.MinBadges > 0 {
				needBadges = true
			}
			if len(n.ShowIf.RequireItems) > 0 {
				needItems = true
			}
		}
	}
	badgeCount := 0
	if needBadges {
		badges, _ := w.repo.ListBadges(ctx, charID)
		badgeCount = len(badges)
	}
	itemCache := map[string]bool{}
	hasItem := func(itemID string) bool {
		if !needItems {
			return false
		}
		if v, ok := itemCache[itemID]; ok {
			return v
		}
		has, _ := w.repo.HasItem(ctx, charID, itemID)
		itemCache[itemID] = has
		return has
	}
	for i := range md.NPCs {
		n := &md.NPCs[i]
		if n.FlagKey == "" {
			continue
		}
		if gamedata.IsNPCVisible(n, raw, badgeCount, hasItem) {
			continue
		}
		// Keep undefeated static encounters with MissingItemText interactable/rendered only if needed;
		// once defeated, DefeatedFlag is already in `raw` and hides them immediately.
		if n.StaticEncounter != nil && n.StaticEncounter.MissingItemText != "" && raw[n.StaticEncounter.DefeatedFlag] <= 0 {
			continue
		}
		add(n.FlagKey)
	}
	return out
}

func (w *WorldService) VisitedMaps(ctx context.Context, charID string) []string {
	raw, _ := w.repo.ListFlags(ctx, charID)
	out := []string{"MAP_LITTLEROOT_TOWN"}
	seen := map[string]bool{"MAP_LITTLEROOT_TOWN": true}
	for k, v := range raw {
		if v > 0 && strings.HasPrefix(k, "visited:") {
			mid := strings.TrimPrefix(k, "visited:")
			if !seen[mid] {
				seen[mid] = true
				out = append(out, mid)
			}
		}
	}
	return out
}

func (w *WorldService) collectedFlagsFor(ctx context.Context, sess PlayerSession, charID string) map[string]bool {
	if cached, ok := sess.CachedFlags(); ok {
		return cached
	}
	flags := w.CollectedFlags(ctx, charID)
	sess.SetCachedFlags(flags)
	return flags
}

func (w *WorldService) routeLockedFor(ctx context.Context, sess PlayerSession, charID, mapID string) bool {
	zone := w.cat.EncounterZone(mapID)
	if locked, ok := sess.CachedRouteLock(zone); ok {
		return locked
	}
	locked, err := w.repo.IsRouteLocked(ctx, charID, mapID)
	if err != nil {
		tracer.Errorf(ctx, "IsRouteLocked failed (char=%s map=%s): %v", charID, mapID, err)
		return false
	}
	sess.SetCachedRouteLock(zone, locked)
	return locked
}

// FlushPosition persists pending in-memory character coordinates when dirty (e.g. disconnect or battle start).
func (w *WorldService) FlushPosition(ctx context.Context, sess PlayerSession, ch *model.Character) {
	if sess == nil || ch == nil {
		return
	}
	dirty, _ := sess.PositionDirty()
	if !dirty {
		return
	}
	if err := w.repo.SaveCharacterPosition(ctx, ch); err != nil {
		tracer.Errorf(ctx, "FlushPosition failed (char=%s map=%s): %v", ch.ID, ch.MapID, err)
		return
	}
	sess.MarkPositionSaved(time.Now())
}

func (w *WorldService) ProcessMoveStep(
	ctx context.Context,
	sess PlayerSession,
	ch *model.Character,
	dx, dy int,
	facing string,
	running bool,
	now time.Time,
	rng *rand.Rand,
) MoveStepResult {
	// 1. Evaluate rate-limit & battle lock BEFORE touching PostgreSQL.
	surfing, biking, _ := sess.MovementFlags()
	minDelay := MinWalkStep
	if biking {
		minDelay = MinBikeStep
	} else if running || surfing {
		minDelay = MinRunStep
	}
	lastStepAt, _ := sess.StepTiming()
	if !lastStepAt.IsZero() && now.Sub(lastStepAt) < minDelay {
		locked, _ := sess.CachedRouteLock(w.cat.EncounterZone(ch.MapID))
		return MoveStepResult{RouteLocked: locked}
	}
	if w.battles.InAnyBattle(ch.ID) {
		locked, _ := sess.CachedRouteLock(w.cat.EncounterZone(ch.MapID))
		return MoveStepResult{RouteLocked: locked}
	}

	locked := w.routeLockedFor(ctx, sess, ch.ID, ch.MapID)
	ch.Facing = facing
	oldMap := ch.MapID
	collectedFlags := w.collectedFlagsFor(ctx, sess, ch.ID)

	badgeCount := 0
	var hasItem func(string) bool
	if warp := w.cat.WarpAt(ch.MapID, ch.X+dx, ch.Y+dy); warp != nil {
		if w.cat.RequiredBadgesForMap(warp.DestMap) > 0 || (warp.Gate != nil && warp.Gate.MinBadges > 0) {
			badges, _ := w.repo.ListBadges(ctx, ch.ID)
			badgeCount = len(badges)
		}
		if warp.Gate != nil && len(warp.Gate.RequireItems) > 0 {
			hasItem = func(itemID string) bool {
				has, _ := w.repo.HasItem(ctx, ch.ID, itemID)
				return has
			}
		}
	}

	res := world.ResolveStep(w.cat, world.StepInput{
		MapID: ch.MapID, X: ch.X, Y: ch.Y, DX: dx, DY: dy, Facing: facing,
		Surfing: surfing, Biking: biking, BadgeCount: badgeCount, CollectedFlags: collectedFlags,
		HasItem: hasItem, GymState: sess.GymState(),
	})
	if res.RequiredBadges > 0 {
		return MoveStepResult{
			RouteLocked: locked,
			Dialog: &DialogNotice{
				Speaker: "Liga Pokémon",
				Text:    fmt.Sprintf("Necesitas las %d medallas de Hoenn para desafiar al Alto Mando (tienes %d).", res.RequiredBadges, badgeCount),
			},
		}
	}
	if res.LockedMessage != "" {
		return MoveStepResult{
			RouteLocked: locked,
			Dialog: &DialogNotice{
				Speaker: "Gimnasio",
				Text:    res.LockedMessage,
			},
		}
	}

	ch.MapID, ch.X, ch.Y, ch.Facing = res.MapID, res.X, res.Y, res.Facing
	ch.Surfing, ch.Biking = res.Surfing, res.Biking
	sess.SetPosition(res.MapID, res.X, res.Y, res.Facing)
	nextRunning := running && res.Accepted && !res.Surfing && !res.Biking
	sess.SetMovementFlags(res.Surfing, res.Biking, nextRunning)

	if res.Accepted {
		sess.RecordStep(now)
		sess.MarkPositionDirty()
		_, lastSavedAt := sess.PositionDirty()
		if res.MapChanged || lastSavedAt.IsZero() || now.Sub(lastSavedAt) >= PositionFlushInterval {
			if err := w.repo.SaveCharacterPosition(ctx, ch); err != nil {
				tracer.Errorf(ctx, "SaveCharacterPosition failed (char=%s map=%s): %v", ch.ID, ch.MapID, err)
			} else {
				sess.MarkPositionSaved(now)
			}
		}
		if res.MapChanged {
			if md, ok := w.cat.Maps[ch.MapID]; ok && md.FlySpot != nil {
				if !collectedFlags["visited:"+ch.MapID] {
					if err := w.repo.SetFlag(ctx, ch.ID, "visited:"+ch.MapID, 1); err != nil {
						tracer.Errorf(ctx, "SetFlag(visited:%s) failed (char=%s): %v", ch.MapID, ch.ID, err)
					} else {
						sess.InvalidateFlagsCache()
					}
				}
			}
			locked = w.routeLockedFor(ctx, sess, ch.ID, ch.MapID)
		}
	}

	out := MoveStepResult{
		Accepted:    res.Accepted,
		Warped:      res.Warped,
		MapChanged:  res.MapChanged,
		Jumped:      res.Jumped,
		RouteLocked: locked,
		OldMapID:    oldMap,
	}
	if res.GymDialog != "" {
		out.Dialog = &DialogNotice{Speaker: "Gimnasio", Text: res.GymDialog}
	}
	if res.Accepted && ch.RepelSteps > 0 {
		ch.RepelSteps--
		if ch.RepelSteps <= 0 {
			ch.RepelSteps = 0
			ch.RepelItemID = nil
			if err := w.repo.SaveCharacterRepel(ctx, ch); err != nil {
				tracer.Errorf(ctx, "SaveCharacterRepel(expired) failed (char=%s): %v", ch.ID, err)
			}
			out.Dialog = &DialogNotice{Speaker: "Repelente", Text: "¡Se ha acabado el efecto del repelente!"}
		} else if res.MapChanged || ch.RepelSteps%10 == 0 {
			if err := w.repo.SaveCharacterRepel(ctx, ch); err != nil {
				tracer.Errorf(ctx, "SaveCharacterRepel(tick) failed (char=%s): %v", ch.ID, err)
			}
		}
	}
	if !res.Accepted || res.MapChanged || !ch.HasStarter {
		return out
	}

	if md, ok := w.cat.Maps[ch.MapID]; ok && len(md.Triggers) > 0 {
		var flags map[string]int
		badgeCount := -1
		hasItem := func(itemID string) bool {
			has, _ := w.repo.HasItem(ctx, ch.ID, itemID)
			return has
		}
		for i := range md.Triggers {
			trig := md.Triggers[i]
			if !trig.ContainsTile(ch.X, ch.Y) {
				continue
			}
			ev, exists := w.cat.StoryEvents[trig.EventID]
			if !exists {
				continue
			}
			if flags == nil {
				flags, _ = w.repo.ListFlags(ctx, ch.ID)
			}
			if ev.Condition.MinBadges > 0 && badgeCount < 0 {
				badges, _ := w.repo.ListBadges(ctx, ch.ID)
				badgeCount = len(badges)
			}
			bc := max(0, badgeCount)
			if !gamedata.EvalStoryCondition(&ev.Condition, flags, bc, hasItem) {
				continue
			}
			if ev.TrainerID == "" {
				dialogAfter, granted := CompleteStoryEvent(ctx, w.repo, w.cat, sess, ch, &ev, rng)
				if granted {
					out.InventoryUpdated = true
					txt := dialogAfter
					if txt == "" {
						txt = ev.DialogBefore
					}
					if txt == "" {
						txt = "¡Evento de historia completado!"
					}
					out.Dialog = &DialogNotice{Speaker: "Historia", Text: txt}
				}
				return out
			}
			evCopy := ev
			out.StoryEvent = &evCopy
			if ev.DialogBefore != "" {
				out.Dialog = &DialogNotice{Speaker: "Historia", Text: ev.DialogBefore}
			}
			return out
		}
	}

	if spotted := world.FindSpottingTrainer(w.cat, ch.MapID, ch.X, ch.Y, collectedFlags); spotted != nil {
		out.SpottedTrainer = spotted
		return out
	}

	if res.Surfing && w.cat.IsSurfWater(ch.MapID, ch.X, ch.Y) {
		if rng.Intn(100) < 8 {
			out.WildKind = "water"
		}
		return out
	}
	wm := w.cat.World.Maps[ch.MapID]
	if wm.HasWild && w.cat.IsTallGrass(ch.MapID, ch.X, ch.Y) {
		chancePct := wm.EncounterRate
		if chancePct <= 0 {
			chancePct = 15
		}
		chancePct = max(6, min(22, (chancePct*4)/5))
		if rng.Intn(100) < chancePct {
			out.WildKind = "land"
		}
	}
	return out
}

func (w *WorldService) ConfirmFerry(ctx context.Context, sess PlayerSession, ch *model.Character, npcID string) MapTransferResult {
	if w.battles.InAnyBattle(ch.ID) {
		return MapTransferResult{}
	}
	md, ok := w.cat.Maps[ch.MapID]
	if !ok {
		return MapTransferResult{}
	}
	var target *gamedata.MapNPC
	for i := range md.NPCs {
		n := &md.NPCs[i]
		if n.Action == "ferry" && n.ID == npcID {
			dx, dy := ch.X-n.X, ch.Y-n.Y
			if dx < 0 {
				dx = -dx
			}
			if dy < 0 {
				dy = -dy
			}
			if dx+dy <= 3 {
				target = n
				break
			}
		}
	}
	if target == nil {
		return MapTransferResult{Err: &ServiceError{Code: common.CONFLICT_ERROR, Message: "Acércate al marinero para embarcar."}}
	}
	parts := strings.Split(target.Dialog, ":")
	if len(parts) < 3 {
		return MapTransferResult{}
	}
	destID := parts[0]
	tx, _ := strconv.Atoi(parts[1])
	ty, _ := strconv.Atoi(parts[2])
	dest, ok := w.cat.World.Maps[destID]
	if !ok {
		return MapTransferResult{}
	}
	destName := dest.Name
	if len(parts) >= 5 && parts[4] != "" {
		destName = parts[4]
	}
	oldMap := ch.MapID
	_, _, running := sess.MovementFlags()
	sess.SetMovementFlags(false, false, running)
	ch.MapID = destID
	ch.X = max(0, min(dest.Width-1, tx))
	ch.Y = max(0, min(dest.Height-1, ty))
	ch.Facing = "down"
	ch.Surfing, ch.Biking = false, false
	sess.SetPosition(ch.MapID, ch.X, ch.Y, ch.Facing)
	if gs := sess.GymState(); gs != nil && oldMap != ch.MapID {
		gs.Reset(ch.MapID)
	}
	if err := w.repo.SaveCharacterPosition(ctx, ch); err != nil {
		tracer.Errorf(ctx, "SaveCharacterPosition(ferry) failed (char=%s map=%s): %v", ch.ID, ch.MapID, err)
	} else {
		sess.MarkPositionSaved(time.Now())
	}
	if destMD, exists := w.cat.Maps[destID]; exists && destMD.FlySpot != nil {
		if err := w.repo.SetFlag(ctx, ch.ID, "visited:"+destID, 1); err != nil {
			tracer.Errorf(ctx, "SetFlag(visited:%s) failed (char=%s): %v", destID, ch.ID, err)
		} else {
			sess.InvalidateFlagsCache()
		}
	}
	return MapTransferResult{
		OldMapID:    oldMap,
		Transferred: true,
		Dialog: &DialogNotice{
			Speaker: target.Name,
			Text:    fmt.Sprintf("¡Hemos llegado a %s! ¡Disfruta tu aventura en tierra firme!", destName),
		},
	}
}

func (w *WorldService) FlyToMap(ctx context.Context, sess PlayerSession, ch *model.Character, destMapID string) MapTransferResult {
	if w.battles.InAnyBattle(ch.ID) {
		return MapTransferResult{Err: &ServiceError{Code: common.CONFLICT_ERROR, Message: "No puedes usar Vuelo durante un combate."}}
	}
	if src, ok := w.cat.Maps[ch.MapID]; ok && src.IsInterior {
		return MapTransferResult{Err: &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: "Sal al exterior para usar Vuelo."}}
	}
	if !w.HasFieldHM(ctx, ch.ID, "fly") {
		return MapTransferResult{Err: &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: "Necesitas un Pokémon con Vuelo o la MO02."}}
	}
	destMD, ok := w.cat.Maps[destMapID]
	if !ok || destMD.FlySpot == nil {
		return MapTransferResult{Err: &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: "Destino de Vuelo no válido."}}
	}
	if destMapID != "MAP_LITTLEROOT_TOWN" {
		visited, _ := w.repo.HasFlag(ctx, ch.ID, "visited:"+destMapID)
		if !visited {
			return MapTransferResult{Err: &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: "Aún no has visitado " + destMD.Name + "."}}
		}
	}
	oldMap := ch.MapID
	_, _, running := sess.MovementFlags()
	sess.SetMovementFlags(false, false, running)
	ch.MapID, ch.X, ch.Y, ch.Facing = destMD.MapID, destMD.FlySpot.X, destMD.FlySpot.Y, "down"
	ch.Surfing, ch.Biking = false, false
	sess.SetPosition(ch.MapID, ch.X, ch.Y, ch.Facing)
	if gs := sess.GymState(); gs != nil && oldMap != ch.MapID {
		gs.Reset(ch.MapID)
	}
	if err := w.repo.SaveCharacterPosition(ctx, ch); err != nil {
		tracer.Errorf(ctx, "SaveCharacterPosition(fly) failed (char=%s map=%s): %v", ch.ID, ch.MapID, err)
	} else {
		sess.MarkPositionSaved(time.Now())
	}
	return MapTransferResult{OldMapID: oldMap, Transferred: true}
}
