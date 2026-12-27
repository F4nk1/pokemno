// PBH Ref: include/constants/item_effects.h
package constants

// ItemEffectField0 representa las máscaras de bits del campo 0 de efecto de objeto.
type ItemEffectField0 uint8

const (
	Item0DireHit     ItemEffectField0 = 0x30 // Works the same way as the move Focus Energy.
	Item0SacredAsh   ItemEffectField0 = 0x40
	Item0Infatuation ItemEffectField0 = 0x80
)

// ItemEffectField1 representa los identificadores de stat del campo 1 de efecto de objeto (X-Items).
type ItemEffectField1 uint8

const (
	Item1XAttack   = ItemEffectField1(StatAtk)
	Item1XDefense  = ItemEffectField1(StatDef)
	Item1XSpeed    = ItemEffectField1(StatSpeed)
	Item1XSpAtk    = ItemEffectField1(StatSpAtk)
	Item1XSpDef    = ItemEffectField1(StatSpDef)
	Item1XAccuracy = ItemEffectField1(StatAcc)
)

// ItemEffectField3 representa las máscaras de bits del campo 3 de efecto de objeto.
type ItemEffectField3 uint8

const (
	Item3Confusion ItemEffectField3 = 0x01
	Item3Paralysis ItemEffectField3 = 0x02
	Item3Freeze    ItemEffectField3 = 0x04
	Item3Burn      ItemEffectField3 = 0x08
	Item3Poison    ItemEffectField3 = 0x10
	Item3Sleep     ItemEffectField3 = 0x20
	Item3LevelUp   ItemEffectField3 = 0x40
	Item3GuardSpec ItemEffectField3 = 0x80 // Works the same way as the move Mist.

	Item3StatusAll = Item3Confusion | Item3Paralysis | Item3Freeze | Item3Burn | Item3Poison | Item3Sleep
)

// ItemEffectField4 representa las máscaras de bits del campo 4 de efecto de objeto.
type ItemEffectField4 uint8

const (
	Item4EVHP      ItemEffectField4 = 0x01
	Item4EVAtk     ItemEffectField4 = 0x02
	Item4HealHP    ItemEffectField4 = 0x04
	Item4HealPP    ItemEffectField4 = 0x08
	Item4HealPPOne ItemEffectField4 = 0x10
	Item4PPUp      ItemEffectField4 = 0x20
	Item4Revive    ItemEffectField4 = 0x40
	Item4EvoStone  ItemEffectField4 = 0x80
)

// ItemEffectField5 representa las máscaras de bits del campo 5 de efecto de objeto.
type ItemEffectField5 uint8

const (
	Item5EVDef          ItemEffectField5 = 0x01
	Item5EVSpeed        ItemEffectField5 = 0x02
	Item5EVSpDef        ItemEffectField5 = 0x04
	Item5EVSpAtk        ItemEffectField5 = 0x08
	Item5PPMax          ItemEffectField5 = 0x10
	Item5FriendshipLow  ItemEffectField5 = 0x20
	Item5FriendshipMid  ItemEffectField5 = 0x40
	Item5FriendshipHigh ItemEffectField5 = 0x80

	Item5FriendshipAll = Item5FriendshipLow | Item5FriendshipMid | Item5FriendshipHigh
)

// ItemEffectField10 representa las máscaras de bits del campo 10 de efecto de objeto.
type ItemEffectField10 uint8

const (
	Item10IsVitamin ItemEffectField10 = 0x01
)

// Fields 6 and onwards (except field 10) are item-specific arguments.
const ItemEffectArgStart = 6

// Special HP recovery amounts for Item4HealHP.
const (
	Item6HealHPFull    uint8 = 0xFF // ((u8) -1)
	Item6HealHPHalf    uint8 = 0xFE // ((u8) -2)
	Item6HealHPLvlUp   uint8 = 0xFD // ((u8) -3)
	Item6HealHPQuarter uint8 = 0xFC // ((u8) -4)
)

// Special PP recovery amounts for Item4HealPP.
const (
	Item6HealPPFull uint8 = 0x7F
)

// Amount of EV modified by Item4EVHP, Item4EVAtk, Item5EVDef, Item5EVSpeed, Item5EVSpDef and Item5EVSpAtk.
const (
	Item6AddEV      int8 = 10
	Item6SubtractEV int8 = -10
	Item6AddOneEV   int8 = 1
	Item6ResetEV    int8 = 0
)

// ItemEffectType is used for GetItemEffectType.
type ItemEffectType uint8

const (
	ItemEffectXItem ItemEffectType = iota
	ItemEffectRaiseLevel
	ItemEffectHealHP
	ItemEffectCurePoison
	ItemEffectCureSleep
	ItemEffectCureBurn
	ItemEffectCureFreezeFrostbite
	ItemEffectCureParalysis
	ItemEffectCureConfusion
	ItemEffectCureInfatuation
	ItemEffectSacredAsh
	ItemEffectCureAllStatus
	ItemEffectAtkEV
	ItemEffectHPEV
	ItemEffectSpAtkEV
	ItemEffectSpDefEV
	ItemEffectSpeedEV
	ItemEffectDefEV
	ItemEffectEvoStone
	ItemEffectPPUp
	ItemEffectPPMax
	ItemEffectHealPP
	ItemEffectNone
)

// Friendship bonuses for medicine and X-Items.
const (
	ItemFriendshipMapsecBonus = 1 // The amount of bonus friendship gained when an item is used on a Pokémon whose met location matches the current map section.
	ItemFriendshipLuxuryBonus = 1 // The amount of bonus friendship gained when a Pokémon is in the Luxury Ball.

	// Since X item stat increases are now handled by battle scripts, the friendship increase effect is now handled by the battle controller in HandleAction_UseItem.
	XItemFriendshipIncrease = 1   // The amount of friendship gained by using an X item on a Pokémon in battle.
	XItemMaxFriendship      = 200 // Friendship threshold at which Pokémon stop receiving a friendship increase from using X items on them in battle.
)