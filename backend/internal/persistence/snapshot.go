// PBH Ref: include/global.h (SaveBlock1, SaveBlock2, SaveBlock3, PokemonStorage — agregado persistible)
// Define el snapshot autoritativo completo y clonable del jugador reutilizando los tipos de dominio
// ya portados en P05–P09 sin duplicar estructuras.
// --- cuidado revisar por ser implementacion de IA
package persistence

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/economy/bag"
	"github.com/F4nk1/pokemno/backend/internal/minigames"
	"github.com/F4nk1/pokemno/backend/internal/mon/breeding"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
	"github.com/F4nk1/pokemno/backend/internal/mon/pokedex"
	"github.com/F4nk1/pokemno/backend/internal/mon/storage"
	"github.com/F4nk1/pokemno/backend/internal/player"
	"github.com/F4nk1/pokemno/backend/internal/social/events"
	"github.com/F4nk1/pokemno/backend/internal/social/lobby"
	"github.com/F4nk1/pokemno/backend/internal/social/tv"
	"github.com/F4nk1/pokemno/backend/internal/world/clock"
	"github.com/F4nk1/pokemno/backend/internal/world/encounter"
	"github.com/F4nk1/pokemno/backend/internal/world/farming"
	"github.com/F4nk1/pokemno/backend/internal/world/movement"
	"github.com/F4nk1/pokemno/backend/internal/world/secretbase"
	wstate "github.com/F4nk1/pokemno/backend/internal/world/state"
)

// SnapshotSchemaVersion identifica la versión de esquema del snapshot persistido.
const SnapshotSchemaVersion uint32 = 1

// ClockSnapshot agrupa los campos persistibles de ClockState (sin punteros a funciones).
type ClockSnapshot struct {
	LocalTimeOffset     clock.TimeSpan
	LastBerryTreeUpdate clock.TimeSpan
	LocalTime           clock.TimeSpan
	LastRTC             clock.RTCInfo
	FakeRTC             clock.RTCInfo
	HoursOverride       int32
	CurrentTimeOfDay    constants.TimeOfDay
}

// RoamerSnapshot agrupa el estado persistible de Pokémon errantes (PBH: SaveBlock1.roamer).
type RoamerSnapshot struct {
	Roamers          []encounter.Roamer
	LocationHistory  [][3][2]uint8
	RoamerLocation   [][2]uint8
	EncounteredIndex int
}

// SocialSnapshot agrupa los bloques sociales persistibles de SaveBlock1/SaveBlock2.
type SocialSnapshot struct {
	EasyChat      lobby.EasyChatState
	OldMan        lobby.OldMan
	Lilycove      lobby.LilycoveLady
	MatchCall     lobby.MatchCallState
	TV            tv.TVState
	Trends        events.DewfordTrendState
	MysteryGift   events.MysteryGiftSave
	RecordMixGift events.RecordMixingGift
	Apprentices   events.ApprenticeSaveState
	RankingHall   events.RankingHallSaveState
	GameLanguage  constants.Language
}

// PlayerSaveSnapshot agrega todo el estado persistible de un jugador equivalente a
// SaveBlock1 + SaveBlock2 + SaveBlock3 + PokemonStorage de PBH (include/global.h).
type PlayerSaveSnapshot struct {
	PlayerID      string
	SchemaVersion uint32
	SaveCounter   uint32

	// Identidad, perfil, opciones, tiempo de juego y tarjetas (P09)
	Profile player.Profile

	// Flags, variables, estadísticas y clima (P08 world/state)
	WorldState wstate.WorldState

	// Reloj RTC / FakeRTC (P08 world/clock)
	Clock ClockSnapshot

	// Posición, warps y entidades del mapa (P08 world/movement)
	Location             movement.WarpData
	ContinueGameWarp     movement.WarpData
	DynamicWarp          movement.WarpData
	LastHealLocation     movement.WarpData
	EscapeWarp           movement.WarpData
	SavedMusic           uint16
	FlashLevel           uint8
	MapLayoutID          constants.LayoutID
	ObjectEvents         [constants.ObjectEventsCount]movement.ObjectEvent
	ObjectEventTemplates [movement.ObjectEventTemplatesCount]movement.ObjectEventTemplateRuntime
	TemplateCount        int
	FollowerNPC          movement.FollowerNPCState

	// Equipo, PC de Pokémon, Pokédex y Guardería (P05)
	Party   storage.Party
	Storage storage.PokemonStorage
	Pokedex pokedex.State
	Daycare breeding.DayCare

	// Inventario, cartas y fichas (P06)
	Bag   bag.Bag
	Mail  entity.MailStorage
	Coins uint16

	// Cultivo, Bases Secretas, Decoraciones, Errantes, Manadas y DexNav (P08)
	BerryTrees         [constants.BerryTreesCount]farming.BerryTree
	EnigmaBerry        farming.EnigmaBerry
	ApricornPickedBits []uint8
	SecretBases        [secretbase.SecretBasesCount]secretbase.SecretBase
	Decorations        secretbase.DecorationInventory
	Roamers            RoamerSnapshot
	Outbreak           encounter.MassOutbreakState
	DexNavChain        uint8
	DexNavSearchLevels map[constants.SpeciesID]uint8

	// Social y Minijuegos (P08)
	Social           SocialSnapshot
	MiningPlacesMask uint32
	BerryCrushRec    minigames.BerryCrushRecords
	BerryPickRec     minigames.BerryPickingRecords
	PokeJumpRec      minigames.PokemonJumpRecords

	// Extensiones opacas reservadas para P10 (Frontier) y P11 (Contest)
	FrontierData []byte
	ContestData  []byte
}

// Clone devuelve una copia profunda e independiente del snapshot (sin aliasing de slices o maps).
func (s PlayerSaveSnapshot) Clone() PlayerSaveSnapshot {
	out := s

	if s.ApricornPickedBits != nil {
		out.ApricornPickedBits = make([]uint8, len(s.ApricornPickedBits))
		copy(out.ApricornPickedBits, s.ApricornPickedBits)
	}

	if s.Roamers.Roamers != nil {
		out.Roamers.Roamers = make([]encounter.Roamer, len(s.Roamers.Roamers))
		copy(out.Roamers.Roamers, s.Roamers.Roamers)
	}
	if s.Roamers.LocationHistory != nil {
		out.Roamers.LocationHistory = make([][3][2]uint8, len(s.Roamers.LocationHistory))
		copy(out.Roamers.LocationHistory, s.Roamers.LocationHistory)
	}
	if s.Roamers.RoamerLocation != nil {
		out.Roamers.RoamerLocation = make([][2]uint8, len(s.Roamers.RoamerLocation))
		copy(out.Roamers.RoamerLocation, s.Roamers.RoamerLocation)
	}

	if s.DexNavSearchLevels != nil {
		out.DexNavSearchLevels = make(map[constants.SpeciesID]uint8, len(s.DexNavSearchLevels))
		for k, v := range s.DexNavSearchLevels {
			out.DexNavSearchLevels[k] = v
		}
	}

	if s.FrontierData != nil {
		out.FrontierData = make([]byte, len(s.FrontierData))
		copy(out.FrontierData, s.FrontierData)
	}
	if s.ContestData != nil {
		out.ContestData = make([]byte, len(s.ContestData))
		copy(out.ContestData, s.ContestData)
	}

	return out
}
