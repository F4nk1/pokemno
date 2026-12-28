// PBH Ref: include/global.h (struct Mail), include/mail.h, src/mail_data.c, src/pokemon_icon.c (GetUnownLetterByPersonality)
// Nota de portado: movido desde [P06] economy/bag a [P05] mon/entity porque src/mail_data.c
// no tiene ninguna dependencia de bolsa/economía y es requerido por daycare.go, egg_hatch.go,
// storage_system.go y party.go sin introducir ciclos en el DAG.
package entity

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/text"
)

// UnownMailOffset es el desplazamiento usado al codificar la letra de Unown en Mail.Species
// (PBH: #define UNOWN_OFFSET 30000 en src/mail_data.c:9).
const UnownMailOffset uint16 = 30000

// Mail almacena el contenido de una Carta equipada o guardada en el PC (PBH: struct Mail en include/global.h:840-847).
type Mail struct {
	Words      [constants.MailWordsCount]constants.ECWord
	PlayerName string
	TrainerID  [constants.TrainerIDLength]uint8
	Species    uint16
	ItemID     constants.Item
}

// MailStorage representa el almacén de cartas del jugador:
// slots [0..PartySize-1] para el equipo activo y [PartySize..MailCount-1] para el PC
// (PBH: gSaveBlock1Ptr->mail[MAIL_COUNT]).
type MailStorage [constants.MailCount]Mail

// ClearAll limpia todos los slots de cartas del almacén (PBH: ClearAllMail).
func (ms *MailStorage) ClearAll() {
	if ms == nil {
		return
	}
	for i := 0; i < constants.MailCount; i++ {
		ClearMail(&ms[i])
	}
}

// ClearMail reinicia una estructura Mail a su estado vacío canónico de PBH (PBH: ClearMail).
func ClearMail(mail *Mail) {
	if mail == nil {
		return
	}
	for i := 0; i < constants.MailWordsCount; i++ {
		mail.Words[i] = constants.ECEmptyWord
	}
	mail.PlayerName = ""
	mail.TrainerID = [constants.TrainerIDLength]uint8{}
	mail.Species = uint16(constants.SpeciesBulbasaur)
	mail.ItemID = constants.ItemNone
}

// ItemIsMail indica si itemID corresponde a uno de los 12 tipos de Carta (PBH: ItemIsMail / IS_ITEM_MAIL).
func ItemIsMail(itemID constants.Item) bool {
	switch itemID {
	case constants.ItemOrangeMail,
		constants.ItemHarborMail,
		constants.ItemGlitterMail,
		constants.ItemMechMail,
		constants.ItemWoodMail,
		constants.ItemWaveMail,
		constants.ItemBeadMail,
		constants.ItemShadowMail,
		constants.ItemTropicMail,
		constants.ItemDreamMail,
		constants.ItemFabMail,
		constants.ItemRetroMail:
		return true
	default:
		return false
	}
}

// MonHasMail devuelve true si mon lleva equipada una Carta con índice de slot válido (PBH: MonHasMail).
func MonHasMail(mon *Pokemon) bool {
	if mon == nil {
		return false
	}
	return ItemIsMail(mon.Box.HeldItem) && mon.Mail != constants.MailNone
}

// GetUnownLetterByPersonality devuelve 0 si personality == 0 o GET_UNOWN_LETTER(personality)
// (PBH: GetUnownLetterByPersonality rescatado de src/pokemon_icon.c:215-221).
func GetUnownLetterByPersonality(personality uint32) uint16 {
	if personality == 0 {
		return 0
	}
	return uint16(GetUnownLetter(personality))
}

// SpeciesToMailSpecies codifica la especie para el icono de Carta, sumando UnownMailOffset
// si se trata de Unown (PBH: SpeciesToMailSpecies).
func SpeciesToMailSpecies(species constants.SpeciesID, personality uint32) uint16 {
	if species == constants.SpeciesUnown {
		return GetUnownLetterByPersonality(personality) + UnownMailOffset
	}
	return uint16(species)
}

// MailSpeciesToSpecies decodifica el campo Mail.Species devolviendo la especie real y,
// en caso de Unown, su índice de letra (PBH: MailSpeciesToSpecies).
func MailSpeciesToSpecies(mailSpecies uint16) (species constants.SpeciesID, unownLetter uint16) {
	if mailSpecies >= UnownMailOffset && mailSpecies < UnownMailOffset+uint16(NumUnownForms) {
		return constants.SpeciesUnown, mailSpecies - UnownMailOffset
	}
	return constants.SpeciesID(mailSpecies), 0
}

// GiveMailToMonByItemID busca un slot libre en los primeros PartySize slots del almacén,
// inicializa la carta con los datos del jugador y el Pokémon y la equipa a mon
// (PBH: GiveMailToMonByItemId en src/mail_data.c:45-81).
func GiveMailToMonByItemID(
	storage *MailStorage,
	mon *Pokemon,
	itemID constants.Item,
	playerName string,
	playerTrainerID [constants.TrainerIDLength]uint8,
) uint8 {
	if storage == nil || mon == nil {
		return constants.MailNone
	}
	for id := uint8(0); id < constants.PartySize; id++ {
		if storage[id].ItemID == constants.ItemNone {
			for i := 0; i < constants.MailWordsCount; i++ {
				storage[id].Words[i] = constants.ECEmptyWord
			}
			storage[id].PlayerName = text.PadNameString(playerName, ' ')
			storage[id].TrainerID = playerTrainerID
			species := mon.Box.EffectiveSpecies()
			storage[id].Species = SpeciesToMailSpecies(species, mon.Box.Personality)
			storage[id].ItemID = itemID
			mon.Mail = id
			mon.Box.HeldItem = itemID
			return id
		}
	}
	return constants.MailNone
}

// GiveMailToMon asigna una Carta existente a mon ocupando un slot libre del equipo en storage
// (PBH: GiveMailToMon en src/mail_data.c:110-129).
func GiveMailToMon(
	storage *MailStorage,
	mon *Pokemon,
	mail Mail,
	playerName string,
	playerTrainerID [constants.TrainerIDLength]uint8,
) uint8 {
	if storage == nil || mon == nil {
		return constants.MailNone
	}
	itemID := mail.ItemID
	mailID := GiveMailToMonByItemID(storage, mon, itemID, playerName, playerTrainerID)
	if mailID == constants.MailNone {
		return constants.MailNone
	}
	storage[mailID] = mail
	mon.Mail = mailID
	mon.Box.HeldItem = itemID
	return mailID
}

// TakeMailFromMon retira la Carta de mon y libera su slot en storage (PBH: TakeMailFromMon).
func TakeMailFromMon(storage *MailStorage, mon *Pokemon) {
	if storage == nil || mon == nil {
		return
	}
	if MonHasMail(mon) {
		mailID := mon.Mail
		if int(mailID) < len(storage) {
			storage[mailID].ItemID = constants.ItemNone
		}
		mon.Mail = constants.MailNone
		mon.Box.HeldItem = constants.ItemNone
	}
}

// ClearMailItemID libera un slot de carta poniendo su ItemID a ItemNone (PBH: ClearMailItemId).
func ClearMailItemID(storage *MailStorage, mailID uint8) {
	if storage != nil && int(mailID) < len(storage) {
		storage[mailID].ItemID = constants.ItemNone
	}
}

// SaveMailToPC guarda una Carta en el primer hueco libre de la sección PC [PartySize..MailCount-1]
// (PBH: SaveMailToPC en src/mail_data.c:153-164).
func SaveMailToPC(storage *MailStorage, mail Mail) uint8 {
	if storage == nil {
		return constants.MailNone
	}
	for i := uint8(constants.PartySize); i < constants.MailCount; i++ {
		if storage[i].ItemID == constants.ItemNone {
			storage[i] = mail
			return i
		}
	}
	return constants.MailNone
}

// TakeMailFromMonAndSave mueve la Carta equipada de mon al PC y limpia el equipamiento del Pokémon
// (PBH: TakeMailFromMonAndSave en src/mail_data.c:166-184).
func TakeMailFromMonAndSave(storage *MailStorage, mon *Pokemon) uint8 {
	if storage == nil || mon == nil || int(mon.Mail) >= len(storage) {
		return constants.MailNone
	}
	mailID := mon.Mail
	newMailID := SaveMailToPC(storage, storage[mailID])
	if newMailID != constants.MailNone {
		storage[mailID].ItemID = constants.ItemNone
		mon.Mail = constants.MailNone
		mon.Box.HeldItem = constants.ItemNone
	}
	return newMailID
}
