// PBH Ref: include/load_save.h, src/load_save.c
// Sincronización lógica y migración de dominio al guardar/cargar equipo, objetos de mapa,
// bolsa/cartas y limpieza de bloques de guardado (ClearSav1/ClearSav2/ClearSav3).
//
// Nota de portado:
//   - Se descarta el hardware Flash GBA (CheckForFlashMemory / IdentifyFlash),
//     el ASLR de punteros en EWRAM (SAVEBLOCK_MOVE_RANGE / SetSaveBlocksPointers /
//     MoveSaveBlocks_ResetHeap / gHeap / VBlank / HBlank) y la encriptación XOR en memoria
//     (ApplyNewEncryptionKey*), ya que el servidor Go es autoritativo.
//   - Las funciones ContinueGameWarp (Use/Clear/SetContinueGameWarpStatus*) residen en
//     backend/internal/player/save_location.go para evitar ciclos player <-> persistence.
//
// --- cuidado revisar por ser implementacion de IA
package persistence

import (
	bstate "github.com/F4nk1/pokemno/backend/internal/battle/state"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/economy/bag"
	"github.com/F4nk1/pokemno/backend/internal/mon/breeding"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
	"github.com/F4nk1/pokemno/backend/internal/mon/storage"
	"github.com/F4nk1/pokemno/backend/internal/player"
	"github.com/F4nk1/pokemno/backend/internal/social/events"
	"github.com/F4nk1/pokemno/backend/internal/social/lobby"
	"github.com/F4nk1/pokemno/backend/internal/world"
	"github.com/F4nk1/pokemno/backend/internal/world/clock"
	"github.com/F4nk1/pokemno/backend/internal/world/encounter"
	"github.com/F4nk1/pokemno/backend/internal/world/farming"
	"github.com/F4nk1/pokemno/backend/internal/world/movement"
	"github.com/F4nk1/pokemno/backend/internal/world/secretbase"
)

// SessionBinding vincula el estado vivo en memoria de un jugador con la capa de persistencia.
type SessionBinding struct {
	Profile     *player.Profile
	Session     *world.WorldSession
	EnemyParty  *storage.Party
	Mail        *entity.MailStorage
	Decorations *secretbase.DecorationInventory
	Roamers     *encounter.RoamerManager
	DexNav      *encounter.DexNavState
}

// ClearSav1 limpia el estado lógico correspondiente a SaveBlock1 (PBH: ClearSav1 en src/load_save.c:68-71).
func ClearSav1(b *SessionBinding) {
	if b == nil {
		return
	}
	if b.Profile != nil {
		b.Profile.Money = 0
		b.Profile.RegisteredItem = constants.ItemNone
		b.Profile.LinkBattleRecords = bstate.LinkBattleRecords{}
		b.Profile.GiftRibbons = [constants.GiftRibbonsCount]uint8{}
		b.Profile.ExternalEventData = player.ExternalEventData{}
		b.Profile.ExternalEventFlags = player.ExternalEventFlags{}
		b.Profile.WipeTrainerNameRecords()
		b.Profile.InitUnionRoomChatRegisteredTexts()
	}
	if b.Mail != nil {
		b.Mail.ClearAll()
	}
	if b.Decorations != nil {
		b.Decorations.ClearAll()
	}
	if b.Roamers != nil {
		b.Roamers.DeactivateAllRoamers()
	}
	if b.Session != nil {
		if b.Session.State != nil {
			b.Session.State.InitEventData()
			b.Session.State.ResetGameStats()
		}
		if b.Session.Party != nil {
			b.Session.Party.Zero()
		}
		if b.Session.Bag != nil {
			b.Session.Bag.Clear()
		}
		if b.Session.Daycare != nil {
			*b.Session.Daycare = breeding.DayCare{}
		}
		b.Session.Coins = 0
		if b.Session.Berries != nil {
			b.Session.Berries.ClearBerryTrees()
			b.Session.Berries.EnigmaBerry = farming.EnigmaBerry{}
		}
		if b.Session.SecretBases != nil {
			b.Session.SecretBases.ClearSecretBases()
		}
		if b.Session.Wild != nil {
			b.Session.Wild.Outbreak = encounter.MassOutbreakState{}
		}
		if b.Session.Pokedex != nil {
			b.Session.Pokedex.Reset()
		}
		if b.Session.Movement != nil {
			b.Session.Movement.Location = movement.DummyWarpData()
			b.Session.Movement.ContinueGameWarp = movement.DummyWarpData()
			b.Session.Movement.DynamicWarp = movement.DummyWarpData()
			b.Session.Movement.LastHealLocation = movement.DummyWarpData()
			b.Session.Movement.EscapeWarp = movement.DummyWarpData()
			b.Session.Movement.SavedMusic = 0
			b.Session.Movement.FlashLevel = 0
			b.Session.Movement.ObjectEvents = [constants.ObjectEventsCount]movement.ObjectEvent{}
			b.Session.Movement.Templates = [movement.ObjectEventTemplatesCount]movement.ObjectEventTemplateRuntime{}
			b.Session.Movement.TemplateCount = 0
		}
		if b.Session.Social != nil {
			if b.Session.Social.EasyChat != nil {
				*b.Session.Social.EasyChat = lobby.EasyChatState{}
			}
			if b.Session.Social.OldMan != nil {
				*b.Session.Social.OldMan = lobby.OldMan{}
			}
			if b.Session.Social.Lilycove != nil {
				*b.Session.Social.Lilycove = lobby.LilycoveLady{}
			}
			if b.Session.Social.MatchCall != nil {
				*b.Session.Social.MatchCall = lobby.MatchCallState{}
			}
			if b.Session.Social.TV != nil {
				b.Session.Social.TV.ClearTVShowData()
				b.Session.Social.TV.ClearPokeNews()
				b.Session.Social.TV.ResetGabbyAndTy()
			}
			if b.Session.Social.Trends != nil {
				*b.Session.Social.Trends = events.DewfordTrendState{}
			}
			if b.Session.Social.MysteryGift != nil {
				*b.Session.Social.MysteryGift = events.MysteryGiftSave{}
			}
			if b.Session.Social.RecordMixGift != nil {
				b.Session.Social.RecordMixGift.Clear()
			}
		}
	}
}

// ClearSav2 limpia el estado lógico correspondiente a SaveBlock2 (PBH: ClearSav2 en src/load_save.c:63-66).
func ClearSav2(b *SessionBinding) {
	if b == nil {
		return
	}
	if b.Profile != nil {
		b.Profile.Name = ""
		b.Profile.Gender = constants.TrainerGenderMale
		b.Profile.SpecialSaveWarpFlags = 0
		b.Profile.TrainerIDBytes = [constants.TrainerIDLength]uint8{}
		b.Profile.PlayTime.Reset()
		b.Profile.Options = player.PlayerOptions{}
		b.Profile.GCNLinkFlags = 0
	}
	if b.Session != nil {
		if b.Session.Clock != nil {
			b.Session.Clock.LocalTimeOffset = clock.TimeSpan{}
			b.Session.Clock.LastBerryTreeUpdate = clock.TimeSpan{}
		}
		if b.Session.State != nil {
			b.Session.State.DisableNationalPokedex()
		}
		player.ResetMiniGamesRecords(b.Session)
		if b.Session.MiningPlaces != nil {
			b.Session.MiningPlaces.Mask = 0
		}
		if b.Session.Social != nil {
			if b.Session.Social.Apprentices != nil {
				*b.Session.Social.Apprentices = events.ApprenticeSaveState{}
			}
			if b.Session.Social.RankingHall != nil {
				*b.Session.Social.RankingHall = events.RankingHallSaveState{}
			}
		}
	}
}

// ClearSav3 limpia el estado lógico correspondiente a SaveBlock3 y reinicia FakeRTC
// (PBH: ClearSav3 en src/load_save.c:57-61).
func ClearSav3(b *SessionBinding) {
	if b == nil {
		return
	}
	if b.Profile != nil {
		b.Profile.ClearItemFlags()
	}
	if b.DexNav != nil {
		b.DexNav.Chain = 0
		b.DexNav.SearchLevels = make(map[constants.SpeciesID]uint8)
		b.DexNav.Search = encounter.DexNavSearchData{}
	}
	if b.Session != nil {
		if b.Session.Clock != nil {
			b.Session.Clock.FakeRtcReset()
		}
		if b.Session.Movement != nil {
			b.Session.Movement.ClearFollowerNPCData()
		}
		if b.Session.Apricorns != nil {
			b.Session.Apricorns.DailyResetApricornTrees()
		}
	}
}

// SavePlayerParty copia el equipo del jugador al snapshot de guardado (PBH: SavePlayerParty en src/load_save.c:170-178).
func SavePlayerParty(dst, src *storage.Party) {
	if dst == nil || src == nil {
		return
	}
	*dst = *src
}

// LoadPlayerParty restaura el equipo desde el snapshot y aplica la sincronización de HP perdido
// y estado comprimido hacia BoxPokemon (PBH: LoadPlayerParty en src/load_save.c:180-198).
func LoadPlayerParty(dst, src *storage.Party) {
	if dst == nil || src == nil {
		return
	}
	*dst = *src
	for i := 0; i < constants.PartySize; i++ {
		mon := &dst.Mons[i]
		if !mon.Box.HasSpecies {
			continue
		}
		var hpLost uint16
		if mon.MaxHP >= mon.HP {
			hpLost = mon.MaxHP - mon.HP
		}
		mon.Box.HPLost = hpLost
		mon.Box.CompressedStatus = entity.CompressStatus(mon.Status)
	}
}

// SaveObjectEvents copia los ObjectEvents activos al snapshot aplicando la regla de follower
// de PBH: el seguidor se guarda como inactivo (PBH: SaveObjectEvents en src/load_save.c:200-217).
// Nota: el byte-swap de graphicsId y el magic spriteId=127 de compatibilidad con ROM vanilla
// se omiten porque Go usa tipos nativos constants.ObjEventGfx sin layout binario de cartucho.
func SaveObjectEvents(dst, src *[constants.ObjectEventsCount]movement.ObjectEvent) {
	if dst == nil || src == nil {
		return
	}
	for i := 0; i < constants.ObjectEventsCount; i++ {
		dst[i] = src[i]
		if src[i].LocalID == constants.ObjEventIDFollower {
			dst[i].Active = false
		}
	}
}

// LoadObjectEvents restaura los ObjectEvents desde el snapshot y reactiva un seguidor Pokémon
// guardado inactivo si su GraphicsID lleva la bandera OBJ_EVENT_MON
// (PBH: LoadObjectEvents en src/load_save.c:219-241).
func LoadObjectEvents(dst, src *[constants.ObjectEventsCount]movement.ObjectEvent) {
	if dst == nil || src == nil {
		return
	}
	for i := 0; i < constants.ObjectEventsCount; i++ {
		dst[i] = src[i]
		if dst[i].LocalID == constants.ObjEventIDFollower &&
			!dst[i].Active &&
			constants.IsOwMonObj(dst[i].GraphicsID) {
			dst[i].Active = true
		}
	}
}

// SavePlayerBag copia la bolsa y las cartas al snapshot (PBH: SavePlayerBag en src/load_save.c:269-286, sin XOR).
func SavePlayerBag(dstBag *bag.Bag, dstMail *entity.MailStorage, srcBag *bag.Bag, srcMail *entity.MailStorage) {
	if dstBag != nil && srcBag != nil {
		*dstBag = *srcBag
	}
	if dstMail != nil && srcMail != nil {
		*dstMail = *srcMail
	}
}

// LoadPlayerBag restaura la bolsa y las cartas desde el snapshot (PBH: LoadPlayerBag en src/load_save.c:255-267, sin XOR).
func LoadPlayerBag(dstBag *bag.Bag, dstMail *entity.MailStorage, srcBag *bag.Bag, srcMail *entity.MailStorage) {
	if dstBag != nil && srcBag != nil {
		*dstBag = *srcBag
	}
	if dstMail != nil && srcMail != nil {
		*dstMail = *srcMail
	}
}

// CaptureSnapshot toma una fotografía completa y aislada del estado vivo del jugador
// lista para persistirse atómicamente (PBH: CopyPartyAndObjectsToSave + bloques SaveBlock1/2/3/Storage).
func CaptureSnapshot(playerID string, b *SessionBinding) PlayerSaveSnapshot {
	snap := PlayerSaveSnapshot{
		PlayerID:      playerID,
		SchemaVersion: SnapshotSchemaVersion,
	}
	if b == nil {
		return snap
	}
	if b.Profile != nil {
		snap.Profile = *b.Profile
	}
	if b.Mail != nil {
		snap.Mail = *b.Mail
	}
	if b.Decorations != nil {
		snap.Decorations = *b.Decorations
	}
	if b.Roamers != nil {
		snap.Roamers = RoamerSnapshot{
			Roamers:          append([]encounter.Roamer(nil), b.Roamers.Roamers...),
			LocationHistory:  append([][3][2]uint8(nil), b.Roamers.LocationHistory...),
			RoamerLocation:   append([][2]uint8(nil), b.Roamers.RoamerLocation...),
			EncounteredIndex: b.Roamers.EncounteredIndex,
		}
	}
	if b.DexNav != nil {
		snap.DexNavChain = b.DexNav.Chain
		if b.DexNav.SearchLevels != nil {
			snap.DexNavSearchLevels = make(map[constants.SpeciesID]uint8, len(b.DexNav.SearchLevels))
			for k, v := range b.DexNav.SearchLevels {
				snap.DexNavSearchLevels[k] = v
			}
		}
	}

	if b.Session == nil {
		return snap
	}
	s := b.Session

	if s.State != nil {
		snap.WorldState = *s.State
	}
	if s.Clock != nil {
		snap.Clock = ClockSnapshot{
			LocalTimeOffset:     s.Clock.LocalTimeOffset,
			LastBerryTreeUpdate: s.Clock.LastBerryTreeUpdate,
			LocalTime:           s.Clock.LocalTime,
			LastRTC:             s.Clock.LastRTC,
			FakeRTC:             s.Clock.FakeRTC,
			HoursOverride:       s.Clock.HoursOverride,
			CurrentTimeOfDay:    s.Clock.CurrentTimeOfDay,
		}
	}
	if s.Movement != nil {
		snap.Location = s.Movement.Location
		snap.ContinueGameWarp = s.Movement.ContinueGameWarp
		snap.DynamicWarp = s.Movement.DynamicWarp
		snap.LastHealLocation = s.Movement.LastHealLocation
		snap.EscapeWarp = s.Movement.EscapeWarp
		snap.SavedMusic = s.Movement.SavedMusic
		snap.FlashLevel = s.Movement.FlashLevel
		if s.Movement.MapView != nil {
			snap.MapLayoutID = s.Movement.MapView.Header.LayoutID
		}
		SaveObjectEvents(&snap.ObjectEvents, &s.Movement.ObjectEvents)
		snap.ObjectEventTemplates = s.Movement.Templates
		snap.TemplateCount = s.Movement.TemplateCount
		snap.FollowerNPC = s.Movement.FollowerNPC
	}
	SavePlayerParty(&snap.Party, s.Party)
	if s.Storage != nil {
		snap.Storage = *s.Storage
	}
	if s.Pokedex != nil {
		snap.Pokedex = *s.Pokedex
	}
	if s.Daycare != nil {
		snap.Daycare = *s.Daycare
	}
	SavePlayerBag(&snap.Bag, &snap.Mail, s.Bag, b.Mail)
	snap.Coins = s.Coins

	if s.Berries != nil {
		snap.BerryTrees = s.Berries.Trees
		snap.EnigmaBerry = s.Berries.EnigmaBerry
	}
	if s.Apricorns != nil && len(s.Apricorns.PickedBits) > 0 {
		snap.ApricornPickedBits = append([]uint8(nil), s.Apricorns.PickedBits...)
	}
	if s.SecretBases != nil {
		snap.SecretBases = s.SecretBases.Bases
	}
	if s.Wild != nil {
		snap.Outbreak = s.Wild.Outbreak
	}
	if s.Social != nil {
		snap.Social.GameLanguage = s.Social.GameLanguage
		if s.Social.EasyChat != nil {
			snap.Social.EasyChat = *s.Social.EasyChat
		}
		if s.Social.OldMan != nil {
			snap.Social.OldMan = *s.Social.OldMan
		}
		if s.Social.Lilycove != nil {
			snap.Social.Lilycove = *s.Social.Lilycove
		}
		if s.Social.MatchCall != nil {
			snap.Social.MatchCall = *s.Social.MatchCall
		}
		if s.Social.TV != nil {
			snap.Social.TV = *s.Social.TV
		}
		if s.Social.Trends != nil {
			snap.Social.Trends = *s.Social.Trends
		}
		if s.Social.MysteryGift != nil {
			snap.Social.MysteryGift = *s.Social.MysteryGift
		}
		if s.Social.RecordMixGift != nil {
			snap.Social.RecordMixGift = *s.Social.RecordMixGift
		}
		if s.Social.Apprentices != nil {
			snap.Social.Apprentices = *s.Social.Apprentices
		}
		if s.Social.RankingHall != nil {
			snap.Social.RankingHall = *s.Social.RankingHall
		}
	}
	if s.MiningPlaces != nil {
		snap.MiningPlacesMask = s.MiningPlaces.Mask
	}
	snap.BerryCrushRec = s.BerryCrushRec
	snap.BerryPickRec = s.BerryPickRec
	snap.PokeJumpRec = s.PokeJumpRec

	return snap
}

// ApplySnapshot restaura un snapshot persistido sobre la sesión viva del jugador
// (PBH: CopyPartyAndObjectsFromSave + restauración de SaveBlock1/2/3/Storage).
func ApplySnapshot(snap *PlayerSaveSnapshot, b *SessionBinding) {
	if snap == nil || b == nil {
		return
	}
	cloned := snap.Clone()

	if b.Profile != nil {
		*b.Profile = cloned.Profile
	}
	if b.Mail != nil {
		*b.Mail = cloned.Mail
	}
	if b.Decorations != nil {
		*b.Decorations = cloned.Decorations
	}
	if b.Roamers != nil {
		b.Roamers.Roamers = cloned.Roamers.Roamers
		b.Roamers.LocationHistory = cloned.Roamers.LocationHistory
		b.Roamers.RoamerLocation = cloned.Roamers.RoamerLocation
		b.Roamers.EncounteredIndex = cloned.Roamers.EncounteredIndex
	}
	if b.DexNav != nil {
		b.DexNav.Chain = cloned.DexNavChain
		if cloned.DexNavSearchLevels != nil {
			b.DexNav.SearchLevels = cloned.DexNavSearchLevels
		} else {
			b.DexNav.SearchLevels = make(map[constants.SpeciesID]uint8)
		}
	}

	if b.Session == nil {
		return
	}
	s := b.Session

	if s.State != nil {
		*s.State = cloned.WorldState
	}
	if s.Clock != nil {
		s.Clock.LocalTimeOffset = cloned.Clock.LocalTimeOffset
		s.Clock.LastBerryTreeUpdate = cloned.Clock.LastBerryTreeUpdate
		s.Clock.LocalTime = cloned.Clock.LocalTime
		s.Clock.LastRTC = cloned.Clock.LastRTC
		s.Clock.FakeRTC = cloned.Clock.FakeRTC
		s.Clock.HoursOverride = cloned.Clock.HoursOverride
		s.Clock.CurrentTimeOfDay = cloned.Clock.CurrentTimeOfDay
	}
	if s.Movement != nil {
		s.Movement.Location = cloned.Location
		s.Movement.ContinueGameWarp = cloned.ContinueGameWarp
		s.Movement.DynamicWarp = cloned.DynamicWarp
		s.Movement.LastHealLocation = cloned.LastHealLocation
		s.Movement.EscapeWarp = cloned.EscapeWarp
		s.Movement.SavedMusic = cloned.SavedMusic
		s.Movement.FlashLevel = cloned.FlashLevel
		LoadObjectEvents(&s.Movement.ObjectEvents, &cloned.ObjectEvents)
		s.Movement.Templates = cloned.ObjectEventTemplates
		s.Movement.TemplateCount = cloned.TemplateCount
		s.Movement.FollowerNPC = cloned.FollowerNPC
	}
	LoadPlayerParty(s.Party, &cloned.Party)
	if s.Storage != nil {
		*s.Storage = cloned.Storage
	}
	if s.Pokedex != nil {
		*s.Pokedex = cloned.Pokedex
	}
	if s.Daycare != nil {
		*s.Daycare = cloned.Daycare
	}
	LoadPlayerBag(s.Bag, b.Mail, &cloned.Bag, &cloned.Mail)
	s.Coins = cloned.Coins

	if s.Berries != nil {
		s.Berries.Trees = cloned.BerryTrees
		s.Berries.EnigmaBerry = cloned.EnigmaBerry
		s.Berries.JustPicked = make(map[constants.BerryTreeID]bool)
	}
	if s.Apricorns != nil && len(cloned.ApricornPickedBits) > 0 {
		s.Apricorns.PickedBits = cloned.ApricornPickedBits
	}
	if s.SecretBases != nil {
		s.SecretBases.Bases = cloned.SecretBases
	}
	if s.Wild != nil {
		s.Wild.Outbreak = cloned.Outbreak
	}
	if s.Social != nil {
		if cloned.Social.GameLanguage != 0 {
			s.Social.GameLanguage = cloned.Social.GameLanguage
		}
		if s.Social.EasyChat != nil {
			*s.Social.EasyChat = cloned.Social.EasyChat
		}
		if s.Social.OldMan != nil {
			*s.Social.OldMan = cloned.Social.OldMan
		}
		if s.Social.Lilycove != nil {
			*s.Social.Lilycove = cloned.Social.Lilycove
		}
		if s.Social.MatchCall != nil {
			*s.Social.MatchCall = cloned.Social.MatchCall
		}
		if s.Social.TV != nil {
			*s.Social.TV = cloned.Social.TV
		}
		if s.Social.Trends != nil {
			*s.Social.Trends = cloned.Social.Trends
		}
		if s.Social.MysteryGift != nil {
			*s.Social.MysteryGift = cloned.Social.MysteryGift
		}
		if s.Social.RecordMixGift != nil {
			*s.Social.RecordMixGift = cloned.Social.RecordMixGift
		}
		if s.Social.Apprentices != nil {
			*s.Social.Apprentices = cloned.Social.Apprentices
		}
		if s.Social.RankingHall != nil {
			*s.Social.RankingHall = cloned.Social.RankingHall
		}
	}
	if s.MiningPlaces != nil {
		s.MiningPlaces.Mask = cloned.MiningPlacesMask
	}
	s.BerryCrushRec = cloned.BerryCrushRec
	s.BerryPickRec = cloned.BerryPickRec
	s.PokeJumpRec = cloned.PokeJumpRec

	// Asegurar que WorldState.EncryptionKey quede en 0 (XOR en memoria descartado).
	if s.State != nil {
		s.State.EncryptionKey = 0
	}
}
