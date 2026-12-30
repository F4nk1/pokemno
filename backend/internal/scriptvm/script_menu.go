// PBH Ref: src/script_menu.c, include/script_menu.h
// --- cuidado revisar por ser implementacion de IA
package scriptvm

import (
	"sort"

	"github.com/F4nk1/pokemno/backend/internal/constants"
)

// DynamicMultichoiceItem representa un elemento (texto + id) en un menú dinámico
// (PBH: struct ListMenuItem usado por dynmultipush/dynmultichoice).
type DynamicMultichoiceItem struct {
	Name string
	ID   uint16
}

// DynamicMultichoiceStack replica struct DynamicMultichoiceStack (PBH: MultichoiceDynamic_*).
type DynamicMultichoiceStack struct {
	Elements []DynamicMultichoiceItem
}

// Push apila un nuevo elemento (PBH: MultichoiceDynamic_PushElement).
func (s *DynamicMultichoiceStack) Push(item DynamicMultichoiceItem) {
	s.Elements = append(s.Elements, item)
}

// Pop extrae el elemento superior (PBH: MultichoiceDynamic_PopElement).
func (s *DynamicMultichoiceStack) Pop() (DynamicMultichoiceItem, bool) {
	if len(s.Elements) == 0 {
		return DynamicMultichoiceItem{}, false
	}
	last := s.Elements[len(s.Elements)-1]
	s.Elements = s.Elements[:len(s.Elements)-1]
	return last, true
}

// Peek consulta el elemento superior sin retirarlo (PBH: MultichoiceDynamic_PeekElement).
func (s *DynamicMultichoiceStack) Peek() (DynamicMultichoiceItem, bool) {
	if len(s.Elements) == 0 {
		return DynamicMultichoiceItem{}, false
	}
	return s.Elements[len(s.Elements)-1], true
}

// PeekAt consulta el elemento en index (PBH: MultichoiceDynamic_PeekElementAt).
func (s *DynamicMultichoiceStack) PeekAt(index int) (DynamicMultichoiceItem, bool) {
	if index < 0 || index >= len(s.Elements) {
		return DynamicMultichoiceItem{}, false
	}
	return s.Elements[index], true
}

// Size devuelve el número de elementos apilados (PBH: MultichoiceDynamic_StackSize).
func (s *DynamicMultichoiceStack) Size() int {
	return len(s.Elements)
}

// Empty devuelve true si la pila está vacía (PBH: MultichoiceDynamic_StackEmpty).
func (s *DynamicMultichoiceStack) Empty() bool {
	return len(s.Elements) == 0
}

// Clear vacía la pila (PBH: MultichoiceDynamic_DestroyStack).
func (s *DynamicMultichoiceStack) Clear() {
	s.Elements = nil
}

// ScriptMenuState mantiene el estado headless de menús dinámicos, S.S. Marea, ascensor y picbox.
type ScriptMenuState struct {
	DynStack                  DynamicMultichoiceStack
	LilycoveSSTidalSelections [constants.SSTidalSelectionCount]uint8
	ElevatorItems             []DynamicMultichoiceItem
	PicBoxOpen                bool
	PicBoxSpecies             constants.SpeciesID
}

// ScriptMenuYesNo abre un prompt Sí/No suspendiendo la VM (PBH: ScriptMenu_YesNo).
func (ctx *ScriptContext) ScriptMenuYesNo(left, top uint8) bool {
	if ctx.PendingPrompt != nil {
		return false
	}
	ctx.setResult(0xFF)
	ctx.PendingPrompt = &PendingPrompt{
		Reason: WaitYesNo,
		Choices: []DynamicMultichoiceItem{
			{Name: "NO", ID: 0},
			{Name: "YES", ID: 1},
		},
	}
	ctx.emit(ScriptOutputEvent{
		Kind:    EventYesNo,
		X:       int16(left),
		Y:       int16(top),
		Choices: ctx.PendingPrompt.Choices,
	})
	ctx.Pause(WaitYesNo)
	return true
}

// ScriptMenuMultichoice abre un menú multichoice del catálogo (PBH: ScriptMenu_Multichoice / WithDefault).
func (ctx *ScriptContext) ScriptMenuMultichoice(left, top uint8, multichoiceID constants.MultichoiceID, ignoreBPress bool, defaultChoice uint8) bool {
	if ctx.PendingPrompt != nil {
		return false
	}
	ctx.setResult(0xFF)
	choices := ctx.lookupMultichoiceChoices(multichoiceID)
	ctx.PendingPrompt = &PendingPrompt{
		Reason:        WaitMultichoice,
		IgnoreBPress:  ignoreBPress,
		DefaultChoice: uint16(defaultChoice),
		Choices:       choices,
		MultichoiceID: multichoiceID,
	}
	ctx.emit(ScriptOutputEvent{
		Kind:    EventMultichoice,
		ID:      uint16(multichoiceID),
		Aux:     uint16(defaultChoice),
		X:       int16(left),
		Y:       int16(top),
		Choices: choices,
	})
	ctx.Pause(WaitMultichoice)
	return true
}

// ScriptMenuMultichoiceGrid abre un menú multichoice en rejilla (PBH: ScriptMenu_MultichoiceGrid).
func (ctx *ScriptContext) ScriptMenuMultichoiceGrid(left, top uint8, multichoiceID constants.MultichoiceID, ignoreBPress bool, columns uint8) bool {
	if ctx.PendingPrompt != nil {
		return false
	}
	ctx.setResult(0xFF)
	choices := ctx.lookupMultichoiceChoices(multichoiceID)
	ctx.PendingPrompt = &PendingPrompt{
		Reason:        WaitMultichoice,
		IgnoreBPress:  ignoreBPress,
		Choices:       choices,
		IsGrid:        true,
		Columns:       columns,
		MultichoiceID: multichoiceID,
	}
	ctx.emit(ScriptOutputEvent{
		Kind:    EventMultichoice,
		ID:      uint16(multichoiceID),
		Aux:     uint16(columns),
		X:       int16(left),
		Y:       int16(top),
		Choices: choices,
	})
	ctx.Pause(WaitMultichoice)
	return true
}

// ScriptMenuMultichoiceDynamic abre un menú dinámico a partir de items (PBH: ScriptMenu_MultichoiceDynamic).
func (ctx *ScriptContext) ScriptMenuMultichoiceDynamic(
	left, top uint8,
	items []DynamicMultichoiceItem,
	ignoreBPress bool,
	shouldSort bool,
	initialRow uint16,
	callbackSet uint8,
) bool {
	if ctx.PendingPrompt != nil {
		return false
	}
	cloned := append([]DynamicMultichoiceItem(nil), items...)
	if shouldSort {
		sort.SliceStable(cloned, func(i, j int) bool {
			return cloned[i].Name < cloned[j].Name
		})
	}
	ctx.setResult(0xFF)
	ctx.PendingPrompt = &PendingPrompt{
		Reason:        WaitMultichoice,
		IgnoreBPress:  ignoreBPress,
		DefaultChoice: initialRow,
		Choices:       cloned,
	}
	ctx.emit(ScriptOutputEvent{
		Kind:    EventMultichoice,
		Aux:     initialRow,
		X:       int16(left),
		Y:       int16(top),
		Flags:   uint32(callbackSet),
		Choices: cloned,
	})
	ctx.Pause(WaitMultichoice)
	return true
}

func (ctx *ScriptContext) lookupMultichoiceChoices(id constants.MultichoiceID) []DynamicMultichoiceItem {
	if ctx.Env == nil || ctx.Env.Snapshot == nil {
		return nil
	}
	idx := 0
	for _, list := range ctx.Env.Snapshot.MultichoiceLists {
		if idx == int(id) {
			out := make([]DynamicMultichoiceItem, len(list.Options))
			for i, text := range list.Options {
				out[i] = DynamicMultichoiceItem{Name: text, ID: uint16(i)}
			}
			return out
		}
		idx++
	}
	return nil
}

// CreatePCMultichoice construye las opciones del menú de PC según el progreso del jugador
// (PBH: ScriptMenu_CreatePCMultichoice / CreatePCMultichoice).
func (ctx *ScriptContext) CreatePCMultichoice() bool {
	if ctx.Env == nil || ctx.Env.World == nil {
		return false
	}
	ws := ctx.Env.World
	storageLabel := "SOMEONE'S PC"
	if ws.FlagGet(constants.FlagSysPCLanette) {
		storageLabel = "LANETTE'S PC"
	}
	playerName := "PLAYER"
	if ctx.Env.Profile != nil && ctx.Env.Profile.PlayerName() != "" {
		playerName = ctx.Env.Profile.PlayerName()
	}
	items := []DynamicMultichoiceItem{
		{Name: storageLabel, ID: 0},
		{Name: playerName + "'S PC", ID: 1},
	}
	nextID := uint16(2)
	if ws.FlagGet(constants.FlagSysGameClear) {
		items = append(items, DynamicMultichoiceItem{Name: "HALL OF FAME", ID: nextID})
		nextID++
	}
	items = append(items, DynamicMultichoiceItem{Name: "LOG OFF", ID: nextID})
	return ctx.ScriptMenuMultichoiceDynamic(0, 0, items, false, false, 0, uint8(constants.DynMultichoiceCBNone))
}

// CreateLilycoveSSTidalMultichoice construye el menú de destinos del S.S. Marea desde Ciudad Calagua
// respetando los tickets de evento en la mochila y flags FLAG_ENABLE_SHIP_* / FLAG_SHOWN_*
// (PBH: ScriptMenu_CreateLilycoveSSTidalMultichoice / CreateLilycoveSSTidalMultichoice).
func (ctx *ScriptContext) CreateLilycoveSSTidalMultichoice() bool {
	if ctx.Env == nil || ctx.Env.World == nil {
		return false
	}
	ws := ctx.Env.World
	sel := &ctx.Env.Menus.LilycoveSSTidalSelections
	for i := range sel {
		sel[i] = 0xFF
	}

	count := 0
	addSel := func(s constants.SSTidalSelection) {
		if count < len(sel) {
			sel[count] = uint8(s)
			count++
		}
	}

	hasItem := func(it constants.Item) bool {
		return ctx.Env.Bag != nil && ctx.Env.Bag.CheckHasItem(it, 1, ctx.Env.BagCtx)
	}

	if ws.SpecialVar0x8004 == 0 {
		addSel(constants.SSTidalSelectionSlateport)
		if ws.FlagGet(constants.FlagMetScottOnSSTidal) {
			addSel(constants.SSTidalSelectionBattleFrontier)
		}
	}

	checkTicket := func(item constants.Item, enableFlag, shownFlag constants.FlagID, dest constants.SSTidalSelection) {
		if hasItem(item) && ws.FlagGet(enableFlag) {
			if ws.SpecialVar0x8004 == 0 {
				addSel(dest)
			} else if ws.SpecialVar0x8004 == 1 && !ws.FlagGet(shownFlag) {
				addSel(dest)
				ws.FlagSet(shownFlag)
			}
		}
	}

	checkTicket(constants.ItemEonTicket, constants.FlagEnableShipSouthernIsland, constants.FlagShownEonTicket, constants.SSTidalSelectionSouthernIsland)
	checkTicket(constants.ItemMysticTicket, constants.FlagEnableShipNavelRock, constants.FlagShownMysticTicket, constants.SSTidalSelectionNavelRock)
	checkTicket(constants.ItemAuroraTicket, constants.FlagEnableShipBirthIsland, constants.FlagShownAuroraTicket, constants.SSTidalSelectionBirthIsland)
	checkTicket(constants.ItemOldSeaMap, constants.FlagEnableShipFarawayIsland, constants.FlagShownOldSeaMap, constants.SSTidalSelectionFarawayIsland)

	addSel(constants.SSTidalSelectionExit)

	names := map[constants.SSTidalSelection]string{
		constants.SSTidalSelectionSlateport:      "SLATEPORT",
		constants.SSTidalSelectionBattleFrontier: "BATTLE FRONTIER",
		constants.SSTidalSelectionSouthernIsland: "SOUTHERN ISLAND",
		constants.SSTidalSelectionNavelRock:      "NAVEL ROCK",
		constants.SSTidalSelectionBirthIsland:    "BIRTH ISLAND",
		constants.SSTidalSelectionFarawayIsland:  "FARAWAY ISLAND",
		constants.SSTidalSelectionExit:           "EXIT",
	}
	items := make([]DynamicMultichoiceItem, count)
	for i := 0; i < count; i++ {
		s := constants.SSTidalSelection(sel[i])
		items[i] = DynamicMultichoiceItem{Name: names[s], ID: uint16(i)}
	}
	ok := ctx.ScriptMenuMultichoiceDynamic(0, 0, items, false, false, uint16(count-1), uint8(constants.DynMultichoiceCBNone))
	if ok && ctx.PendingPrompt != nil {
		ctx.PendingPrompt.IsLilycoveSS = true
	}
	return ok
}

// GetLilycoveSSTidalSelection traduce el índice elegido al SSTidalSelection real (PBH: GetLilycoveSSTidalSelection).
func (ctx *ScriptContext) GetLilycoveSSTidalSelection() {
	if ctx.Env == nil || ctx.Env.World == nil {
		return
	}
	res := ctx.Env.World.SpecialVarResult
	if res != uint16(constants.MultiBPressed) && int(res) < len(ctx.Env.Menus.LilycoveSSTidalSelections) {
		ctx.Env.World.SpecialVarResult = uint16(ctx.Env.Menus.LilycoveSSTidalSelections[res])
	}
}

// ShowPokemonPic muestra el cuadro de imagen de especie (PBH: ScriptMenu_ShowPokemonPic).
func (ctx *ScriptContext) ShowPokemonPic(species constants.SpeciesID, x, y uint8) bool {
	if ctx.Env == nil || ctx.Env.Menus.PicBoxOpen {
		return false
	}
	ctx.Env.Menus.PicBoxOpen = true
	ctx.Env.Menus.PicBoxSpecies = species
	ctx.emit(ScriptOutputEvent{
		Kind: EventShowMonPic,
		ID:   uint16(species),
		X:    int16(x),
		Y:    int16(y),
	})
	return true
}

// HidePokemonPic cierra el cuadro de imagen de especie (PBH: ScriptMenu_HidePokemonPic).
func (ctx *ScriptContext) HidePokemonPic() bool {
	if ctx.Env == nil || !ctx.Env.Menus.PicBoxOpen {
		return false
	}
	ctx.Env.Menus.PicBoxOpen = false
	ctx.Env.Menus.PicBoxSpecies = constants.SpeciesNone
	ctx.emit(ScriptOutputEvent{Kind: EventHideMonPic})
	return true
}

// CreateStartMenuForPokenavTutorial abre el menú Start forzado para el tutorial de PokéNav
// (PBH: ScriptMenu_CreateStartMenuForPokenavTutorial).
func (ctx *ScriptContext) CreateStartMenuForPokenavTutorial() bool {
	playerName := "PLAYER"
	if ctx.Env != nil && ctx.Env.Profile != nil && ctx.Env.Profile.PlayerName() != "" {
		playerName = ctx.Env.Profile.PlayerName()
	}
	items := []DynamicMultichoiceItem{
		{Name: "POKEDEX", ID: 0},
		{Name: "POKEMON", ID: 1},
		{Name: "BAG", ID: 2},
		{Name: "POKENAV", ID: 3},
		{Name: playerName, ID: 4},
		{Name: "SAVE", ID: 5},
		{Name: "OPTION", ID: 6},
		{Name: "EXIT", ID: 7},
	}
	return ctx.ScriptMenuMultichoiceDynamic(21, 0, items, false, false, 0, uint8(constants.DynMultichoiceCBNone))
}
