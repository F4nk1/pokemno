// PBH Ref: include/egg_hatch.h, src/egg_hatch.c
// Nota de portado ([mixto-grafico]): toda la animación de eclosión (sprites del huevo, fragmentos,
// ventanas, fade, música y naming screen) pertenece al cliente y se descarta; aquí se porta la
// lógica autoritativa de velocidad de eclosión y conversión del Huevo a Pokémon nacido.
package breeding

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/text"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
)

// GetEggCyclesToSubtract devuelve 2 si algún Pokémon no-huevo del equipo tiene Escudo Magma,
// Cuerpo Llama o Combustible, o 1 en caso contrario (PBH: GetEggCyclesToSubtract).
func GetEggCyclesToSubtract(party []entity.Pokemon, partyCount int, snap *catalog.CatalogSnapshot) uint8 {
	limit := min(partyCount, len(party))
	for i := 0; i < limit; i++ {
		if !party[i].Box.IsEgg {
			ability := entity.GetMonAbility(snap, &party[i])
			if ability == constants.AbilityMagmaArmor ||
				ability == constants.AbilityFlameBody ||
				ability == constants.AbilitySteamEngine {
				return 2
			}
		}
	}
	return 1
}

// CreateHatchedMon reconstruye el Pokémon nacido a partir de los datos del Huevo preservando
// movimientos, IVs, metGame, markings, Pokérus, encuentro fatídico y Poké Ball (PBH: CreateHatchedMon).
func CreateHatchedMon(r *rng.RNG, egg *entity.Pokemon, snap *catalog.CatalogSnapshot, createCtx entity.CreateContext) {
	if egg == nil {
		return
	}
	species := egg.Box.EffectiveSpecies()
	moves := egg.Box.Moves
	personality := egg.Box.Personality
	ivs := egg.Box.IVs
	gameMet := egg.Box.MetGame
	markings := egg.Box.Markings
	pokerus := egg.Box.Pokerus
	isModernFatefulEncounter := egg.Box.ModernFatefulEncounter
	ball := egg.Box.Pokeball

	var temp entity.Pokemon
	hatchLevel := constants.EggHatchLevel(createCtx.PokemonCfg.EggHatchLevel)
	entity.CreateMonWithIVs(r, snap, createCtx, &temp, species, hatchLevel, personality, entity.OTIDPlayerID(), constants.UseRandomIVs)

	temp.Box.Moves = moves
	temp.Box.IVs = ivs
	temp.Box.Language = createCtx.GameLanguage
	temp.Box.MetGame = gameMet
	temp.Box.Markings = markings
	temp.Box.Friendship = 120
	temp.Box.Pokerus = pokerus
	temp.Box.ModernFatefulEncounter = isModernFatefulEncounter
	temp.Box.Pokeball = ball

	*egg = temp
}

// HatchEggInParty eclosiona el Huevo in-place: reconstruye el Pokémon, desactiva IsEgg
// (en PBH se pasa 0x46 a un bitfield de 1 bit: 0x46 & 1 == 0), restablece el nombre a la especie,
// registra en Pokédex, fija MetLevel = 0 y MetLocation actual, restaura PP y recalcula estadísticas
// (PBH: AddHatchedMonToParty / ScriptHatchMon).
func HatchEggInParty(
	r *rng.RNG,
	mon *entity.Pokemon,
	snap *catalog.CatalogSnapshot,
	createCtx entity.CreateContext,
	onPokedexUpdate func(natDex constants.NationalDexOrder),
) {
	if mon == nil {
		return
	}
	CreateHatchedMon(r, mon, snap, createCtx)
	mon.Box.IsEgg = false

	species := mon.Box.EffectiveSpecies()
	mon.Box.Nickname = entity.GetSpeciesName(snap, species)

	if onPokedexUpdate != nil {
		onPokedexUpdate(entity.SpeciesToNationalPokedexNum(snap, species))
	}

	// MetLevel = 0 indica "eclosionado en" en la pantalla de resumen.
	mon.Box.MetLevel = 0
	mon.Box.MetLocation = createCtx.MetLocation

	entity.MonRestorePP(mon, snap)
	entity.CalculateMonStats(mon, snap, createCtx.BattleCfg)
}

// DaycareMailReceivedInfo resume los textos para notificar que un Pokémon en Guardería recibió una carta
// de otro jugador tras Mezcla de Récords (PBH: _CheckDaycareMonReceivedMail en src/egg_hatch.c:440-461).
type DaycareMailReceivedInfo struct {
	Received     bool
	MonNickname  string
	OTName       string
	MailMonName  string
	GameLanguage constants.Language
	MonLanguage  constants.Language
}

// CheckDaycareMonReceivedMail comprueba si daycare.Mons[daycareID] conserva una Carta cuyo remitente
// o mote difiere del propietario actual (PBH: CheckDaycareMonReceivedMail en src/egg_hatch.c:440-461).
func CheckDaycareMonReceivedMail(daycare *DayCare, daycareID int, playerName string) DaycareMailReceivedInfo {
	if daycare == nil || daycareID < 0 || daycareID >= constants.DaycareMonCount {
		return DaycareMailReceivedInfo{}
	}
	dm := &daycare.Mons[daycareID]
	nickname := GetBoxMonNickname(&dm.Mon)
	if dm.Mail.Message.ItemID != constants.ItemNone &&
		(text.StringCompare(nickname, dm.Mail.MonName) != 0 || text.StringCompare(playerName, dm.Mail.OTName) != 0) {
		return DaycareMailReceivedInfo{
			Received:     true,
			MonNickname:  nickname,
			OTName:       dm.Mail.OTName,
			MailMonName:  dm.Mail.MonName,
			GameLanguage: dm.Mail.GameLanguage,
			MonLanguage:  dm.Mail.MonLanguage,
		}
	}
	return DaycareMailReceivedInfo{}
}
