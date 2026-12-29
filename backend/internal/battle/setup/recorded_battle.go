// PBH Ref: src/recorded_battle.c, include/recorded_battle.h
// Grabación, validación con checksum (mathutil.CalcByteArraySum) y reproducción determinista de combates
// conectada a actor.ReplayActor sin globales mutables ni sprites/paletas GBA.
package setup

import (
	"encoding/binary"

	"github.com/F4nk1/pokemno/backend/internal/battle/actor"
	"github.com/F4nk1/pokemno/backend/internal/battle/state"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/mathutil"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
)

const (
	// BattlerRecordSize es la capacidad máxima en bytes por combatiente (PBH: BATTLER_RECORD_SIZE = 664).
	BattlerRecordSize = 664
	// MaxLinkPlayers es el número máximo de jugadores en combate multijugador (PBH: MAX_LINK_PLAYERS = 4).
	MaxLinkPlayers = 4
	// RecordModeNone indica grabación inactiva.
	RecordModeNone uint8 = 0
	// RecordModeRecording indica modo grabación activa (PBH: B_RECORD_MODE_RECORDING = 1).
	RecordModeRecording uint8 = 1
	// RecordModePlayback indica modo reproducción determinista (PBH: B_RECORD_MODE_PLAYBACK = 2).
	RecordModePlayback uint8 = 2
	// ActionMoveChange es el marcador especial de reordenamiento de movimientos en Gen 3 (PBH: ACTION_MOVE_CHANGE = 6).
	ActionMoveChange byte = 6
)

// RecordedActionType clasifica cada byte leído durante reproducción (PBH: enum RECORDED_* en include/recorded_battle.h:40-50).
type RecordedActionType uint8

const (
	RecordedByte RecordedActionType = iota
	RecordedActionTypeByte
	RecordedMoveSlot
	RecordedMoveTarget
	RecordedPartyIndex
	RecordedBattlePalaceAction
	RecordedItemID
	RecordedItemTarget
	RecordedItemMove
)

// RecordedPlayerInfo almacena la identidad de un jugador participante en un combate grabado
// (PBH: struct PlayerInfo en src/recorded_battle.c:24-31).
type RecordedPlayerInfo struct {
	TrainerID uint32
	Name      string
	Gender    constants.Gender
	Battler   uint16
	Language  constants.Language
}

// RecordedBattleSave replica struct RecordedBattleSave de include/recorded_battle.h:10-38
// para persistencia y reproducción determinista bit a bit.
type RecordedBattleSave struct {
	PlayerParty             [constants.PartySize]entity.Pokemon
	OpponentParty           [constants.PartySize]entity.Pokemon
	Players                 [MaxLinkPlayers]RecordedPlayerInfo
	RNGSeed                 rng.Sfc32State
	RNGSecondarySeed        rng.Sfc32State
	BattleFlags             constants.BattleType
	BattleEnvironment       constants.BattleEnvironments
	Difficulty              constants.DifficultyLevel
	OpponentA               constants.TrainerID
	OpponentB               constants.TrainerID
	PartnerID               constants.BattlePartnerID
	MultiplayerID           uint16
	LvlMode                 uint8
	FrontierFacility        uint8
	FrontierBrainSymbol     uint8
	BattleScene             bool
	TextSpeed               uint8
	AIScripts               [constants.MaxBattlersCount]uint64
	RecordMixFriendName     string
	RecordMixFriendClass    uint8
	ApprenticeID            uint8
	EasyChatSpeech          [constants.EasyChatBattleWordsCount]uint16
	RecordMixFriendLanguage constants.Language
	ApprenticeLanguage      constants.Language
	BattleRecord            [constants.MaxBattlersCount][BattlerRecordSize]byte
	Checksum                uint32
}

// ComputeChecksum calcula la suma determinista de bytes del payload del RecordedBattleSave
// mediante mathutil.CalcByteArraySum (PBH: CalcByteArraySum en src/recorded_battle.c:259, 270).
func (save *RecordedBattleSave) ComputeChecksum() uint32 {
	if save == nil {
		return 0
	}
	var buf []byte
	buf = appendPartyBytes(buf, &save.PlayerParty)
	buf = appendPartyBytes(buf, &save.OpponentParty)
	for i := range save.Players {
		p := &save.Players[i]
		buf = binary.LittleEndian.AppendUint32(buf, p.TrainerID)
		buf = append(buf, []byte(p.Name)...)
		buf = append(buf, 0, byte(p.Gender))
		buf = binary.LittleEndian.AppendUint16(buf, p.Battler)
		buf = append(buf, byte(p.Language))
	}
	buf = binary.LittleEndian.AppendUint32(buf, save.RNGSeed.A)
	buf = binary.LittleEndian.AppendUint32(buf, save.RNGSeed.B)
	buf = binary.LittleEndian.AppendUint32(buf, save.RNGSeed.C)
	buf = binary.LittleEndian.AppendUint32(buf, save.RNGSeed.Ctr)
	buf = binary.LittleEndian.AppendUint32(buf, save.RNGSecondarySeed.A)
	buf = binary.LittleEndian.AppendUint32(buf, save.RNGSecondarySeed.B)
	buf = binary.LittleEndian.AppendUint32(buf, save.RNGSecondarySeed.C)
	buf = binary.LittleEndian.AppendUint32(buf, save.RNGSecondarySeed.Ctr)
	buf = binary.LittleEndian.AppendUint32(buf, uint32(save.BattleFlags))
	buf = append(buf, byte(save.BattleEnvironment), byte(save.Difficulty))
	buf = binary.LittleEndian.AppendUint16(buf, uint16(save.OpponentA))
	buf = binary.LittleEndian.AppendUint16(buf, uint16(save.OpponentB))
	buf = binary.LittleEndian.AppendUint16(buf, uint16(save.PartnerID))
	buf = binary.LittleEndian.AppendUint16(buf, save.MultiplayerID)
	buf = append(buf, save.LvlMode, save.FrontierFacility, save.FrontierBrainSymbol, boolByte(save.BattleScene), save.TextSpeed)
	for i := range save.AIScripts {
		buf = binary.LittleEndian.AppendUint64(buf, save.AIScripts[i])
	}
	buf = append(buf, []byte(save.RecordMixFriendName)...)
	buf = append(buf, 0, save.RecordMixFriendClass, save.ApprenticeID, byte(save.RecordMixFriendLanguage), byte(save.ApprenticeLanguage))
	for i := range save.EasyChatSpeech {
		buf = binary.LittleEndian.AppendUint16(buf, save.EasyChatSpeech[i])
	}
	for b := range save.BattleRecord {
		buf = append(buf, save.BattleRecord[b][:]...)
	}
	return mathutil.CalcByteArraySum(buf)
}

func appendPartyBytes(buf []byte, party *[constants.PartySize]entity.Pokemon) []byte {
	for i := range party {
		mon := &party[i]
		buf = binary.LittleEndian.AppendUint32(buf, mon.Box.Personality)
		buf = binary.LittleEndian.AppendUint32(buf, mon.Box.OTID)
		buf = binary.LittleEndian.AppendUint16(buf, uint16(mon.Box.Species))
		buf = binary.LittleEndian.AppendUint16(buf, uint16(mon.Box.HeldItem))
		buf = binary.LittleEndian.AppendUint32(buf, mon.Box.Experience)
		buf = append(buf, mon.Box.PPBonuses, mon.Box.Friendship, mon.Box.AbilityNum, mon.Level)
		buf = binary.LittleEndian.AppendUint32(buf, uint32(mon.Status))
		buf = binary.LittleEndian.AppendUint16(buf, mon.HP)
		buf = binary.LittleEndian.AppendUint16(buf, mon.MaxHP)
		buf = binary.LittleEndian.AppendUint16(buf, mon.Attack)
		buf = binary.LittleEndian.AppendUint16(buf, mon.Defense)
		buf = binary.LittleEndian.AppendUint16(buf, mon.Speed)
		buf = binary.LittleEndian.AppendUint16(buf, mon.SpAttack)
		buf = binary.LittleEndian.AppendUint16(buf, mon.SpDefense)
		for m := range mon.Box.Moves {
			buf = binary.LittleEndian.AppendUint16(buf, uint16(mon.Box.Moves[m]))
			buf = append(buf, mon.Box.PP[m])
		}
		buf = append(buf, mon.Box.IVs[:]...)
		buf = append(buf, mon.Box.EVs[:]...)
		buf = append(buf, byte(mon.Box.TeraType), mon.Box.DynamaxLevel, boolByte(mon.Box.GigantamaxFactor))
	}
	return buf
}

func boolByte(b bool) byte {
	if b {
		return 1
	}
	return 0
}

// Seal calcula y almacena el checksum en save.Checksum.
func (save *RecordedBattleSave) Seal() {
	if save == nil {
		return
	}
	save.Checksum = save.ComputeChecksum()
}

// IsValid verifica battleFlags y checksum (PBH: IsRecordedBattleSaveValid en src/recorded_battle.c:252-263).
func (save *RecordedBattleSave) IsValid() bool {
	if save == nil {
		return false
	}
	if save.BattleFlags == 0 {
		return false
	}
	if save.BattleFlags&constants.BattleTypeRecordedInvalid != 0 {
		return false
	}
	return save.ComputeChecksum() == save.Checksum
}

// RecordedBattleSession encapsula toda la sesión de grabación o reproducción de un combate
// reemplazando los ~25 estáticos EWRAM de src/recorded_battle.c.
type RecordedBattleSession struct {
	Mode                    uint8
	IsPlaybackFinished      bool
	RNGSeed                 rng.Sfc32State
	RNGSecondarySeed        rng.Sfc32State
	PalaceRNGSeed           rng.Sfc32State
	BattleFlags             constants.BattleType
	BattleEnvironment       constants.BattleEnvironments
	Difficulty              constants.DifficultyLevel
	OpponentA               constants.TrainerID
	OpponentB               constants.TrainerID
	PartnerID               constants.BattlePartnerID
	MultiplayerID           uint8
	LvlMode                 uint8
	FrontierFacility        uint8
	FrontierBrainSymbol     uint8
	FrontierPassFlag        uint8
	BattleScene             bool
	TextSpeed               uint8
	BattleOutcome           constants.BattleOutcome
	AIScripts               [constants.MaxBattlersCount]uint64
	SavedPlayerParty        [constants.PartySize]entity.Pokemon
	SavedOpponentParty      [constants.PartySize]entity.Pokemon
	PlayerMonMoves          [constants.MaxBattlersCount / 2][constants.MaxMonMoves]constants.Move
	Players                 [MaxLinkPlayers]RecordedPlayerInfo
	RecordMixFriendName     string
	RecordMixFriendClass    uint8
	RecordMixFriendLanguage constants.Language
	ApprenticeID            uint8
	ApprenticeLanguage      constants.Language
	EasyChatSpeech          [constants.EasyChatBattleWordsCount]uint16
	Records                 [constants.MaxBattlersCount][BattlerRecordSize]byte
	RecordSizes             [constants.MaxBattlersCount]uint16
	PrevRecordSizes         [constants.MaxBattlersCount]uint16
	SavedRecordSizes        [constants.MaxBattlersCount]uint16
}

// Verificación en tiempo de compilación de que RecordedBattleSession implementa actor.ReplayByteReader.
var _ actor.ReplayByteReader = (*RecordedBattleSession)(nil)

// NewRecordedBattleSession crea una sesión de grabación/reproducción inicializada.
func NewRecordedBattleSession() *RecordedBattleSession {
	return &RecordedBattleSession{}
}

// Init inicializa la sesión en RecordModeRecording o RecordModePlayback
// (PBH: RecordedBattle_Init en src/recorded_battle.c:73-94).
func (rb *RecordedBattleSession) Init(mode uint8, s *state.BattleState) {
	rb.Mode = mode
	rb.IsPlaybackFinished = false
	for i := 0; i < int(constants.MaxBattlersCount); i++ {
		rb.RecordSizes[i] = 0
		rb.PrevRecordSizes[i] = 0
		rb.SavedRecordSizes[i] = 0
		if mode == RecordModeRecording {
			for j := 0; j < BattlerRecordSize; j++ {
				rb.Records[i][j] = 0xFF
			}
			if s != nil {
				rb.BattleFlags = s.BattleTypeFlags
				rb.BattleEnvironment = s.BattleEnvironment
				rb.Difficulty = s.Difficulty
				rb.OpponentA = s.Trainer.OpponentA
				rb.OpponentB = s.Trainer.OpponentB
				rb.PartnerID = s.PartnerID
				rb.AIScripts[i] = s.AIThinking.AIFlags[i]
			}
		}
	}
}

// SaveParties toma una instantánea de los equipos iniciales antes de iniciar el combate
// (PBH: RecordedBattle_SaveParties en src/recorded_battle.c:588-597).
func (rb *RecordedBattleSession) SaveParties(s *state.BattleState) {
	if s == nil {
		return
	}
	if s.PlayerParty != nil {
		rb.SavedPlayerParty = *s.PlayerParty
	}
	if s.EnemyParty != nil {
		rb.SavedOpponentParty = *s.EnemyParty
	}
}

// RestoreSavedParties restaura en s los equipos guardados previamente
// (PBH: RecordedBattle_RestoreSavedParties en src/recorded_battle.c:599-608).
func (rb *RecordedBattleSession) RestoreSavedParties(s *state.BattleState) {
	if s == nil {
		return
	}
	if s.PlayerParty != nil {
		*s.PlayerParty = rb.SavedPlayerParty
	}
	if s.EnemyParty != nil {
		*s.EnemyParty = rb.SavedOpponentParty
	}
}

// SetTrainerInfo captura o restaura la semilla RNG y la identidad de los jugadores
// (PBH: RecordedBattle_SetTrainerInfo en src/recorded_battle.c:96-152).
func (rb *RecordedBattleSession) SetTrainerInfo(s *state.BattleState, players []RecordedPlayerInfo) {
	if s == nil {
		return
	}
	switch rb.Mode {
	case RecordModeRecording:
		if s.RNG != nil {
			rb.RNGSeed = s.RNG.Main
			rb.RNGSecondarySeed = s.RNG.Secondary
		}
		if s.World != nil {
			rb.FrontierFacility = uint8(s.World.VarGet(constants.VarFrontierFacility))
		}
		if s.Frontier != nil {
			rb.FrontierBrainSymbol = s.Frontier.GetFrontierBrainSymbol()
		}
	case RecordModePlayback:
		if s.RNG != nil {
			s.RNG.Main = rb.RNGSeed
			s.RNG.Secondary = rb.RNGSecondarySeed
		}
	}

	for i := 0; i < len(players) && i < MaxLinkPlayers; i++ {
		rb.Players[i] = players[i]
	}
}

// SetBattlerAction registra un byte de decisión para battler si no está en modo reproducción
// (PBH: RecordedBattle_SetBattlerAction en src/recorded_battle.c:154-158).
func (rb *RecordedBattleSession) SetBattlerAction(battler constants.BattlerID, action byte) {
	if battler >= constants.MaxBattlersCount || rb.Mode == RecordModePlayback {
		return
	}
	pos := rb.RecordSizes[battler]
	if int(pos) < BattlerRecordSize {
		rb.Records[battler][pos] = action
		rb.RecordSizes[battler] = pos + 1
	}
}

// ClearBattlerAction retrocede bytesToClear bytes del búfer de battler marcándolos con 0xFF
// (PBH: RecordedBattle_ClearBattlerAction en src/recorded_battle.c:160-172).
func (rb *RecordedBattleSession) ClearBattlerAction(battler constants.BattlerID, bytesToClear uint8) {
	if battler >= constants.MaxBattlersCount {
		return
	}
	for i := uint8(0); i < bytesToClear; i++ {
		if rb.RecordSizes[battler] == 0 {
			break
		}
		rb.RecordSizes[battler]--
		rb.Records[battler][rb.RecordSizes[battler]] = 0xFF
	}
}

// GetBattlerAction lee el siguiente byte grabado para battler; devuelve (0xFF, false) al llegar al fin
// (PBH: RecordedBattle_GetBattlerAction en src/recorded_battle.c:174-192).
func (rb *RecordedBattleSession) GetBattlerAction(_ RecordedActionType, battler constants.BattlerID) (byte, bool) {
	if battler >= constants.MaxBattlersCount {
		return 0xFF, false
	}
	pos := rb.RecordSizes[battler]
	if int(pos) >= BattlerRecordSize || rb.Records[battler][pos] == 0xFF {
		rb.IsPlaybackFinished = true
		return 0xFF, false
	}
	b := rb.Records[battler][pos]
	rb.RecordSizes[battler] = pos + 1
	return b, true
}

// ReadBattlerAction implementa actor.ReplayByteReader delegando en GetBattlerAction.
func (rb *RecordedBattleSession) ReadBattlerAction(battler constants.BattlerID) (byte, bool) {
	return rb.GetBattlerAction(RecordedByte, battler)
}

// BufferNewBattlerData empaqueta en dst los bytes grabados nuevos desde la última sincronización
// (PBH: RecordedBattle_BufferNewBattlerData en src/recorded_battle.c:194-213).
func (rb *RecordedBattleSession) BufferNewBattlerData(dst []byte) int {
	idx := 0
	for i := 0; i < int(constants.MaxBattlersCount); i++ {
		diff := int(rb.RecordSizes[i]) - int(rb.PrevRecordSizes[i])
		if diff <= 0 {
			continue
		}
		if idx+2+diff > len(dst) {
			break
		}
		dst[idx] = byte(i)
		idx++
		dst[idx] = byte(diff)
		idx++
		for j := 0; j < diff; j++ {
			dst[idx] = rb.Records[i][int(rb.PrevRecordSizes[i])+j]
			idx++
		}
		rb.PrevRecordSizes[i] = rb.RecordSizes[i]
	}
	return idx
}

// RecordAllBattlerData desempaqueta acciones enviadas desde el maestro en combates link
// (PBH: RecordedBattle_RecordAllBattlerData en src/recorded_battle.c:215-240).
func (rb *RecordedBattleSession) RecordAllBattlerData(s *state.BattleState, src []byte) {
	if s == nil || len(src) < 3 {
		return
	}
	if s.BattleTypeFlags&constants.BattleTypeLink == 0 {
		return
	}
	if s.BattleTypeFlags&constants.BattleTypeIsMaster != 0 {
		return
	}
	size := int(src[0])
	idx := 2
	for size > 0 && idx+1 < len(src) {
		battler := constants.BattlerID(src[idx])
		idx++
		size--
		if size <= 0 || idx >= len(src) {
			break
		}
		numActions := int(src[idx])
		idx++
		size--
		for i := 0; i < numActions && size > 0 && idx < len(src); i++ {
			b := src[idx]
			idx++
			size--
			if battler < constants.MaxBattlersCount && int(rb.SavedRecordSizes[battler]) < BattlerRecordSize {
				rb.Records[battler][rb.SavedRecordSizes[battler]] = b
				rb.SavedRecordSizes[battler]++
			}
		}
	}
}

// BuildSaveData construye un RecordedBattleSave sellado con checksum desde la sesión grabada
// (PBH: MoveRecordedBattleToSaveData en src/recorded_battle.c:278-430).
func (rb *RecordedBattleSession) BuildSaveData() RecordedBattleSave {
	var save RecordedBattleSave
	save.PlayerParty = rb.SavedPlayerParty
	save.OpponentParty = rb.SavedOpponentParty
	save.Players = rb.Players
	save.AIScripts = rb.AIScripts
	save.RNGSeed = rb.RNGSeed
	save.RNGSecondarySeed = rb.RNGSecondarySeed
	save.BattleEnvironment = rb.BattleEnvironment
	save.Difficulty = rb.Difficulty

	if rb.BattleFlags&constants.BattleTypeLink != 0 {
		save.BattleFlags = (rb.BattleFlags &^ (constants.BattleTypeLink | constants.BattleTypeLinkInBattle)) | constants.BattleTypeRecordedLink
		if rb.BattleFlags&constants.BattleTypeIsMaster != 0 {
			save.BattleFlags |= constants.BattleTypeRecordedIsMaster
		} else if rb.BattleFlags&constants.BattleTypeMulti != 0 {
			switch rb.Players[0].Battler {
			case 0, 2:
				if int(rb.MultiplayerID) < MaxLinkPlayers && (rb.Players[rb.MultiplayerID].Battler&1) == 0 {
					save.BattleFlags |= constants.BattleTypeRecordedIsMaster
				}
			case 1, 3:
				if int(rb.MultiplayerID) < MaxLinkPlayers && (rb.Players[rb.MultiplayerID].Battler&1) != 0 {
					save.BattleFlags |= constants.BattleTypeRecordedIsMaster
				}
			}
		}
	} else {
		save.BattleFlags = rb.BattleFlags
	}

	save.OpponentA = rb.OpponentA
	save.OpponentB = rb.OpponentB
	save.PartnerID = rb.PartnerID
	save.MultiplayerID = uint16(rb.MultiplayerID)
	save.LvlMode = rb.LvlMode
	save.FrontierFacility = rb.FrontierFacility
	save.FrontierBrainSymbol = rb.FrontierBrainSymbol
	save.BattleScene = rb.BattleScene
	save.TextSpeed = rb.TextSpeed
	save.RecordMixFriendName = rb.RecordMixFriendName
	save.RecordMixFriendClass = rb.RecordMixFriendClass
	save.RecordMixFriendLanguage = rb.RecordMixFriendLanguage
	save.ApprenticeID = rb.ApprenticeID
	save.ApprenticeLanguage = rb.ApprenticeLanguage
	save.EasyChatSpeech = rb.EasyChatSpeech
	save.BattleRecord = rb.Records

	save.Seal()
	return save
}

// SetPartiesFromRecordedSave copia los equipos del save al BattleState destino
// (PBH: SetPartiesFromRecordedSave en src/recorded_battle.c:481-492).
func SetPartiesFromRecordedSave(s *state.BattleState, src *RecordedBattleSave) {
	if s == nil || src == nil {
		return
	}
	if s.PlayerParty != nil {
		*s.PlayerParty = src.PlayerParty
	}
	if s.EnemyParty != nil {
		*s.EnemyParty = src.OpponentParty
	}
}

// SetVariablesForRecordedBattle carga todas las variables y búferes de src en rb y s para reproducción
// (PBH: SetVariablesForRecordedBattle en src/recorded_battle.c:494-547).
func (rb *RecordedBattleSession) SetVariablesForRecordedBattle(s *state.BattleState, src *RecordedBattleSave) {
	if src == nil {
		return
	}
	rb.Mode = RecordModePlayback
	rb.IsPlaybackFinished = false
	for i := range rb.RecordSizes {
		rb.RecordSizes[i] = 0
		rb.PrevRecordSizes[i] = 0
		rb.SavedRecordSizes[i] = 0
	}
	rb.Players = src.Players
	rb.AIScripts = src.AIScripts
	rb.RNGSeed = src.RNGSeed
	rb.RNGSecondarySeed = src.RNGSecondarySeed
	rb.BattleFlags = src.BattleFlags | constants.BattleTypeRecorded
	rb.BattleEnvironment = src.BattleEnvironment
	rb.Difficulty = src.Difficulty
	rb.OpponentA = src.OpponentA
	rb.OpponentB = src.OpponentB
	rb.PartnerID = src.PartnerID
	rb.MultiplayerID = uint8(src.MultiplayerID)
	rb.LvlMode = src.LvlMode
	rb.FrontierFacility = src.FrontierFacility
	rb.FrontierBrainSymbol = src.FrontierBrainSymbol
	rb.BattleScene = src.BattleScene
	rb.TextSpeed = src.TextSpeed
	rb.RecordMixFriendName = src.RecordMixFriendName
	rb.RecordMixFriendClass = src.RecordMixFriendClass
	rb.RecordMixFriendLanguage = src.RecordMixFriendLanguage
	rb.ApprenticeID = src.ApprenticeID
	rb.ApprenticeLanguage = src.ApprenticeLanguage
	rb.EasyChatSpeech = src.EasyChatSpeech
	rb.Records = src.BattleRecord

	if s != nil {
		SetPartiesFromRecordedSave(s, src)
		s.BattleTypeFlags = rb.BattleFlags
		s.BattleEnvironment = rb.BattleEnvironment
		s.Difficulty = rb.Difficulty
		s.Trainer.OpponentA = rb.OpponentA
		s.Trainer.OpponentB = rb.OpponentB
		s.PartnerID = rb.PartnerID
		if s.RNG != nil {
			s.RNG.Main = rb.RNGSeed
			s.RNG.Secondary = rb.RNGSecondarySeed
		}
	}
}

// PlayRecordedBattle valida save y construye una BattleSession lista para reproducir el combate
// determinísticamente mediante actor.ReplayActor (PBH: PlayRecordedBattle en src/recorded_battle.c:549-567).
func PlayRecordedBattle(save *RecordedBattleSave, opts SessionOptions) (*BattleSession, *RecordedBattleSession, bool) {
	if save == nil || !save.IsValid() {
		return nil, nil, false
	}

	var playerParty, enemyParty [constants.PartySize]entity.Pokemon
	opts.PlayerParty = &playerParty
	opts.EnemyParty = &enemyParty
	opts.RNG = &rng.RNG{
		Main:      save.RNGSeed,
		Secondary: save.RNGSecondarySeed,
	}

	session := NewBattleSession(opts)
	rb := NewRecordedBattleSession()
	rb.SetVariablesForRecordedBattle(session.State, save)

	// PBH (src/battle_controllers.c:265-315):
	// - En combates locales/Frontier grabados, el bando del jugador usa ReplayActor y el oponente sigue usando AIActor
	//   (la IA es 100% determinista sobre RNGSeed + AIScripts).
	// - En combates Link grabados (BATTLE_TYPE_RECORDED_LINK), todos los jugadores remotos usan ReplayActor.
	replayActor := actor.NewReplayActor(rb)
	isRecordedLink := session.State.BattleTypeFlags&constants.BattleTypeRecordedLink != 0
	isIngamePartner := session.State.BattleTypeFlags&constants.BattleTypeIngamePartner != 0
	session.State.Actors[0] = replayActor
	if isRecordedLink {
		session.State.Actors[1] = replayActor
		session.State.Actors[2] = replayActor
		session.State.Actors[3] = replayActor
	} else {
		session.State.Actors[1] = actor.NewAIActor(session.AI, false)
		if isIngamePartner {
			session.State.Actors[2] = actor.NewAIActor(session.AI, true)
		} else {
			session.State.Actors[2] = replayActor
		}
		session.State.Actors[3] = actor.NewAIActor(session.AI, false)
	}
	session.InitBattlers()
	// Restaurar semilla exacta tras InitBattlers y AI scripts originales del combate grabado
	session.State.RNG.Main = save.RNGSeed
	session.State.RNG.Secondary = save.RNGSecondarySeed
	session.State.AIThinking.AIFlags = save.AIScripts
	session.Engine.StartBattle()

	return session, rb, true
}

// SaveBattleOutcome guarda el resultado final del combate en la sesión grabada (PBH: RecordedBattle_SaveBattleOutcome).
func (rb *RecordedBattleSession) SaveBattleOutcome(outcome constants.BattleOutcome) {
	rb.BattleOutcome = outcome
}

// SetPlaybackFinished marca la reproducción como finalizada (PBH: RecordedBattle_SetPlaybackFinished).
func (rb *RecordedBattleSession) SetPlaybackFinished() {
	rb.IsPlaybackFinished = true
}

// CanStopPlayback devuelve true mientras la reproducción siga en curso (PBH: RecordedBattle_CanStopPlayback).
func (rb *RecordedBattleSession) CanStopPlayback() bool {
	return !rb.IsPlaybackFinished
}

// CopyBattlerMoves guarda el orden actual de movimientos del jugador para detectar intercambios Gen 3
// (PBH: RecordedBattle_CopyBattlerMoves en src/recorded_battle.c:650-663).
func (rb *RecordedBattleSession) CopyBattlerMoves(s *state.BattleState, battler constants.BattlerID) {
	if s == nil || !s.IsOnPlayerSide(battler) {
		return
	}
	if s.BattleTypeFlags&(constants.BattleTypeLink|constants.BattleTypeRecordedLink) != 0 {
		return
	}
	if rb.Mode == RecordModePlayback {
		return
	}
	slot := int(battler) / 2
	if slot < len(rb.PlayerMonMoves) {
		rb.PlayerMonMoves[slot] = s.BattleMons[battler].Moves
	}
}

// CheckMovesetChanges registra o reproduce intercambios de ranura de movimientos en Gen 3
// (PBH: RecordedBattle_CheckMovesetChanges en src/recorded_battle.c:669-773).
func (rb *RecordedBattleSession) CheckMovesetChanges(s *state.BattleState, mode uint8) {
	if s == nil || s.BattleTypeFlags&(constants.BattleTypeLink|constants.BattleTypeRecordedLink) != 0 {
		return
	}
	for battler := constants.BattlerID(0); uint8(battler) < s.BattlersCount; battler++ {
		if !s.IsOnPlayerSide(battler) {
			continue
		}
		slot := int(battler) / 2
		if mode == RecordModeRecording {
			changed := false
			for j := 0; j < constants.MaxMonMoves; j++ {
				if s.BattleMons[battler].Moves[j] != rb.PlayerMonMoves[slot][j] {
					changed = true
					break
				}
			}
			if changed {
				rb.SetBattlerAction(battler, ActionMoveChange)
				for j := 0; j < constants.MaxMonMoves; j++ {
					for k := 0; k < constants.MaxMonMoves; k++ {
						if s.BattleMons[battler].Moves[j] == rb.PlayerMonMoves[slot][k] {
							rb.SetBattlerAction(battler, byte(k))
							break
						}
					}
				}
			}
		} else if mode == RecordModePlayback {
			pos := rb.RecordSizes[battler]
			if int(pos) < BattlerRecordSize && rb.Records[battler][pos] == ActionMoveChange {
				rb.GetBattlerAction(RecordedByte, battler)
				bm := &s.BattleMons[battler]
				var oldPPBonuses [constants.MaxMonMoves]uint8
				var moveSlots [constants.MaxMonMoves]uint8
				var newMoves [constants.MaxMonMoves]constants.Move
				var newPP [constants.MaxMonMoves]uint8
				var newPPBonuses [constants.MaxMonMoves]uint8
				var mimicked [constants.MaxMonMoves]uint8

				for j := 0; j < constants.MaxMonMoves; j++ {
					oldPPBonuses[j] = (bm.PPBonuses >> (uint(j) * 2)) & 3
				}
				for j := 0; j < constants.MaxMonMoves; j++ {
					ms, _ := rb.GetBattlerAction(RecordedByte, battler)
					if ms >= constants.MaxMonMoves {
						ms = uint8(j)
					}
					moveSlots[j] = ms
					newMoves[j] = bm.Moves[ms]
					newPP[j] = bm.PP[ms]
					newPPBonuses[j] = oldPPBonuses[ms]
					mimicked[j] = (bm.Volatiles.MimickedMoves >> uint(j)) & 1
				}
				bm.Moves = newMoves
				bm.PP = newPP
				bm.PPBonuses = 0
				bm.Volatiles.MimickedMoves = 0
				for j := 0; j < constants.MaxMonMoves; j++ {
					bm.PPBonuses |= newPPBonuses[j] << (uint(j) * 2)
					bm.Volatiles.MimickedMoves |= mimicked[j] << uint(j)
				}
				if !bm.Volatiles.Transformed {
					if mon := s.GetBattlerMon(battler); mon != nil {
						var monOldBonuses [constants.MaxMonMoves]uint8
						for j := 0; j < constants.MaxMonMoves; j++ {
							monOldBonuses[j] = (mon.Box.PPBonuses >> (uint(j) * 2)) & 3
						}
						var monMoves [constants.MaxMonMoves]constants.Move
						var monPP [constants.MaxMonMoves]uint8
						var monNewBonuses uint8
						for j := 0; j < constants.MaxMonMoves; j++ {
							ms := moveSlots[j]
							monMoves[j] = mon.Box.Moves[ms]
							monPP[j] = mon.Box.PP[ms]
							monNewBonuses |= monOldBonuses[ms] << (uint(j) * 2)
						}
						mon.Box.Moves = monMoves
						mon.Box.PP = monPP
						mon.Box.PPBonuses = monNewBonuses
					}
				}
				s.ChosenMoveByBattler[battler] = s.GetBattlerChosenMove(battler)
			}
		}
	}
}

// =========================================================================
// RecordingActor: decorador de state.Actor para grabar sesiones en vivo
// =========================================================================

// RecordingActor envuelve cualquier state.Actor y escribe sus decisiones listas en RecordedBattleSession
// usando el mismo formato de bytes que actor.ReplayActor decodifica en reproducción.
type RecordingActor struct {
	Inner  state.Actor
	Record *RecordedBattleSession
}

var _ state.Actor = (*RecordingActor)(nil)

// NewRecordingActor crea un decorador que graba todas las decisiones emitidas por inner.
func NewRecordingActor(inner state.Actor, record *RecordedBattleSession) *RecordingActor {
	return &RecordingActor{Inner: inner, Record: record}
}

func (ra *RecordingActor) IsAI() bool {
	if ra.Inner == nil {
		return false
	}
	return ra.Inner.IsAI()
}

func (ra *RecordingActor) ChooseAction(s *state.BattleState, battler constants.BattlerID) state.ActionDecision {
	d := ra.Inner.ChooseAction(s, battler)
	if d.Ready && ra.Record != nil {
		ra.Record.SetBattlerAction(battler, byte(d.Action))
	}
	return d
}

func (ra *RecordingActor) ChooseMove(s *state.BattleState, battler constants.BattlerID) state.MoveDecision {
	d := ra.Inner.ChooseMove(s, battler)
	if d.Ready && !d.Canceled && ra.Record != nil {
		slotByte := d.MoveSlot & 0x03
		if d.ActivateGimmick {
			slotByte |= 0x80
		}
		ra.Record.SetBattlerAction(battler, slotByte)
		ra.Record.SetBattlerAction(battler, byte(d.Target))
	}
	return d
}

func (ra *RecordingActor) ChooseItem(s *state.BattleState, battler constants.BattlerID) state.ItemDecision {
	d := ra.Inner.ChooseItem(s, battler)
	if d.Ready && !d.Canceled && ra.Record != nil {
		ra.Record.SetBattlerAction(battler, byte(d.ItemID&0xFF))
		ra.Record.SetBattlerAction(battler, byte(d.ItemID>>8))
		ra.Record.SetBattlerAction(battler, d.PartyIndex)
	}
	return d
}

func (ra *RecordingActor) ChoosePokemon(s *state.BattleState, battler constants.BattlerID, caseID, slotID uint8) state.SwitchDecision {
	d := ra.Inner.ChoosePokemon(s, battler, caseID, slotID)
	if d.Ready && !d.Canceled && ra.Record != nil {
		ra.Record.SetBattlerAction(battler, d.PartyIndex)
	}
	return d
}

func (ra *RecordingActor) ChooseYesNo(s *state.BattleState, battler constants.BattlerID) state.YesNoDecision {
	d := ra.Inner.ChooseYesNo(s, battler)
	if d.Ready && ra.Record != nil {
		ra.Record.SetBattlerAction(battler, boolByte(d.Yes))
	}
	return d
}

func (ra *RecordingActor) OnSwitchIn(s *state.BattleState, battler constants.BattlerID, partyIndex uint16) {
	if ra.Inner != nil {
		ra.Inner.OnSwitchIn(s, battler, partyIndex)
	}
}

func (ra *RecordingActor) OnExpUpdate(s *state.BattleState, battler constants.BattlerID, partyIndex uint8, expDelta uint32) state.ExpUpdateResult {
	if ra.Inner == nil {
		return state.ExpUpdateResult{}
	}
	return ra.Inner.OnExpUpdate(s, battler, partyIndex, expDelta)
}

func (ra *RecordingActor) OnEndBattle(s *state.BattleState, battler constants.BattlerID, outcome constants.BattleOutcome) {
	if ra.Inner != nil {
		ra.Inner.OnEndBattle(s, battler, outcome)
	}
}
