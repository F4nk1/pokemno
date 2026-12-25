package service

import (
	"context"

	"github.com/F4nk1/pokemno/backend/internal/database"
	"github.com/F4nk1/pokemno/backend/internal/gamedata"
	"github.com/F4nk1/pokemno/backend/internal/model"
	"github.com/F4nk1/pokemno/backend/internal/randomizer"
)

type Service interface {
	// Health
	Ping(ctx context.Context) error

	// Auth & Sessions
	Register(ctx context.Context, username, password string) (*model.User, error)
	Login(ctx context.Context, username, password string) (*model.User, error)
	GetUser(ctx context.Context, id string) (*model.User, error)
	CreateSession(ctx context.Context, userId, refreshHash string, expiresAtUnix int64) error
	ValidateSession(ctx context.Context, refreshHash string) (*model.User, error)
	RevokeSession(ctx context.Context, refreshHash string) error

	// Rooms & Characters
	ListOpenRooms(ctx context.Context) ([]model.Room, error)
	CreateRoom(ctx context.Context, room *model.Room) (*model.Room, error)
	JoinRoom(ctx context.Context, userId, roomId string) (*model.Room, *model.Character, error)
	JoinRoomByCode(ctx context.Context, userId, code string) (*model.Room, *model.Character, error)

	// Gameplay
	GetOrCreateStarters(ctx context.Context, room *model.Room, characterId string) ([]randomizer.StarterOption, error)
	ChooseStarter(ctx context.Context, room *model.Room, ch *model.Character, slot int) (*model.PokemonInstance, error)
	ListParty(ctx context.Context, characterId string) ([]model.PokemonInstance, error)
	ListOwnedFamilyRoots(ctx context.Context, characterId string) (map[int]bool, error)
	SaveCharacterPosition(ctx context.Context, ch *model.Character) error
	SaveCharacterRepel(ctx context.Context, ch *model.Character) error
	IsRouteLocked(ctx context.Context, characterId, mapId string) (bool, error)
	LockRouteEncounter(ctx context.Context, characterId, mapId string, speciesId int, outcome string) error
	SaveCaughtPokemon(ctx context.Context, characterId, mapId string, mon *model.PokemonInstance) error
	SavePokemonBattleState(ctx context.Context, pokemonId string, hp int, status string, moves []model.PokemonMove) error
	SendToGraveyard(ctx context.Context, characterId, pokemonId string) error
	HealParty(ctx context.Context, characterId string) error
	UpdateAvatarStyle(ctx context.Context, ch *model.Character, style model.AvatarStyle) error
	ListItems(ctx context.Context, characterId string) ([]model.InventoryItem, error)
	ConsumeItem(ctx context.Context, characterId, itemId string, qty int) (bool, error)
	SavePokemonExpAndLevel(ctx context.Context, pokemonId string, exp, level, maxHP, hp int) error
	SavePokemonExpLevelAndEVs(ctx context.Context, pokemonId string, exp, level, maxHP, hp int, evs gamedata.BaseStats) error
	UpdatePokemonFriendship(ctx context.Context, pokemonId string, friendship int) error

	// Progression, PC, Pokédex & Social
	HasFlag(ctx context.Context, characterId, key string) (bool, error)
	SetFlag(ctx context.Context, characterId, key string, value int) error
	ListFlags(ctx context.Context, characterId string) (map[string]int, error)
	AwardBadge(ctx context.Context, characterId, badgeId string) (bool, error)
	ListBadges(ctx context.Context, characterId string) ([]string, error)
	AddMoney(ctx context.Context, ch *model.Character, delta int) error
	BuyShopItem(ctx context.Context, ch *model.Character, itemId string, qty, unitPrice int) (bool, error)
	SellShopItem(ctx context.Context, ch *model.Character, itemId string, qty, sellPrice int) (bool, error)
	HasItem(ctx context.Context, characterId, itemId string) (bool, error)
	SaveRespawnPoint(ctx context.Context, ch *model.Character, mapId string, x, y int) error
	ListPC(ctx context.Context, characterId string) ([]model.PokemonInstance, error)
	ListGraveyard(ctx context.Context, characterId string) ([]model.PokemonInstance, error)
	DepositToPC(ctx context.Context, characterId, pokemonId string) error
	WithdrawFromPC(ctx context.Context, characterId, pokemonId string) error
	RenamePokemon(ctx context.Context, characterId, pokemonId, nickname string) error
	ReleasePokemon(ctx context.Context, characterId, pokemonId string) error
	SwapPartySlots(ctx context.Context, characterId string, fromSlot, toSlot int) error
	GetPokedex(ctx context.Context, characterId string) ([]model.PokedexEntry, error)
	MarkPokedexSeen(ctx context.Context, characterId string, speciesId int) error
	EvolvePokemon(ctx context.Context, characterId, pokemonId string, oldSpeciesName string, newSpeciesId int, newName, newAbility string, isShiny bool, newMaxHP, newHP int) error
	LearnMove(ctx context.Context, pokemonId, moveId string, pp int) (bool, error)
	ReplaceMove(ctx context.Context, characterId, pokemonId string, slot int, moveId string, pp int) error
	SetHeldItem(ctx context.Context, characterId, pokemonId, itemId string) error
	EquipHeldItem(ctx context.Context, characterId, pokemonId, itemId string) error
	GrantItem(ctx context.Context, characterId, itemId string, qty int) error
	SaveChatMessage(ctx context.Context, roomId, characterId, channel, mapId, body string) error
	ListRecentChat(ctx context.Context, roomId string, limit int) ([]model.ChatMessage, error)
	SaveFeedEvent(ctx context.Context, roomId, characterId, kind, message string) error
	ListRecentFeed(ctx context.Context, roomId string, limit int) ([]model.FeedEvent, error)

	// Trades
	CreateTrade(ctx context.Context, roomId, initiatorCharId, partnerCharId string) (*model.Trade, error)
	GetTrade(ctx context.Context, tradeId string) (*model.Trade, error)
	UpdateTradeStatus(ctx context.Context, tradeId, status string) error
	SelectTradeMon(ctx context.Context, tradeId, charId, pokemonId string) (*model.Trade, error)
	ConfirmTrade(ctx context.Context, tradeId, charId string) (tr *model.Trade, completed bool, evolutions []string, err error)

	// Hall of Fame & PvP Records
	RecordPvpResult(ctx context.Context, roomId, playerACharId, playerBCharId, winnerCharId string, turns int, reason string) (string, error)
	RecordHallOfFame(ctx context.Context, roomId, characterId string, partySnapshotJSON string) (string, error)
}

type service struct {
	conn *database.Database
	cat  *gamedata.Catalog
}

func NewService(conn *database.Database, cat *gamedata.Catalog) Service {
	return &service{conn: conn, cat: cat}
}

func (s *service) Ping(ctx context.Context) error {
	return s.conn.Ping(ctx)
}
