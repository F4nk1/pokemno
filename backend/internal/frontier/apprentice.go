// PBH Ref: include/apprentice.h, src/apprentice.c, src/battle_tower.c (CalcApprenticeChecksum / ValidateApprenticesChecksums),
//
//	src/pokemon.c (CreateApprenticeMon)
//
// Sistema completo de Aprendices de la Torre Batalla: 16 aprendices (CatalogSnapshot.Apprentices),
// ciclo diario de preguntas (nivel, 3 pares de especies, hasta 5 movimientos, hasta 3 objetos,
// líder y frase de victoria), guardado/rotación de 4 aprendices históricos, checksums y creación
// de sus Pokémon (CreateApprenticeMon).
// Nota de portado: se descartan los menús/ventanas de texto GBA de src/apprentice.c.
// --- cuidado revisar por ser implementacion de IA
package frontier

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
)

// El primer aprendiz del jugador siempre pertenece a estos 8 IDs (PBH: sInitialApprenticeIds).
var initialApprenticeIDs = [8]uint8{0, 1, 2, 3, 6, 7, 8, 9}

// Posibilidades de preguntas tras las 3 iniciales de especie (PBH: sQuestionPossibilities).
var apprenticeQuestionPossibilities = [constants.MaxApprenticeQuestions]constants.ApprenticeQuestionID{
	constants.QuestionIDWhatItem,
	constants.QuestionIDWhatItem,
	constants.QuestionIDWhatItem,
	constants.QuestionIDWhichMove,
	constants.QuestionIDWhichMove,
	constants.QuestionIDWhichMove,
	constants.QuestionIDWhichMove,
	constants.QuestionIDWhichMove,
	constants.QuestionIDWhichFirst,
	constants.QuestionIDWinSpeech,
}

// ResetApprenticeStruct limpia un registro de aprendiz (PBH: ResetApprenticeStruct en src/apprentice.c:146-154).
func ResetApprenticeStruct(a *Apprentice) {
	if a == nil {
		return
	}
	for i := range a.SpeechWon {
		a.SpeechWon[i] = constants.ECEmptyWord
	}
	a.PlayerName = ""
	a.ID = constants.NumApprentices
}

// ResetAllApprenticeData reinicia los 4 aprendices guardados y el aprendiz actual del jugador
// (PBH: ResetAllApprenticeData en src/apprentice.c:156-176).
func (m *FrontierManager) ResetAllApprenticeData() {
	if m == nil || m.State == nil {
		return
	}
	m.State.PlayerApprentice.SaveID = 0
	for i := 0; i < constants.ApprenticeCount; i++ {
		a := &m.State.Apprentices[i]
		*a = Apprentice{}
		ResetApprenticeStruct(a)
		a.Language = constants.LanguageSpanish
	}
	m.ResetPlayerApprentice()
}

// ResetPlayerApprentice prepara un nuevo aprendiz activo en el vestíbulo de la Torre
// (PBH: Script_ResetPlayerApprentice en src/apprentice.c:697-720).
func (m *FrontierManager) ResetPlayerApprentice() {
	if m == nil || m.State == nil {
		return
	}
	m.setRandomApprenticeID()
	pa := &m.State.PlayerApprentice
	pa.LvlMode = 0
	pa.QuestionsAnswered = 0
	pa.LeadMonID = 0
	pa.Party = 0
	pa.SpeciesIDs = [constants.MultiPartySize]uint8{}
	pa.Questions = [constants.ApprenticeMaxQuestions]ApprenticeQuestion{}
}

func (m *FrontierManager) setRandomApprenticeID() {
	if m.State.Apprentices[0].Number == 0 {
		for guard := 0; guard < 1000; guard++ {
			id := initialApprenticeIDs[int(m.rng().Random())%len(initialApprenticeIDs)]
			if id != m.State.Apprentices[0].ID {
				m.State.PlayerApprentice.ID = id
				return
			}
		}
		m.State.PlayerApprentice.ID = initialApprenticeIDs[0]
		return
	}
	for guard := 0; guard < 1000; guard++ {
		id := uint8(m.rng().Random() % constants.NumApprentices)
		if id != m.State.Apprentices[0].ID {
			m.State.PlayerApprentice.ID = id
			return
		}
	}
}

// CallApprenticeFunction despacha todas las subfunciones APPRENTICE_FUNC_*
// (PBH: CallApprenticeFunction en src/apprentice.c:692-695).
func (m *FrontierManager) CallApprenticeFunction(fn constants.ApprenticeFunc) {
	if m == nil || m.State == nil {
		return
	}
	ws := m.ws()
	var arg5, arg6 uint16
	if ws != nil {
		arg5 = ws.SpecialVar0x8005
		arg6 = ws.SpecialVar0x8006
	}
	pa := &m.State.PlayerApprentice

	switch fn {
	case constants.ApprenticeFuncGaveLvlMode:
		if ws != nil {
			ws.SpecialVarResult = boolToU16(pa.LvlMode != 0)
		}
	case constants.ApprenticeFuncSetLvlMode:
		pa.LvlMode = uint8(arg5)
	case constants.ApprenticeFuncSetID:
		m.setRandomApprenticeID()
	case constants.ApprenticeFuncShuffleSpecies:
		m.ShuffleApprenticeSpecies()
	case constants.ApprenticeFuncRandomizeQuestions:
		m.SetRandomApprenticeQuestionData()
	case constants.ApprenticeFuncAnsweredQuestion:
		pa.QuestionsAnswered++
	case constants.ApprenticeFuncIsFinalQuestion:
		if ws != nil {
			ws.SpecialVarResult = boolToU16(m.IsApprenticeFinalQuestion())
		}
	case constants.ApprenticeFuncMenu, constants.ApprenticeFuncPrintMsg, constants.ApprenticeFuncOpenBag:
		// UI de diálogo/menú/mochila GBA delegada al cliente.
	case constants.ApprenticeFuncReset:
		m.ResetPlayerApprentice()
	case constants.ApprenticeFuncCheckGone:
		if ws != nil {
			ws.SpecialVar0x8004 = 1
		}
	case constants.ApprenticeFuncGetQuestion:
		if ws != nil {
			ws.SpecialVarResult = uint16(m.GetCurrentApprenticeQuestion())
		}
	case constants.ApprenticeFuncGetNumPartyMons:
		if ws != nil {
			ws.SpecialVarResult = uint16(pa.QuestionsAnswered)
		}
	case constants.ApprenticeFuncSetPartyMon:
		if arg5 != 0 && arg6 < constants.MultiPartySize {
			pa.Party |= 1 << arg6
		}
	case constants.ApprenticeFuncInitQuestionData:
		m.InitApprenticeQuestionData(constants.ApprenticeQuestion(arg5))
	case constants.ApprenticeFuncFreeQuestionData:
		m.State.ApprenticeRuntime = nil
	case constants.ApprenticeFuncBufferString:
		m.bufferApprenticeString(constants.ApprenticeBuff(arg6))
	case constants.ApprenticeFuncSetMove:
		if pa.QuestionsAnswered >= constants.NumWhichMonQuestions {
			idx := int(pa.QuestionsAnswered) - constants.NumWhichMonQuestions
			if idx < constants.ApprenticeMaxQuestions {
				pa.Questions[idx].SuggestedChange = arg5 != 0
			}
		}
	case constants.ApprenticeFuncSetLeadMon:
		pa.LeadMonID = uint8(arg5)
	case constants.ApprenticeFuncTrySetHeldItem:
		ok := m.TrySetApprenticeHeldItem(constants.Item(arg5))
		if ws != nil {
			ws.SpecialVarResult = boolToU16(ok)
		}
	case constants.ApprenticeFuncSave:
		m.SaveApprentice()
	case constants.ApprenticeFuncSetGfxSaved:
		m.setApprenticeTrainerGfxID(m.State.Apprentices[0].ID)
	case constants.ApprenticeFuncSetGfx:
		m.setApprenticeTrainerGfxID(pa.ID)
	case constants.ApprenticeFuncShouldLeave:
		if ws != nil {
			ws.SpecialVar0x8004 = 1
		}
	case constants.ApprenticeFuncShiftSaved:
		m.ShiftSavedApprentices()
	}
}

// ShuffleApprenticeSpecies mezcla las 10 especies del aprendiz y guarda 3 pares empaquetados (4 bits c/u)
// (PBH: ShuffleApprenticeSpecies en src/apprentice.c:205-218).
func (m *FrontierManager) ShuffleApprenticeSpecies() {
	var species [constants.ApprenticeSpeciesCount]uint8
	for i := range species {
		species[i] = uint8(i)
	}
	for i := len(species) - 1; i > 0; i-- {
		j := int(m.rng().Random()) % (i + 1)
		species[i], species[j] = species[j], species[i]
	}
	for i := 0; i < constants.MultiPartySize; i++ {
		m.State.PlayerApprentice.SpeciesIDs[i] = ((species[i*2] & 0xF) << 4) | (species[i*2+1] & 0xF)
	}
}

// SetRandomApprenticeQuestionData baraja el orden de las 9 preguntas posteriores y precalcula movimientos alternativos
// (PBH: SetRandomQuestionData en src/apprentice.c:248-302).
func (m *FrontierManager) SetRandomApprenticeQuestionData() {
	pa := &m.State.PlayerApprentice
	partyOrder := [constants.MultiPartySize]uint8{0, 1, 2}
	for i := len(partyOrder) - 1; i > 0; i-- {
		j := int(m.rng().Random()) % (i + 1)
		partyOrder[i], partyOrder[j] = partyOrder[j], partyOrder[i]
	}

	questionOrder := apprenticeQuestionPossibilities
	for i := len(questionOrder) - 1; i > 0; i-- {
		j := int(m.rng().Random()) % (i + 1)
		questionOrder[i], questionOrder[j] = questionOrder[j], questionOrder[i]
	}

	var usedMoves [constants.MultiPartySize][constants.NumWhichMoveQuestions]constants.Move
	var usedSlots [constants.MultiPartySize][constants.NumWhichMoveQuestions]uint8
	for j := 0; j < constants.MultiPartySize; j++ {
		for k := 0; k < constants.NumWhichMoveQuestions; k++ {
			usedSlots[j][k] = constants.MaxMonMoves
		}
	}
	moveCounter := 0
	partySlot := 0

	for i := 0; i < constants.ApprenticeMaxQuestions; i++ {
		qID := questionOrder[i]
		pa.Questions[i].QuestionID = qID
		if qID == constants.QuestionIDWhichFirst {
			continue
		}
		var monID uint8
		if qID == constants.QuestionIDWhichMove {
			for guard := 0; guard < 1000; guard++ {
				monID = uint8(m.rng().Random() % constants.MultiPartySize)
				cnt := 0
				for k := 0; k < constants.NumWhichMoveQuestions; k++ {
					if usedMoves[monID][k] != constants.MoveNone {
						cnt++
					}
				}
				if cnt <= constants.MultiPartySize {
					break
				}
			}
		} else if qID == constants.QuestionIDWhatItem {
			if partySlot < constants.MultiPartySize {
				monID = partyOrder[partySlot]
				partySlot++
			}
		}
		pa.Questions[i].MonID = monID

		if qID == constants.QuestionIDWhichMove && moveCounter < constants.NumWhichMoveQuestions {
			var slot uint8
			for guard := 0; guard < 1000; guard++ {
				slot = uint8(m.rng().Random() % constants.MaxMonMoves)
				dup := false
				for j := 0; j < moveCounter+1 && j < constants.NumWhichMoveQuestions; j++ {
					if usedSlots[monID][j] == slot {
						dup = true
						break
					}
				}
				if !dup {
					break
				}
			}
			usedSlots[monID][moveCounter] = slot
			pa.Questions[i].MoveSlot = slot
			altMove := m.getApprenticeRandomAlternateMove(monID, &usedMoves, moveCounter)
			pa.Questions[i].Data = uint16(altMove)
			moveCounter++
		}
	}
}

func (m *FrontierManager) apprenticeSpeciesTableIndex(monID uint8) uint8 {
	if monID >= constants.MultiPartySize {
		return 0
	}
	pa := &m.State.PlayerApprentice
	bit := (pa.Party >> monID) & 1
	return (pa.SpeciesIDs[monID] >> (bit << 2)) & 0xF
}

func (m *FrontierManager) apprenticeSpeciesForMon(monID uint8) constants.SpeciesID {
	snap := m.snapshot()
	if snap == nil || int(m.State.PlayerApprentice.ID) >= len(snap.Apprentices) {
		return constants.SpeciesNone
	}
	idx := m.apprenticeSpeciesTableIndex(monID)
	ap := snap.Apprentices[m.State.PlayerApprentice.ID]
	if int(idx) >= len(ap.Species) {
		return constants.SpeciesNone
	}
	return ap.Species[idx]
}

func (m *FrontierManager) apprenticeLevelCap() uint8 {
	if constants.FrontierLevelMode(m.State.PlayerApprentice.LvlMode) == constants.ApprenticeLvlMode50 {
		return constants.FrontierMaxLevel50
	}
	return 60
}

func (m *FrontierManager) getLatestLearnedMoves(species constants.SpeciesID) [constants.MaxMonMoves]constants.Move {
	var out [constants.MaxMonMoves]constants.Move
	snap := m.snapshot()
	if snap == nil {
		return out
	}
	learnset := entity.GetSpeciesLevelUpLearnset(snap, species)
	level := m.apprenticeLevelCap()
	count := 0
	for count < len(learnset) && learnset[count].Level <= uint16(level) {
		count++
	}
	take := count
	if take > constants.MaxMonMoves {
		take = constants.MaxMonMoves
	}
	for j := 0; j < take; j++ {
		out[j] = learnset[(count-1)-j].Move
	}
	return out
}

func (m *FrontierManager) getApprenticeRandomAlternateMove(
	monID uint8,
	usedMoves *[constants.MultiPartySize][constants.NumWhichMoveQuestions]constants.Move,
	moveCounter int,
) constants.Move {
	snap := m.snapshot()
	if snap == nil {
		return constants.MoveTackle
	}
	species := m.apprenticeSpeciesForMon(monID)
	learnset := entity.GetSpeciesLevelUpLearnset(snap, species)
	teachable := entity.GetSpeciesTeachableLearnset(snap, species)
	level := m.apprenticeLevelCap()
	numLearnset := 0
	for numLearnset < len(learnset) && learnset[numLearnset].Level <= uint16(level) {
		numLearnset++
	}

	var chosen constants.Move
	needTMs := false
	for tries := 0; tries < 5; {
		if m.rng().Random()%2 == 0 || needTMs {
			// Buscar movimiento de MT/MO enseñable fuera de los últimos 4 por nivel.
			foundTM := false
			if len(teachable) > 0 {
				for guard := 0; guard < 500; guard++ {
					mv := teachable[int(m.rng().Random())%len(teachable)]
					if mv == constants.MoveNone {
						continue
					}
					start := 0
					if numLearnset > constants.MaxMonMoves {
						start = numLearnset - constants.MaxMonMoves
					}
					inLatest := false
					for j := start; j < numLearnset; j++ {
						if learnset[j].Move == mv {
							inLatest = true
							break
						}
					}
					if !inLatest {
						chosen = mv
						foundTM = true
						break
					}
				}
			}
			if !foundTM {
				break
			}
		} else {
			if numLearnset <= constants.MaxMonMoves {
				needTMs = true
				continue
			}
			foundLU := false
			for guard := 0; guard < 500; guard++ {
				idx := int(m.rng().Random()) % (numLearnset - constants.MaxMonMoves)
				mv := learnset[idx].Move
				inLatest := false
				for j := numLearnset - constants.MaxMonMoves; j < numLearnset; j++ {
					if learnset[j].Move == mv {
						inLatest = true
						break
					}
				}
				if !inLatest {
					chosen = mv
					foundLU = true
					break
				}
			}
			if !foundLU {
				needTMs = true
				continue
			}
		}

		dup := false
		for k := 0; k < constants.NumWhichMoveQuestions; k++ {
			if usedMoves[monID][k] == chosen {
				dup = true
				break
			}
		}
		if !dup {
			usedMoves[monID][moveCounter] = chosen
			if snap.IsValidApprenticeMove(chosen) {
				break
			}
			tries++
		}
	}
	return chosen
}

func (m *FrontierManager) getApprenticeDefaultMove(monID, speciesArrayID, moveSlot uint8) constants.Move {
	pa := &m.State.PlayerApprentice
	if pa.QuestionsAnswered < constants.NumWhichMonQuestions || moveSlot >= constants.MaxMonMoves {
		return constants.MoveNone
	}
	snap := m.snapshot()
	if snap == nil || int(pa.ID) >= len(snap.Apprentices) || int(speciesArrayID) >= len(snap.Apprentices[pa.ID].Species) {
		return constants.MoveNone
	}
	moves := m.getLatestLearnedMoves(snap.Apprentices[pa.ID].Species[speciesArrayID])
	curNum := int(pa.QuestionsAnswered) - constants.NumWhichMonQuestions
	for i := 0; i < constants.ApprenticeMaxQuestions && i < curNum; i++ {
		q := pa.Questions[i]
		if q.QuestionID == constants.QuestionIDWinSpeech {
			break
		}
		if q.QuestionID == constants.QuestionIDWhichMove && q.MonID == monID && q.SuggestedChange && q.MoveSlot < constants.MaxMonMoves {
			moves[q.MoveSlot] = constants.Move(q.Data)
		}
	}
	return moves[moveSlot]
}

// GetCurrentApprenticeQuestion devuelve el tipo APPRENTICE_QUESTION_* que toca preguntar hoy
// (PBH: ApprenticeGetQuestion en src/apprentice.c:892-921).
func (m *FrontierManager) GetCurrentApprenticeQuestion() constants.ApprenticeQuestion {
	pa := &m.State.PlayerApprentice
	if pa.QuestionsAnswered < constants.NumWhichMonQuestions {
		return constants.ApprenticeQuestionWhichMon
	}
	if int(pa.QuestionsAnswered) > constants.ApprenticeMaxQuestions+constants.NumWhichMonQuestions-1 {
		return constants.ApprenticeQuestionWinSpeech
	}
	idx := int(pa.QuestionsAnswered) - constants.NumWhichMonQuestions
	switch pa.Questions[idx].QuestionID {
	case constants.QuestionIDWhatItem:
		return constants.ApprenticeQuestionWhatItem
	case constants.QuestionIDWhichMove:
		return constants.ApprenticeQuestionWhichMove
	case constants.QuestionIDWhichFirst:
		return constants.ApprenticeQuestionWhichFirst
	default:
		return constants.ApprenticeQuestionWinSpeech
	}
}

// IsApprenticeFinalQuestion devuelve true si la pregunta actual es la de frase de victoria.
func (m *FrontierManager) IsApprenticeFinalQuestion() bool {
	pa := &m.State.PlayerApprentice
	idx := int(pa.QuestionsAnswered) - constants.NumWhichMonQuestions
	if idx < 0 {
		return false
	}
	if idx >= constants.ApprenticeMaxQuestions {
		return true
	}
	return pa.Questions[idx].QuestionID == constants.QuestionIDWinSpeech
}

// InitApprenticeQuestionData prepara ApprenticeRuntime para la pregunta actual
// (PBH: InitQuestionData en src/apprentice.c:947-995).
func (m *FrontierManager) InitApprenticeQuestionData(q constants.ApprenticeQuestion) {
	pa := &m.State.PlayerApprentice
	snap := m.snapshot()
	rt := &ApprenticeQuestionRuntime{}
	m.State.ApprenticeRuntime = rt
	if snap == nil || int(pa.ID) >= len(snap.Apprentices) {
		return
	}
	ap := snap.Apprentices[pa.ID]
	count := 0
	for i := 0; i < constants.ApprenticeMaxQuestions && pa.Questions[i].QuestionID != constants.QuestionIDWinSpeech; i++ {
		count++
	}

	switch q {
	case constants.ApprenticeQuestionWhichMon:
		if pa.QuestionsAnswered < constants.NumWhichMonQuestions {
			packed := pa.SpeciesIDs[pa.QuestionsAnswered]
			id1 := packed >> 4
			id2 := packed & 0xF
			if int(id1) < len(ap.Species) {
				rt.AltSpeciesID = ap.Species[id1]
			}
			if int(id2) < len(ap.Species) {
				rt.SpeciesID = ap.Species[id2]
			}
		}
	case constants.ApprenticeQuestionWhichMove:
		idx := int(pa.QuestionsAnswered) - constants.NumWhichMonQuestions
		if idx >= 0 && idx < count && pa.Questions[idx].QuestionID == constants.QuestionIDWhichMove {
			monID := pa.Questions[idx].MonID
			spIdx := m.apprenticeSpeciesTableIndex(monID)
			if int(spIdx) < len(ap.Species) {
				rt.SpeciesID = ap.Species[spIdx]
			}
			rt.MoveID1 = m.getApprenticeDefaultMove(monID, spIdx, pa.Questions[idx].MoveSlot)
			rt.MoveID2 = constants.Move(pa.Questions[idx].Data)
		}
	case constants.ApprenticeQuestionWhatItem:
		idx := int(pa.QuestionsAnswered) - constants.NumWhichMonQuestions
		if idx >= 0 && idx < count && pa.Questions[idx].QuestionID == constants.QuestionIDWhatItem {
			monID := pa.Questions[idx].MonID
			spIdx := m.apprenticeSpeciesTableIndex(monID)
			if int(spIdx) < len(ap.Species) {
				rt.SpeciesID = ap.Species[spIdx]
			}
		}
	}
}

func (m *FrontierManager) bufferApprenticeString(which constants.ApprenticeBuff) {
	pa := &m.State.PlayerApprentice
	switch which {
	case constants.ApprenticeBuffName:
		m.State.LastBufferedName1 = m.GetApprenticeNameInLanguage(pa.ID, constants.LanguageSpanish)
	case constants.ApprenticeBuffLevel:
		if constants.FrontierLevelMode(pa.LvlMode) == constants.ApprenticeLvlMode50 {
			m.State.LastBufferedName1 = "Lv. 50"
		} else {
			m.State.LastBufferedName1 = "Open Level"
		}
	}
}

// TrySetApprenticeHeldItem asigna un objeto sugerido si no fue sugerido previamente para otro Pokémon
// (PBH: TrySetApprenticeHeldItem en src/apprentice.c:1066-1102).
func (m *FrontierManager) TrySetApprenticeHeldItem(item constants.Item) bool {
	pa := &m.State.PlayerApprentice
	if pa.QuestionsAnswered < constants.NumWhichMonQuestions {
		return false
	}
	curIdx := int(pa.QuestionsAnswered) - constants.NumWhichMonQuestions
	if curIdx >= constants.ApprenticeMaxQuestions {
		return false
	}
	for i := 0; i < curIdx; i++ {
		if pa.Questions[i].QuestionID == constants.QuestionIDWinSpeech {
			break
		}
		if pa.Questions[i].QuestionID == constants.QuestionIDWhatItem &&
			pa.Questions[i].SuggestedChange &&
			constants.Item(pa.Questions[i].Data) == item {
			pa.Questions[curIdx].SuggestedChange = false
			pa.Questions[curIdx].Data = uint16(item)
			return false
		}
	}
	pa.Questions[curIdx].SuggestedChange = true
	pa.Questions[curIdx].Data = uint16(item)
	return true
}

// ShiftSavedApprentices desplaza Apprentices[0] a la primera ranura libre o reemplaza el aprendiz más antiguo del jugador
// (PBH: ShiftSavedApprentices en src/apprentice.c:1104-1137).
func (m *FrontierManager) ShiftSavedApprentices() {
	if m == nil || m.State == nil || m.State.Apprentices[0].PlayerName == "" {
		return
	}
	for i := 0; i < constants.ApprenticeCount-1; i++ {
		if m.State.Apprentices[i+1].PlayerName == "" {
			m.State.Apprentices[i+1] = m.State.Apprentices[0]
			return
		}
	}
	var playerTID [constants.TrainerIDLength]uint8
	if m.Profile != nil {
		tid := m.Profile.TrainerID()
		playerTID = [4]uint8{uint8(tid), uint8(tid >> 8), uint8(tid >> 16), uint8(tid >> 24)}
	}
	minNum := uint16(0xFFFF)
	bestIdx := -1
	for i := 1; i < constants.ApprenticeCount; i++ {
		if m.State.Apprentices[i].PlayerID == playerTID && uint16(m.State.Apprentices[i].Number) < minNum {
			minNum = uint16(m.State.Apprentices[i].Number)
			bestIdx = i
		}
	}
	if bestIdx > 0 {
		m.State.Apprentices[bestIdx] = m.State.Apprentices[0]
	}
}

// SaveApprentice compila el aprendiz actual en Apprentices[0] y calcula su checksum
// (PBH: SaveApprentice + SaveApprenticeParty en src/apprentice.c:455-503, 1140-1161).
func (m *FrontierManager) SaveApprentice() {
	if m == nil || m.State == nil {
		return
	}
	pa := &m.State.PlayerApprentice
	dst := &m.State.Apprentices[0]
	dst.ID = pa.ID
	dst.LvlMode = constants.FrontierLevelMode(pa.LvlMode)

	numQ := uint8(0)
	for numQ < constants.ApprenticeMaxQuestions && pa.Questions[numQ].QuestionID != constants.QuestionIDWinSpeech {
		numQ++
	}
	dst.NumQuestions = numQ
	if dst.Number < 255 {
		dst.Number++
	}

	// Construir equipo ordenado desde leadMonId.
	for i := range dst.Party {
		dst.Party[i] = ApprenticeMon{}
	}
	var mapped [constants.MultiPartySize]*ApprenticeMon
	j := pa.LeadMonID % constants.MultiPartySize
	for i := 0; i < constants.MultiPartySize; i++ {
		mapped[j] = &dst.Party[i]
		j = (j + 1) % constants.MultiPartySize
	}
	for i := 0; i < constants.MultiPartySize; i++ {
		sp := m.apprenticeSpeciesForMon(uint8(i))
		mapped[i].Species = sp
		mapped[i].Moves = m.getLatestLearnedMoves(sp)
	}
	for i := uint8(0); i < numQ; i++ {
		q := pa.Questions[i]
		if q.MonID >= constants.MultiPartySize || !q.SuggestedChange {
			continue
		}
		switch q.QuestionID {
		case constants.QuestionIDWhatItem:
			mapped[q.MonID].Item = constants.Item(q.Data)
		case constants.QuestionIDWhichMove:
			if q.MoveSlot < constants.MaxMonMoves {
				mapped[q.MonID].Moves[q.MoveSlot] = constants.Move(q.Data)
			}
		}
	}

	if m.Profile != nil {
		tid := m.Profile.TrainerID()
		dst.PlayerID = [4]uint8{uint8(tid), uint8(tid >> 8), uint8(tid >> 16), uint8(tid >> 24)}
		dst.PlayerName = m.Profile.Name
	}
	dst.Language = constants.LanguageSpanish
	CalcApprenticeChecksum(dst)
}

func (m *FrontierManager) setApprenticeTrainerGfxID(apprenticeID uint8) {
	snap := m.snapshot()
	ws := m.ws()
	if snap == nil || ws == nil || int(apprenticeID) >= len(snap.Apprentices) {
		return
	}
	cls := snap.Apprentices[apprenticeID].FacilityClass
	for i, c := range towerMaleFacilityClasses {
		if c == cls {
			ws.VarSet(constants.VarObjGFXID0, uint16(towerMaleTrainerGfxIDs[i]))
			return
		}
	}
	for i, c := range towerFemaleFacilityClasses {
		if c == cls {
			ws.VarSet(constants.VarObjGFXID0, uint16(towerFemaleTrainerGfxIDs[i]))
			return
		}
	}
}

// GetApprenticeNameInLanguage devuelve el nombre localizado del aprendiz (PBH: GetApprenticeNameInLanguage).
func (m *FrontierManager) GetApprenticeNameInLanguage(apprenticeID uint8, lang constants.Language) string {
	snap := m.snapshot()
	if snap == nil || int(apprenticeID) >= len(snap.Apprentices) {
		return ""
	}
	names := snap.Apprentices[apprenticeID].Names
	switch lang {
	case constants.LanguageJapanese:
		return names[0]
	case constants.LanguageEnglish:
		return names[1]
	case constants.LanguageFrench:
		return names[2]
	case constants.LanguageItalian:
		return names[3]
	case constants.LanguageGerman:
		return names[4]
	default:
		return names[5]
	}
}

// CalcApprenticeChecksum calcula el checksum determinista del aprendiz (PBH: CalcApprenticeChecksum en src/battle_tower.c:1894-1901).
func CalcApprenticeChecksum(a *Apprentice) uint32 {
	if a == nil {
		return 0
	}
	var sum uint32
	sum += uint32(a.ID) + uint32(a.LvlMode)<<8 + uint32(a.NumQuestions)<<16 + uint32(a.Number)<<24
	for _, mon := range a.Party {
		sum += uint32(mon.Species) + uint32(mon.Item)<<16
		for _, mv := range mon.Moves {
			sum += uint32(mv)
		}
	}
	for _, w := range a.SpeechWon {
		sum += uint32(w)
	}
	for _, b := range a.PlayerID {
		sum += uint32(b)
	}
	for i := 0; i < len(a.PlayerName); i++ {
		sum += uint32(a.PlayerName[i])
	}
	sum += uint32(a.Language)
	a.Checksum = sum
	return sum
}

// ValidateApprenticesChecksums verifica los 4 aprendices guardados y reinicia los corruptos
// (PBH: ValidateApprenticesChecksums en src/battle_tower.c:1912-1925).
func (m *FrontierManager) ValidateApprenticesChecksums() {
	if m == nil || m.State == nil {
		return
	}
	for i := 0; i < constants.ApprenticeCount; i++ {
		a := &m.State.Apprentices[i]
		if a.ID >= constants.NumApprentices && a.PlayerName == "" {
			continue
		}
		saved := a.Checksum
		expected := CalcApprenticeChecksum(a)
		if saved != expected {
			*a = Apprentice{}
			ResetApprenticeStruct(a)
		}
	}
}

// CreateApprenticeMon crea el Pokémon monIdx de un aprendiz con IVs 31 y EVs equitativos (510/6 = 85)
// (PBH: CreateApprenticeMon en src/pokemon.c:1639-1667).
func (m *FrontierManager) CreateApprenticeMon(dst *entity.Pokemon, src *Apprentice, monIdx uint8) {
	if m == nil || dst == nil || src == nil || monIdx >= constants.MultiPartySize {
		return
	}
	snap := m.snapshot()
	if snap == nil || int(src.ID) >= len(snap.Apprentices) {
		return
	}
	apData := snap.Apprentices[src.ID]
	otID := uint32(apData.OTID)
	monDef := src.Party[monIdx]
	personality := uint32((apData.OTID>>8)|((apData.OTID&0xFF)<<8)) + uint32(monDef.Species) + uint32(src.Number)

	lvlMode := constants.FrontierLvl50
	if src.LvlMode > 0 {
		lvlMode = src.LvlMode - 1
	}
	level := m.GetFrontierEnemyMonLevel(lvlMode)

	ctx := entity.CreateContext{BattleCfg: m.battleCfg()}
	entity.CreateMonWithIVs(m.rng(), snap, ctx, dst, monDef.Species, level, personality, entity.OTIDPreset(otID), constants.MaxPerStatIVs)
	dst.Box.HeldItem = monDef.Item
	for i := 0; i < constants.MaxMonMoves; i++ {
		entity.SetMonMoveSlot(dst, snap, monDef.Moves[i], uint8(i))
	}
	evAmount := uint8(constants.MaxTotalEVs / int(constants.NumStats))
	for s := constants.Stat(0); s < constants.NumStats; s++ {
		dst.Box.EVs[s] = evAmount
	}
	dst.Box.Language = src.Language
	dst.Box.OTName = m.GetApprenticeNameInLanguage(src.ID, src.Language)
	entity.CalculateMonStats(dst, snap, ctx.BattleCfg)
}
