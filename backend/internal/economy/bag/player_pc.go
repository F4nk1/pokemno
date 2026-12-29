// PBH Ref: include/player_pc.h, src/player_pc.c
// Nota de portado ([mixto-grafico]): los menús del PC del cuarto/jugador, ventanas de lista y
// callbacks de lectura visual de GBA pertenecen al cliente y se descartan; aquí se portan las
// operaciones autoritativas del PC de objetos y del Buzón de Cartas (Mailbox).
package bag

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
)

var newGamePCItems = [1]ItemSlot{
	{ItemID: constants.ItemPotion, Quantity: 1},
}

// NewGamePCItems devuelve una copia de los objetos iniciales en el PC al comenzar partida
// (PBH: sNewGamePCItems en src/player_pc.c:221-225).
func NewGamePCItems() [1]ItemSlot {
	return newGamePCItems
}

// NewGameInitPCItems limpia PCItems e inserta los objetos iniciales (1 Poción; PBH: NewGameInitPCItems).
func NewGameInitPCItems(b *Bag) {
	if b == nil {
		return
	}
	b.PCItems = [constants.PCItemsCount]ItemSlot{}
	for _, entry := range newGamePCItems {
		if entry.ItemID == constants.ItemNone || entry.Quantity == 0 {
			break
		}
		if !b.AddPCItem(entry.ItemID, entry.Quantity) {
			break
		}
	}
}

// WithdrawPCItemToBag retira quantity unidades del slot pcSlot del PC hacia la mochila y compacta el PC
// (PBH: ItemStorage_DoItemWithdraw + ItemStorage_HandleRemoveItem en src/player_pc.c:1383-1454).
func WithdrawPCItemToBag(b *Bag, pcSlot uint8, quantity uint16, ctx BagContext) bool {
	if b == nil || int(pcSlot) >= constants.PCItemsCount || quantity == 0 {
		return false
	}
	slot := b.PCItems[pcSlot]
	if slot.ItemID == constants.ItemNone || slot.Quantity < quantity {
		return false
	}
	if !b.AddItem(slot.ItemID, quantity, ctx) {
		return false
	}
	return b.RemovePCItem(pcSlot, quantity)
}

// TossPCItem descarta quantity unidades del slot pcSlot del PC, rechazando objetos con Importance != 0
// (PBH: ItemStorage_DoItemToss + ItemStorage_TossItemYes en src/player_pc.c:1408-1454).
func TossPCItem(b *Bag, pcSlot uint8, quantity uint16, snap *catalog.CatalogSnapshot) bool {
	if b == nil || int(pcSlot) >= constants.PCItemsCount || quantity == 0 {
		return false
	}
	slot := b.PCItems[pcSlot]
	if slot.ItemID == constants.ItemNone || slot.Quantity < quantity {
		return false
	}
	if GetItemImportance(snap, slot.ItemID) != 0 {
		return false
	}
	return b.RemovePCItem(pcSlot, quantity)
}

// --- Buzón de Cartas del PC (PBH: Mailbox_* en src/player_pc.c:663-880) ---

// GetMailboxMailCount cuenta cuántas Cartas hay guardadas en la sección PC [PartySize..MailCount-1]
// (PBH: GetMailboxMailCount en src/player_pc.c:663-672).
func GetMailboxMailCount(ms *entity.MailStorage) uint8 {
	if ms == nil {
		return 0
	}
	var count uint8
	for i := constants.PartySize; i < constants.MailCount; i++ {
		if ms[i].ItemID != constants.ItemNone {
			count++
		}
	}
	return count
}

// CompactMailboxMailList desplaza todas las Cartas ocupadas del Buzón hacia el inicio de [PartySize..MailCount-1]
// (PBH: Mailbox_CompactMailList en src/player_pc.c:674-687).
func CompactMailboxMailList(ms *entity.MailStorage) {
	if ms == nil {
		return
	}
	for i := constants.PartySize; i < constants.MailCount-1; i++ {
		for j := i + 1; j < constants.MailCount; j++ {
			if ms[i].ItemID == constants.ItemNone {
				ms[i], ms[j] = ms[j], ms[i]
			}
		}
	}
}

// MoveMailboxMailToBag devuelve la Carta en mailboxIdx (0..MailCount-PartySize-1) a la mochila como objeto vacío,
// limpia su contenido y compacta el Buzón (PBH: Mailbox_DoMailMoveToBag en src/player_pc.c:856-871).
func MoveMailboxMailToBag(b *Bag, ms *entity.MailStorage, mailboxIdx uint8, ctx BagContext) bool {
	if b == nil || ms == nil {
		return false
	}
	slot := int(constants.PartySize) + int(mailboxIdx)
	if slot < constants.PartySize || slot >= constants.MailCount {
		return false
	}
	mail := &ms[slot]
	if mail.ItemID == constants.ItemNone {
		return false
	}
	if !b.AddItem(mail.ItemID, 1, ctx) {
		return false
	}
	entity.ClearMail(mail)
	CompactMailboxMailList(ms)
	return true
}

// GiveMailboxMailToMon equipa la Carta almacenada en mailboxIdx a un Pokémon del equipo sin objeto equipado,
// liberando el slot del Buzón y compactándolo (PBH: Mailbox_Give en src/player_pc.c:878-940).
func GiveMailboxMailToMon(
	ms *entity.MailStorage,
	mailboxIdx uint8,
	mon *entity.Pokemon,
	playerName string,
	playerTrainerID [constants.TrainerIDLength]uint8,
) bool {
	if ms == nil || mon == nil || mon.Box.EffectiveSpecies() == constants.SpeciesNone || mon.Box.IsEggOrBadEgg() {
		return false
	}
	if mon.Box.HeldItem != constants.ItemNone {
		return false
	}
	slot := int(constants.PartySize) + int(mailboxIdx)
	if slot < constants.PartySize || slot >= constants.MailCount {
		return false
	}
	mail := ms[slot]
	if mail.ItemID == constants.ItemNone {
		return false
	}
	if entity.GiveMailToMon(ms, mon, mail, playerName, playerTrainerID) == constants.MailNone {
		return false
	}
	entity.ClearMail(&ms[slot])
	CompactMailboxMailList(ms)
	return true
}
