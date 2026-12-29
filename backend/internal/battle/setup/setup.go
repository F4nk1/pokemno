// PBH Ref: src/battle_setup.c, include/battle_setup.h, src/battle_main.c (inicialización de sesión de combate y equipos de entrenadores)
// Orquestación autoritativa del servidor para crear, configurar y finalizar combates
// conectando battle/state, battle/engine, battle/ai y battle/actor sin estado global mutable.
package setup

import (
	"github.com/F4nk1/pokemno/backend/internal/battle/actor"
	"github.com/F4nk1/pokemno/backend/internal/battle/ai"
	"github.com/F4nk1/pokemno/backend/internal/battle/engine"
	"github.com/F4nk1/pokemno/backend/internal/battle/state"
	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/economy/bag"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/model"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
)

// SessionOptions agrupa las dependencias inyectadas al instanciar una sesión de combate aislada.
type SessionOptions struct {
	RNG          *rng.RNG
	Snap         *catalog.CatalogSnapshot
	BattleCfg    config.BattleConfig
	AICfg        config.AIConfig
	ItemCfg      config.ItemConfig
	OverworldCfg config.OverworldConfig
	PlayerParty  *[constants.PartySize]entity.Pokemon
	EnemyParty   *[constants.PartySize]entity.Pokemon
	PlayerBag    *bag.Bag
	World        state.WorldPort
	Frontier     state.FrontierPort
	Save         state.SavePort
	Events       state.EventSink
	Difficulty   constants.DifficultyLevel
}

// BattleSession agrupa el estado autoritativo, el motor de batalla y el controlador de IA de un combate.
type BattleSession struct {
	State        *state.BattleState
	Engine       *engine.Engine
	AI           *ai.Controller
	OverworldCfg config.OverworldConfig
}

// NewBattleSession crea una sesión de combate autoritativa con todos los puertos conectados.
func NewBattleSession(opts SessionOptions) *BattleSession {
	r := opts.RNG
	if r == nil {
		r = rng.New(1)
	}
	playerParty := opts.PlayerParty
	if playerParty == nil {
		playerParty = &[constants.PartySize]entity.Pokemon{}
	}
	enemyParty := opts.EnemyParty
	if enemyParty == nil {
		enemyParty = &[constants.PartySize]entity.Pokemon{}
	}

	bs := state.NewBattleState(r, opts.Snap, opts.BattleCfg, opts.AICfg, opts.ItemCfg, playerParty, enemyParty)
	bs.PlayerBag = opts.PlayerBag
	bs.World = opts.World
	bs.Frontier = opts.Frontier
	bs.Save = opts.Save
	bs.Events = opts.Events
	bs.Difficulty = opts.Difficulty

	ctrl := ai.NewController()
	bs.AI = ctrl
	bs.BattleEnvironment = BattleSetupGetEnvironmentID(bs)

	eng := engine.NewEngine(bs)
	return &BattleSession{
		State:        bs,
		Engine:       eng,
		AI:           ctrl,
		OverworldCfg: opts.OverworldCfg,
	}
}

// InitBattlers inicializa los combatientes activos, posiciones, índices de equipo, BattleMons y memoria de IA
// replicando la preparación de inicio de combate de PBH (SetUpBattleVars + InitBtlControllers).
func (bs *BattleSession) InitBattlers() {
	s := bs.State
	if s.IsDoubleBattle() {
		s.BattlersCount = 4
		s.BattlerPositions[0] = constants.BPositionPlayerLeft
		s.BattlerPositions[1] = constants.BPositionOpponentLeft
		s.BattlerPositions[2] = constants.BPositionPlayerRight
		s.BattlerPositions[3] = constants.BPositionOpponentRight
	} else {
		s.BattlersCount = 2
		s.BattlerPositions[0] = constants.BPositionPlayerLeft
		s.BattlerPositions[1] = constants.BPositionOpponentLeft
	}

	for b := constants.BattlerID(0); b < constants.MaxBattlersCount; b++ {
		s.ChosenActionByBattler[b] = state.BActionNone
		s.ChosenMoveByBattler[b] = constants.MoveNone
	}
	s.AbsentBattlerFlags = 0
	var used [constants.NumBattleSides][constants.PartySize]bool

	for b := constants.BattlerID(0); uint8(b) < s.BattlersCount; b++ {
		side := s.GetBattlerSide(b)
		party := s.GetSideParty(side)
		first, last := s.GetSidePartyIndexes(b)
		chosen := uint16(constants.PartySize)
		if party != nil {
			for i := first; i < last && i < constants.PartySize; i++ {
				if !used[side][i] && actor.IsValidForBattle(&party[i]) {
					chosen = uint16(i)
					used[side][i] = true
					break
				}
			}
		}
		if chosen >= constants.PartySize {
			s.BattlerPartyIndexes[b] = constants.PartySize
			s.Struct.BattlerPartyIndexes[b] = constants.PartySize
			s.AbsentBattlerFlags |= 1 << b
			continue
		}
		s.BattlerPartyIndexes[b] = chosen
		s.Struct.BattlerPartyIndexes[b] = uint8(chosen)
		s.CopyPartyMonToBattleData(b, chosen)
		s.Struct.PartyState[side][chosen].SentOut = true
		s.Struct.BattlerState[b].IsFirstTurn = 2
	}

	s.ResetSentPokesToOpponentValue()
	if s.AI != nil {
		s.AI.SetupItems(s)
		s.AI.SetupFlags(s)
		s.AI.InitPartyStruct(s)
	}
}

// ConfigureWildBattle configura e inicia un combate salvaje individual (PBH: BattleSetup_StartWildBattle).
func (bs *BattleSession) ConfigureWildBattle(playerActor state.Actor) {
	s := bs.State
	s.BattleTypeFlags = 0
	if playerActor == nil {
		playerActor = actor.NewPlayerActor()
	}
	s.Actors[0] = playerActor
	if ai.IsWildMonSmart(s) {
		s.Actors[1] = actor.NewAIActor(bs.AI, false)
	} else {
		s.Actors[1] = actor.NewWildActor()
	}
	if s.World != nil {
		s.World.IncrementGameStat(constants.GameStatTotalBattles)
		s.World.IncrementGameStat(constants.GameStatWildBattles)
	}
	bs.InitBattlers()
	bs.Engine.StartBattle()
}

// ConfigureDoubleWildBattle configura e inicia un combate salvaje doble (PBH: BattleSetup_StartDoubleWildBattle).
func (bs *BattleSession) ConfigureDoubleWildBattle(playerActor state.Actor) {
	s := bs.State
	s.BattleTypeFlags = constants.BattleTypeDouble
	if playerActor == nil {
		playerActor = actor.NewPlayerActor()
	}
	s.Actors[0] = playerActor
	s.Actors[2] = playerActor
	if ai.IsWildMonSmart(s) {
		s.Actors[1] = actor.NewAIActor(bs.AI, false)
		s.Actors[3] = actor.NewAIActor(bs.AI, false)
	} else {
		s.Actors[1] = actor.NewWildActor()
		s.Actors[3] = actor.NewWildActor()
	}
	if s.World != nil {
		s.World.IncrementGameStat(constants.GameStatTotalBattles)
		s.World.IncrementGameStat(constants.GameStatWildBattles)
	}
	bs.InitBattlers()
	bs.Engine.StartBattle()
}

// ConfigureTrainerBattle configura e inicia un combate contra un entrenador NPC (individual o doble)
// poblando EnemyParty desde el catálogo cuando el equipo enemigo no ha sido precargado
// (PBH: BattleSetup_StartTrainerBattle).
func (bs *BattleSession) ConfigureTrainerBattle(trainerID constants.TrainerID, playerActor state.Actor) {
	s := bs.State
	s.Trainer.OpponentA = trainerID
	s.Trainer.OpponentB = 0
	s.BattleTypeFlags = constants.BattleTypeTrainer

	if s.Snap != nil {
		if tr, ok := lookupTrainerWithFallback(s.Snap, trainerID, s.Difficulty); ok {
			if tr.BattleType == model.TrainerBattleTypeDoubles {
				s.BattleTypeFlags |= constants.BattleTypeDouble
				s.Trainer.IsDoubleBattle = true
			}
			s.StartingStatuses = tr.StartingStatus
			if !hasAnyPartyMon(s.EnemyParty) && len(tr.Party) > 0 {
				PopulateEnemyPartyFromTrainer(s, trainerID, 0, constants.PartySize)
			}
		}
	}

	if playerActor == nil {
		playerActor = actor.NewPlayerActor()
	}
	s.Actors[0] = playerActor
	s.Actors[1] = actor.NewAIActor(bs.AI, false)
	if s.IsDoubleBattle() {
		s.Actors[2] = playerActor
		s.Actors[3] = actor.NewAIActor(bs.AI, false)
	}
	if s.World != nil {
		s.World.IncrementGameStat(constants.GameStatTotalBattles)
		s.World.IncrementGameStat(constants.GameStatTrainerBattles)
	}
	bs.InitBattlers()
	bs.Engine.StartBattle()
}

// ConfigureTwoTrainersBattle configura e inicia un combate doble contra dos entrenadores independientes
// (slots enemigos 0..2 para trainerA y 3..5 para trainerB; PBH: BATTLE_TYPE_TWO_OPPONENTS).
func (bs *BattleSession) ConfigureTwoTrainersBattle(trainerA, trainerB constants.TrainerID, playerActor state.Actor) {
	s := bs.State
	s.Trainer.OpponentA = trainerA
	s.Trainer.OpponentB = trainerB
	s.Trainer.IsDoubleBattle = true
	s.BattleTypeFlags = constants.BattleTypeTrainer | constants.BattleTypeDouble | constants.BattleTypeTwoOpponents

	if s.Snap != nil && !hasAnyPartyMon(s.EnemyParty) {
		PopulateEnemyPartyFromTrainer(s, trainerA, 0, constants.MultiPartySize)
		PopulateEnemyPartyFromTrainer(s, trainerB, constants.MultiPartySize, constants.MultiPartySize)
	}

	if playerActor == nil {
		playerActor = actor.NewPlayerActor()
	}
	s.Actors[0] = playerActor
	s.Actors[1] = actor.NewAIActor(bs.AI, false)
	s.Actors[2] = playerActor
	s.Actors[3] = actor.NewAIActor(bs.AI, false)
	if s.World != nil {
		s.World.IncrementGameStat(constants.GameStatTotalBattles)
		s.World.IncrementGameStat(constants.GameStatTrainerBattles)
	}
	bs.InitBattlers()
	bs.Engine.StartBattle()
}

// ConfigureMultiBattle configura e inicia un combate múltiple con compañero NPC en el bando del jugador
// soportando 2vWild, 2v1 y 2v2 (PBH: SPECIAL_BATTLE_MULTI / BATTLE_TYPE_INGAME_PARTNER).
func (bs *BattleSession) ConfigureMultiBattle(
	multiType constants.MultiBattleType,
	partnerID constants.BattlePartnerID,
	trainerA, trainerB constants.TrainerID,
	playerActor state.Actor,
) {
	s := bs.State
	s.PartnerID = partnerID
	s.Trainer.OpponentA = trainerA
	s.Trainer.OpponentB = trainerB
	s.Trainer.IsDoubleBattle = true

	partnerTrainerID := constants.TrainerPartner(uint16(partnerID), false)
	ai.FillPartnerParty(s, partnerTrainerID, s.Difficulty)

	switch {
	case multiType&constants.MultiBattle2VsWild != 0:
		s.BattleTypeFlags = constants.BattleTypeDouble | constants.BattleTypeMulti | constants.BattleTypeIngamePartner
	case multiType&constants.MultiBattle2Vs1 != 0:
		s.Trainer.OpponentB = 0xFFFF
		s.BattleTypeFlags = constants.BattleTypeTrainer | constants.BattleTypeDouble | constants.BattleTypeMulti | constants.BattleTypeIngamePartner
		if s.Snap != nil && !hasAnyPartyMon(s.EnemyParty) && trainerA != 0 {
			PopulateEnemyPartyFromTrainer(s, trainerA, 0, constants.PartySize)
		}
	default:
		s.BattleTypeFlags = constants.BattleTypeTrainer | constants.BattleTypeDouble | constants.BattleTypeTwoOpponents | constants.BattleTypeMulti | constants.BattleTypeIngamePartner
		if s.Snap != nil && !hasAnyPartyMon(s.EnemyParty) {
			if trainerA != 0 {
				PopulateEnemyPartyFromTrainer(s, trainerA, 0, constants.MultiPartySize)
			}
			if trainerB != 0 {
				PopulateEnemyPartyFromTrainer(s, trainerB, constants.MultiPartySize, constants.MultiPartySize)
			}
		}
	}

	if playerActor == nil {
		playerActor = actor.NewPlayerActor()
	}
	s.Actors[0] = playerActor
	s.Actors[2] = actor.NewAIActor(bs.AI, true)
	if s.BattleTypeFlags&constants.BattleTypeTrainer != 0 {
		s.Actors[1] = actor.NewAIActor(bs.AI, false)
		s.Actors[3] = actor.NewAIActor(bs.AI, false)
		if s.World != nil {
			s.World.IncrementGameStat(constants.GameStatTotalBattles)
			s.World.IncrementGameStat(constants.GameStatTrainerBattles)
		}
	} else {
		if ai.IsWildMonSmart(s) {
			s.Actors[1] = actor.NewAIActor(bs.AI, false)
			s.Actors[3] = actor.NewAIActor(bs.AI, false)
		} else {
			s.Actors[1] = actor.NewWildActor()
			s.Actors[3] = actor.NewWildActor()
		}
		if s.World != nil {
			s.World.IncrementGameStat(constants.GameStatTotalBattles)
			s.World.IncrementGameStat(constants.GameStatWildBattles)
		}
	}

	bs.InitBattlers()
	bs.Engine.StartBattle()
}

// ConfigureSafariBattle configura e inicia un combate de Zona Safari (PBH: BattleSetup_StartSafariBattle).
func (bs *BattleSession) ConfigureSafariBattle(safariActor *actor.SafariActor) {
	s := bs.State
	s.BattleTypeFlags = constants.BattleTypeSafari
	if safariActor == nil {
		safariActor = actor.NewSafariActor()
	}
	s.Actors[0] = safariActor
	s.Actors[1] = actor.NewWildActor()

	// Inicializar factores de captura/huida de Safari desde la especie del enemigo
	if s.EnemyParty != nil && s.Snap != nil {
		sp := s.EnemyParty[0].Box.EffectiveSpecies()
		if spInfo, ok := s.Snap.Species[sp]; ok {
			s.Struct.SafariCatchFactor = uint8((uint32(spInfo.CatchRate) * 100) / 1275)
			s.Struct.SafariEscapeFactor = uint8((uint32(spInfo.SafariZoneFleeRate) * 100) / 1275)
			if s.Struct.SafariEscapeFactor <= 1 {
				s.Struct.SafariEscapeFactor = 2
			}
		}
	}
	bs.InitBattlers()
	bs.Engine.StartBattle()
}

// ConfigureWallyTutorialBattle configura e inicia el combate tutorial determinista de Blasco
// (PBH: BattleSetup_StartWallyBattle).
func (bs *BattleSession) ConfigureWallyTutorialBattle() {
	s := bs.State
	s.BattleTypeFlags = constants.BattleTypeCatchTutorial
	s.Actors[0] = actor.NewWallyActor()
	s.Actors[1] = actor.NewWildActor()
	bs.InitBattlers()
	bs.Engine.StartBattle()
}

// PopulateEnemyPartyFromTrainer construye hasta maxMons Pokémon en EnemyParty[partyOffset..]
// aplicando pools de entrenadores cuando corresponde (PBH: CreateNPCTrainerPartyFromTrainer).
func PopulateEnemyPartyFromTrainer(s *state.BattleState, trainerID constants.TrainerID, partyOffset, maxMons int) int {
	if s == nil || s.Snap == nil || s.EnemyParty == nil || partyOffset < 0 || partyOffset >= constants.PartySize {
		return 0
	}
	tr, ok := lookupTrainerWithFallback(s.Snap, trainerID, s.Difficulty)
	if !ok || len(tr.Party) == 0 {
		return 0
	}

	monsCount := int(tr.PartySize)
	if monsCount == 0 || monsCount > len(tr.Party) {
		monsCount = len(tr.Party)
	}
	if monsCount > maxMons {
		monsCount = maxMons
	}
	if partyOffset+monsCount > constants.PartySize {
		monsCount = constants.PartySize - partyOffset
	}

	indices := make([]uint8, monsCount)
	if tr.PoolSize > 0 && int(tr.PoolSize) > monsCount && s.AI != nil {
		s.AI.DoTrainerPartyPool(s, &tr, indices, monsCount)
	} else {
		for i := 0; i < monsCount; i++ {
			indices[i] = uint8(i)
		}
	}

	var trainerNameHash uint32
	for i := 0; i < len(tr.TrainerName); i++ {
		trainerNameHash += uint32(tr.TrainerName[i])
	}

	created := 0
	for i := 0; i < monsCount; i++ {
		srcIdx := int(indices[i])
		if srcIdx >= len(tr.Party) {
			continue
		}
		pm := tr.Party[srcIdx]
		dst := &s.EnemyParty[partyOffset+i]
		buildTrainerPokemon(s, dst, pm, &tr, trainerNameHash)
		if pm.TeraType != constants.TypeNone {
			s.Struct.OpponentMonCanTera |= 1 << uint(partyOffset+i)
		}
		if pm.ShouldUseDynamax {
			s.Struct.OpponentMonCanDynamax |= 1 << uint(partyOffset+i)
		}
		created++
	}
	return created
}

func buildTrainerPokemon(s *state.BattleState, dst *entity.Pokemon, pm model.TrainerMon, tr *model.Trainer, nameHash uint32) {
	personality := uint32(0)
	if pm.Gender == constants.TrainerMonFemale {
		personality = 0x78
	} else if pm.Gender == constants.TrainerMonMale {
		personality = 0x88
	} else if tr.Gender == constants.TrainerGenderFemale {
		personality = 0x78
	} else {
		personality = 0x88
	}
	personality = ((nameHash + uint32(pm.Species) + uint32(pm.Level)) << 8) | (personality & 0xFF)
	if pm.Nature < constants.NumNatures {
		curNat := personality % uint32(constants.NumNatures)
		wantNat := uint32(pm.Nature)
		if curNat != wantNat {
			for personality%uint32(constants.NumNatures) != wantNat {
				personality += 256
			}
		}
	}

	ctx := entity.CreateContext{
		PlayerName: tr.TrainerName,
		BattleCfg:  s.BattleCfg,
	}
	entity.CreateMon(s.RNG, s.Snap, ctx, dst, pm.Species, pm.Level, personality, entity.OTIDRandomNoShiny())

	dst.Box.SetShiny(pm.IsShiny)
	dst.Box.HeldItem = pm.HeldItem
	dst.Box.TeraType = pm.TeraType
	dst.Box.GigantamaxFactor = pm.GigantamaxFactor
	dst.Box.DynamaxLevel = pm.DynamaxLevel
	if pm.Friendship != 0 {
		dst.Box.Friendship = pm.Friendship
	}
	if pm.Ball != 0 && pm.Ball < constants.PokeBallCount {
		dst.Box.Pokeball = pm.Ball
	}
	if pm.Nickname != "" {
		dst.Box.Nickname = pm.Nickname
	}
	if tr.TrainerName != "" {
		dst.Box.OTName = tr.TrainerName
	}
	dst.Box.OTGender = constants.Gender(tr.Gender)

	if pm.IV != 0 {
		dst.Box.IVs[constants.StatHP] = uint8(pm.IV & 0x1F)
		dst.Box.IVs[constants.StatAtk] = uint8((pm.IV >> 5) & 0x1F)
		dst.Box.IVs[constants.StatDef] = uint8((pm.IV >> 10) & 0x1F)
		dst.Box.IVs[constants.StatSpeed] = uint8((pm.IV >> 15) & 0x1F)
		dst.Box.IVs[constants.StatSpAtk] = uint8((pm.IV >> 20) & 0x1F)
		dst.Box.IVs[constants.StatSpDef] = uint8((pm.IV >> 25) & 0x1F)
	}
	dst.Box.EVs[constants.StatHP] = pm.EV[0]
	dst.Box.EVs[constants.StatAtk] = pm.EV[1]
	dst.Box.EVs[constants.StatDef] = pm.EV[2]
	dst.Box.EVs[constants.StatSpAtk] = pm.EV[3]
	dst.Box.EVs[constants.StatSpDef] = pm.EV[4]
	dst.Box.EVs[constants.StatSpeed] = pm.EV[5]

	hasCustomMoves := false
	for _, mv := range pm.Moves {
		if mv != constants.MoveNone {
			hasCustomMoves = true
			break
		}
	}
	if hasCustomMoves {
		for m := 0; m < constants.MaxMonMoves; m++ {
			dst.Box.Moves[m] = pm.Moves[m]
			if pm.Moves[m] != constants.MoveNone && s.Snap != nil {
				dst.Box.PP[m] = s.Snap.GetMovePP(pm.Moves[m])
			} else {
				dst.Box.PP[m] = 0
			}
		}
	}

	if pm.Ability != constants.AbilityNone && s.Snap != nil {
		if spInfo, ok := s.Snap.Species[pm.Species]; ok {
			for slot, ab := range spInfo.Abilities {
				if ab == pm.Ability {
					dst.Box.AbilityNum = uint8(slot)
					break
				}
			}
		}
	}

	entity.CalculateMonStats(dst, s.Snap, s.BattleCfg)
}

func lookupTrainerWithFallback(snap *catalog.CatalogSnapshot, trainerID constants.TrainerID, difficulty constants.DifficultyLevel) (model.Trainer, bool) {
	if snap == nil {
		return model.Trainer{}, false
	}
	if tr, ok := snap.GetTrainerStructFromID(trainerID, catalog.TrainerLookupContext{Difficulty: difficulty}); ok {
		return tr, true
	}
	if difficulty != constants.DifficultyNormal {
		return snap.GetTrainerStructFromID(trainerID, catalog.TrainerLookupContext{Difficulty: constants.DifficultyNormal})
	}
	return model.Trainer{}, false
}

func hasAnyPartyMon(party *[constants.PartySize]entity.Pokemon) bool {
	if party == nil {
		return false
	}
	for i := range party {
		if party[i].Box.EffectiveSpecies() != constants.SpeciesNone {
			return true
		}
	}
	return false
}

// =========================================================================
// Helpers puros de src/battle_setup.c
// =========================================================================

// BattleSetupGetEnvironmentID obtiene el entorno del combate desde WorldPort con respaldo en Plain
// y clima de Tormenta de Arena (PBH: BattleSetup_GetEnvironmentId en src/battle_setup.c:709-767).
func BattleSetupGetEnvironmentID(s *state.BattleState) constants.BattleEnvironments {
	if s == nil || s.World == nil {
		return constants.BattleEnvironmentPlain
	}
	env := s.World.GetMapEnvironment()
	if env < constants.BattleEnvironmentCount && env != constants.BattleEnvironmentPlain {
		return env
	}
	if s.World.GetSavedWeather() == constants.WeatherSandstorm {
		return constants.BattleEnvironmentSand
	}
	return env
}

// DowngradeBadPoison degrada el veneno grave (STATUS1_TOXIC_POISON) a veneno normal (STATUS1_POISON)
// al terminar el combate cuando B_TOXIC_REVERSAL >= GEN_5 (PBH: DowngradeBadPoison en src/battle_setup.c:630-641).
func DowngradeBadPoison(party *[constants.PartySize]entity.Pokemon, battleCfg config.BattleConfig) {
	if party == nil || battleCfg.ToxicReversal < constants.Gen5 {
		return
	}
	for i := 0; i < constants.PartySize; i++ {
		if party[i].Box.EffectiveSpecies() != constants.SpeciesNone && party[i].Status == constants.Status1ToxicPoison {
			party[i].Status = constants.Status1Poison
		}
	}
}

// IsPlayerDefeated indica si el resultado del combate cuenta como derrota del jugador
// (PBH: IsPlayerDefeated en src/battle_setup.c:1009-1026).
func IsPlayerDefeated(battleOutcome constants.BattleOutcome) bool {
	switch battleOutcome {
	case constants.BOutcomeLost, constants.BOutcomeDrew, constants.BOutcomeForfeited:
		return true
	case constants.BOutcomeWon, constants.BOutcomeRan, constants.BOutcomePlayerTeleported,
		constants.BOutcomeMonFled, constants.BOutcomeCaught:
		return false
	default:
		return false
	}
}

// DidPlayerForfeitNormalTrainerBattle devuelve true si el jugador se rindió en combate contra entrenador
// (PBH: DidPlayerForfeitNormalTrainerBattle en src/battle_main.c / src/battle_setup.c).
func DidPlayerForfeitNormalTrainerBattle(s *state.BattleState) bool {
	if s == nil {
		return false
	}
	return (s.BattleTypeFlags&constants.BattleTypeTrainer) != 0 && s.BattleOutcome == constants.BOutcomeForfeited
}

// HandleBattleVariantEndParty fusiona los Pokémon participantes de Sky Battle en el equipo de respaldo
// y limpia B_FLAG_SKY_BATTLE (PBH: HandleBattleVariantEndParty + SaveChangesToPlayerParty en src/battle_setup.c:1400-1418).
func HandleBattleVariantEndParty(s *state.BattleState, backupParty *[constants.PartySize]entity.Pokemon) {
	if s == nil || s.World == nil || s.PlayerParty == nil || backupParty == nil {
		return
	}
	if s.BattleCfg.FlagSkyBattle == 0 || !s.World.FlagGet(s.BattleCfg.FlagSkyBattle) {
		return
	}
	var participatedMask uint8
	if s.BattleCfg.VarSkyBattle != 0 {
		participatedMask = uint8(s.World.VarGet(s.BattleCfg.VarSkyBattle))
	}
	j := 0
	for i := 0; i < constants.PartySize; i++ {
		if ((participatedMask >> uint(i)) & 1) == 1 {
			backupParty[i] = s.PlayerParty[j]
			j++
		}
	}
	*s.PlayerParty = *backupParty
	s.World.FlagClear(s.BattleCfg.FlagSkyBattle)
}

// SetBattledTrainersFlags marca como derrotados a OpponentA y (si existe) OpponentB en WorldPort
// (PBH: SetBattledTrainersFlags en src/battle_setup.c:1271-1276).
func SetBattledTrainersFlags(s *state.BattleState) {
	if s == nil || s.World == nil {
		return
	}
	if s.Trainer.OpponentB != 0 && s.Trainer.OpponentB != 0xFFFF {
		s.World.TrainerFlagSet(s.Trainer.OpponentB)
	}
	if s.Trainer.OpponentA != 0 {
		s.World.TrainerFlagSet(s.Trainer.OpponentA)
	}
}

// HasTrainerBeenFought consulta en WorldPort si un entrenador válido ya fue derrotado
// (PBH: HasTrainerBeenFought en src/battle_setup.c:1278-1283).
func HasTrainerBeenFought(world state.WorldPort, trainerID constants.TrainerID) bool {
	if world == nil || trainerID >= constants.TrainersCount(false) {
		return false
	}
	return world.TrainerFlagGet(trainerID)
}

// GetSumOfPlayerPartyLevel suma los niveles de los primeros numMons Pokémon vivos y no-Huevo del jugador
// (PBH: GetSumOfPlayerPartyLevel en src/battle_setup.c:795-812).
func GetSumOfPlayerPartyLevel(party *[constants.PartySize]entity.Pokemon, numMons uint8) uint16 {
	if party == nil || numMons == 0 {
		return 0
	}
	var sum uint16
	for i := 0; i < constants.PartySize; i++ {
		sp := party[i].Box.EffectiveSpecies()
		if sp != constants.SpeciesEgg && sp != constants.SpeciesNone && !party[i].Box.IsEgg && party[i].HP != 0 {
			sum += uint16(party[i].Level)
			numMons--
			if numMons == 0 {
				break
			}
		}
	}
	return sum
}

// GetSumOfEnemyPartyLevel suma los niveles de los primeros numMons Pokémon de un entrenador del catálogo
// (PBH: GetSumOfEnemyPartyLevel en src/battle_setup.c:814-832).
func GetSumOfEnemyPartyLevel(snap *catalog.CatalogSnapshot, difficulty constants.DifficultyLevel, opponentID constants.TrainerID, numMons uint8) uint16 {
	if snap == nil || numMons == 0 {
		return 0
	}
	tr, ok := lookupTrainerWithFallback(snap, opponentID, difficulty)
	if !ok || len(tr.Party) == 0 {
		return 0
	}
	count := int(numMons)
	if int(tr.PartySize) > 0 && int(tr.PartySize) < count {
		count = int(tr.PartySize)
	}
	if len(tr.Party) < count {
		count = len(tr.Party)
	}
	var sum uint16
	for i := 0; i < count; i++ {
		sum += uint16(tr.Party[i].Level)
	}
	return sum
}
