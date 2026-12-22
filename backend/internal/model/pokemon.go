package model

import "time"

type PokemonMove struct {
	PokemonID string `json:"pokemonId"`
	Slot      int    `json:"slot"`
	MoveID    string `json:"moveId"`
	PP        int    `json:"pp"`
	MaxPP     int    `json:"maxPp"`
	PPUps     int    `json:"ppUps"`
}

type PokemonInstance struct {
	ID            string        `json:"id"`
	CharacterID   string        `json:"characterId"`
	SpeciesID     int           `json:"speciesId"`
	FormID        *string       `json:"formId,omitempty"`
	Nickname      string        `json:"nickname"`
	Level         int           `json:"level"`
	Exp           int           `json:"exp"`
	HP            int           `json:"hp"`
	MaxHP         int           `json:"maxHp"`
	Friendship    int           `json:"friendship"`
	IVHP          int           `json:"ivHp"`
	IVAtk         int           `json:"ivAtk"`
	IVDef         int           `json:"ivDef"`
	IVSpAtk       int           `json:"ivSpAtk"`
	IVSpDef       int           `json:"ivSpDef"`
	IVSpd         int           `json:"ivSpd"`
	EVHP          int           `json:"evHp"`
	EVAtk         int           `json:"evAtk"`
	EVDef         int           `json:"evDef"`
	EVSpAtk       int           `json:"evSpAtk"`
	EVSpDef       int           `json:"evSpDef"`
	EVSpd         int           `json:"evSpd"`
	AbilityID     string        `json:"abilityId"`
	AbilitySlot   int           `json:"abilitySlot"`
	Nature        string        `json:"nature"`
	Gender        string        `json:"gender"`
	IsShiny       bool          `json:"isShiny"`
	Status        string        `json:"status"`
	HeldItemID    *string       `json:"heldItemId,omitempty"`
	BallItemID    string        `json:"ballItemId"`
	OTCharacterID *string       `json:"otCharacterId,omitempty"`
	OTName        string        `json:"otName"`
	MetLevel      int           `json:"metLevel"`
	Location      string        `json:"location"`
	BoxIndex      int           `json:"boxIndex"`
	SlotIndex     int           `json:"slotIndex"`
	CaughtMapID   *string       `json:"caughtMapId,omitempty"`
	Moves         []PokemonMove `json:"moves,omitempty"`
	MetAt         time.Time     `json:"metAt"`
	DeadAt        *time.Time    `json:"deadAt,omitempty"`
	DeathMapID    *string       `json:"deathMapId,omitempty"`
	DeathCause    *string       `json:"deathCause,omitempty"`
	UpdatedAt     time.Time     `json:"updatedAt"`
}
