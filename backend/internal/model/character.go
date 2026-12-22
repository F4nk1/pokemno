package model

import "time"

type AvatarStyle struct {
	Base   string `json:"base"` // "brendan" | "may"
	Skin   int    `json:"skin"`
	Hair   int    `json:"hair"`
	Outfit int    `json:"outfit"`
	Accent int    `json:"accent"`
	Pants  int    `json:"pants"`
}

func DefaultAvatarStyle() AvatarStyle {
	return AvatarStyle{Base: "brendan"}
}

type InventoryItem struct {
	ItemID   string `json:"itemId"`
	Quantity int    `json:"quantity"`
}

type Badge struct {
	BadgeID string `json:"badgeId"`
	Name    string `json:"name"`
}

type PokedexEntry struct {
	SpeciesID   int  `json:"speciesId"`
	Seen        bool `json:"seen"`
	Caught      bool `json:"caught"`
	ShinyCaught bool `json:"shinyCaught"`
}

type ChatMessage struct {
	UserID   string    `json:"userId"`
	Username string    `json:"username"`
	Text     string    `json:"text"`
	TS       time.Time `json:"ts"`
}

type FeedEvent struct {
	EventType string    `json:"eventType"`
	Message   string    `json:"message"`
	TS        time.Time `json:"ts"`
}

type Character struct {
	ID               string      `json:"id"`
	UserID           string      `json:"userId"`
	RoomID           string      `json:"roomId"`
	AvatarStyle      AvatarStyle `json:"avatarStyle"`
	MapID            string      `json:"mapId"`
	X                int         `json:"x"`
	Y                int         `json:"y"`
	Facing           string      `json:"facing"`
	Surfing          bool        `json:"surfing"`
	Biking           bool        `json:"biking"`
	RepelSteps       int         `json:"repelSteps"`
	RepelItemID      *string     `json:"repelItemId,omitempty"`
	EscapeMapID      *string     `json:"escapeMapId,omitempty"`
	EscapeX          *int        `json:"escapeX,omitempty"`
	EscapeY          *int        `json:"escapeY,omitempty"`
	RegisteredItemID *string     `json:"registeredItemId,omitempty"`
	PlayTimeSeconds  int         `json:"playTimeSeconds"`
	Money            int         `json:"money"`
	HasStarter       bool        `json:"hasStarter"`
	RespawnMapID     string      `json:"respawnMapId"`
	RespawnX         int         `json:"respawnX"`
	RespawnY         int         `json:"respawnY"`
	UpdatedAt        time.Time   `json:"updatedAt"`
}
