package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/google/uuid"
	"google.golang.org/protobuf/proto"

	"github.com/F4nk1/pokemno/backend/internal/battle"
	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/gamedata"
	"github.com/F4nk1/pokemno/backend/internal/model"
	pb "github.com/F4nk1/pokemno/backend/internal/proto"
	"github.com/F4nk1/pokemno/backend/internal/randomizer"
	"github.com/F4nk1/pokemno/backend/internal/realtime"
	"github.com/F4nk1/pokemno/backend/internal/service"
)

// memService implements service.Service in memory so we can run full binary-Protobuf
// 2-player WebSocket E2E tests against the real Server, Hub, Catalog, and Battle engine.
type memService struct {
	service.Service
	mu    sync.Mutex
	cat   *gamedata.Catalog
	room  *model.Room
	chars map[string]*model.Character
	party map[string][]model.PokemonInstance
	flags map[string]map[string]int
}

func newMemService(cat *gamedata.Catalog) *memService {
	rm := &model.Room{
		ID: "room-e2e", Code: "HOENN1", Name: "E2E Room", Seed: "E2ESEED",
		MaxPlayers: 10, Status: "open", Rules: model.DefaultRoomRules(),
	}
	return &memService{
		cat:   cat,
		room:  rm,
		chars: make(map[string]*model.Character),
		party: make(map[string][]model.PokemonInstance),
		flags: make(map[string]map[string]int),
	}
}

func (m *memService) Ping(ctx context.Context) error { return nil }
func (m *memService) JoinRoom(ctx context.Context, userId, roomId string) (*model.Room, *model.Character, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	ch, ok := m.chars[userId]
	if !ok {
		ch = &model.Character{
			ID: "char-" + userId, UserID: userId, RoomID: m.room.ID,
			MapID: "MAP_LITTLEROOT_TOWN", X: 10, Y: 9, Facing: "down",
			RespawnMapID: "MAP_LITTLEROOT_TOWN", RespawnX: 10, RespawnY: 9,
			Money: 3000, AvatarStyle: model.DefaultAvatarStyle(),
		}
		m.chars[userId] = ch
		m.flags[ch.ID] = map[string]int{}
	}
	cp := *ch
	return m.room, &cp, nil
}
func (m *memService) GetOrCreateStarters(ctx context.Context, room *model.Room, charId string) ([]randomizer.StarterOption, error) {
	return randomizer.GeneratePlayerStarters(m.cat, room.Seed, charId, room.Rules), nil
}
func (m *memService) ChooseStarter(ctx context.Context, room *model.Room, ch *model.Character, slot int) (*model.PokemonInstance, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	opts := randomizer.GeneratePlayerStarters(m.cat, room.Seed, ch.ID, room.Rules)
	sp := m.cat.SpeciesByID[opts[slot].SpeciesID]
	st := battle.ComputeStats(sp.BaseStats, 5)
	mvs := battle.BuildStartingMoves(m.cat, sp, 5)
	pmvs := make([]model.PokemonMove, 0, len(mvs))
	for _, mv := range mvs {
		pmvs = append(pmvs, model.PokemonMove{Slot: mv.Slot, MoveID: mv.MoveID, PP: mv.PP, MaxPP: mv.MaxPP})
	}
	mon := model.PokemonInstance{
		ID: uuid.NewString(), CharacterID: ch.ID, SpeciesID: sp.SpeciesID, Nickname: sp.Name,
		Level: 5, HP: st.MaxHP, MaxHP: st.MaxHP, AbilityID: firstAbility(sp.Abilities),
		Nature: "Seria", Gender: "male", Status: "none", Location: "party", SlotIndex: 0, Moves: pmvs,
	}
	ch.HasStarter = true
	m.party[ch.ID] = []model.PokemonInstance{mon}
	return &mon, nil
}
func (m *memService) ListParty(ctx context.Context, charId string) ([]model.PokemonInstance, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]model.PokemonInstance(nil), m.party[charId]...), nil
}
func (m *memService) SaveCharacterPosition(ctx context.Context, ch *model.Character) error { return nil }
func (m *memService) IsRouteLocked(ctx context.Context, charId, mapId string) (bool, error) {
	return false, nil
}
func (m *memService) ListItems(ctx context.Context, charId string) ([]model.InventoryItem, error) {
	return nil, nil
}
func (m *memService) ListBadges(ctx context.Context, charId string) ([]string, error) { return nil, nil }
func (m *memService) ListRecentChat(ctx context.Context, roomId string, limit int) ([]model.ChatMessage, error) {
	return nil, nil
}
func (m *memService) ListRecentFeed(ctx context.Context, roomId string, limit int) ([]model.FeedEvent, error) {
	return nil, nil
}
func (m *memService) ListFlags(ctx context.Context, charId string) (map[string]int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make(map[string]int)
	for k, v := range m.flags[charId] {
		out[k] = v
	}
	return out, nil
}
func (m *memService) SetFlag(ctx context.Context, charId, key string, value int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.flags[charId] == nil {
		m.flags[charId] = map[string]int{}
	}
	m.flags[charId][key] = value
	return nil
}
func (m *memService) SaveChatMessage(ctx context.Context, roomId, charId, channel, mapId, body string) error {
	return nil
}
func (m *memService) SaveFeedEvent(ctx context.Context, roomId, charId, kind, msg string) error {
	return nil
}

func sendEnv(t *testing.T, ctx context.Context, conn *websocket.Conn, env *pb.ClientEnvelope) {
	t.Helper()
	b, err := proto.Marshal(env)
	if err != nil {
		t.Fatalf("marshal client envelope: %v", err)
	}
	if err := conn.Write(ctx, websocket.MessageBinary, b); err != nil {
		t.Fatalf("ws write: %v", err)
	}
}

func readUntil(t *testing.T, ctx context.Context, conn *websocket.Conn, match func(*pb.ServerEnvelope) bool) *pb.ServerEnvelope {
	t.Helper()
	deadline, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	for {
		_, data, err := conn.Read(deadline)
		if err != nil {
			t.Fatalf("ws read failed while waiting for expected message: %v", err)
		}
		var env pb.ServerEnvelope
		if err := proto.Unmarshal(data, &env); err != nil {
			t.Fatalf("unmarshal server envelope: %v", err)
		}
		if match(&env) {
			return &env
		}
	}
}

func TestE2ETwoPlayerWebSocketMoveChatPvpAndMetrics(t *testing.T) {
	cat, err := gamedata.Load("../../data")
	if err != nil {
		t.Fatalf("load catalog: %v", err)
	}
	cfg := &config.Config{
		Server: config.Server{
			Env:            "development",
			AccessSecret:   "test-access-secret-1234567890",
			RefreshSecret:  "test-refresh-secret-1234567890",
			AllowedOrigins: []string{"*"},
		},
	}
	hub := realtime.NewHub()
	srv := NewServer(newMemService(cat), cat, hub, cfg)
	ts := httptest.NewServer(srv.Handler)
	defer ts.Close()
	defer hub.CloseAll()

	// 1. Verify /health and /metrics endpoints
	resp, err := http.Get(ts.URL + "/health")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("expected /health 200, got err=%v resp=%v", err, resp)
	}
	resp.Body.Close()

	tokPairA, _, err := srv.Auth.GenerateAuthToken("u1", "Bruno", "player")
	if err != nil {
		t.Fatalf("token A: %v", err)
	}
	tokA := tokPairA.AccessToken
	tokPairB, _, err := srv.Auth.GenerateAuthToken("u2", "Aura", "player")
	if err != nil {
		t.Fatalf("token B: %v", err)
	}
	tokB := tokPairB.AccessToken

	wsURL := "ws" + strings.TrimPrefix(ts.URL, "http") + "/ws?roomId=room-e2e&token="
	ctx := context.Background()

	cA, _, err := websocket.Dial(ctx, wsURL+tokA, nil)
	if err != nil {
		t.Fatalf("dial A: %v", err)
	}
	defer cA.Close(websocket.StatusNormalClosure, "done")
	wA := readUntil(t, ctx, cA, func(e *pb.ServerEnvelope) bool { return e.GetWelcome() != nil }).GetWelcome()
	if wA.MusicId == "" || wA.DayPhase == "" || len(wA.VisitedMaps) == 0 {
		t.Fatalf("Welcome missing dynamic metadata: music=%q day=%q visited=%v", wA.MusicId, wA.DayPhase, wA.VisitedMaps)
	}

	cB, _, err := websocket.Dial(ctx, wsURL+tokB, nil)
	if err != nil {
		t.Fatalf("dial B: %v", err)
	}
	defer cB.Close(websocket.StatusNormalClosure, "done")
	wB := readUntil(t, ctx, cB, func(e *pb.ServerEnvelope) bool { return e.GetWelcome() != nil }).GetWelcome()
	if wB.OnlineCount != 2 || len(wB.PlayersInMap) != 1 {
		t.Fatalf("expected 2 online and 1 peer in map, got online=%d peers=%d", wB.OnlineCount, len(wB.PlayersInMap))
	}

	// 2. Choose starters for both players
	sendEnv(t, ctx, cA, &pb.ClientEnvelope{Payload: &pb.ClientEnvelope_ChooseStarter{ChooseStarter: &pb.ChooseStarter{Slot: 0}}})
	readUntil(t, ctx, cA, func(e *pb.ServerEnvelope) bool { return e.GetStarterChosen() != nil })
	sendEnv(t, ctx, cB, &pb.ClientEnvelope{Payload: &pb.ClientEnvelope_ChooseStarter{ChooseStarter: &pb.ChooseStarter{Slot: 1}}})
	readUntil(t, ctx, cB, func(e *pb.ServerEnvelope) bool { return e.GetStarterChosen() != nil })

	// 3. Player A moves -> A gets MoveAck, B gets PlayerMoved
	sendEnv(t, ctx, cA, &pb.ClientEnvelope{Payload: &pb.ClientEnvelope_MoveStep{MoveStep: &pb.MoveStep{Seq: 1, Direction: pb.Direction_DIRECTION_DOWN}}})
	ack := readUntil(t, ctx, cA, func(e *pb.ServerEnvelope) bool { return e.GetMoveAck() != nil }).GetMoveAck()
	if !ack.Accepted || ack.Y != 10 {
		t.Fatalf("expected accepted MoveAck at y=10, got accepted=%v x=%d y=%d", ack.Accepted, ack.X, ack.Y)
	}
	moved := readUntil(t, ctx, cB, func(e *pb.ServerEnvelope) bool { return e.GetPlayerMoved() != nil && e.GetPlayerMoved().Player.Y == 10 }).GetPlayerMoved()
	if moved.Player.UserId != "u1" {
		t.Fatalf("unexpected PlayerMoved sender: %s", moved.Player.UserId)
	}

	// 4. Global Chat broadcast
	sendEnv(t, ctx, cA, &pb.ClientEnvelope{Payload: &pb.ClientEnvelope_SendChat{SendChat: &pb.SendChat{Text: "¡Hola Hoenn!"}}})
	chatB := readUntil(t, ctx, cB, func(e *pb.ServerEnvelope) bool { return e.GetChatBroadcast() != nil }).GetChatBroadcast()
	if chatB.Text != "¡Hola Hoenn!" {
		t.Fatalf("unexpected chat text: %q", chatB.Text)
	}

	// 5. Full PvP challenge -> accept -> BattleState -> turn -> forfeit
	sendEnv(t, ctx, cA, &pb.ClientEnvelope{Payload: &pb.ClientEnvelope_ChallengePvp{ChallengePvp: &pb.ChallengePvp{TargetUserId: "u2"}}})
	chal := readUntil(t, ctx, cB, func(e *pb.ServerEnvelope) bool { return e.GetPvpChallenge() != nil }).GetPvpChallenge()
	sendEnv(t, ctx, cB, &pb.ClientEnvelope{Payload: &pb.ClientEnvelope_RespondPvp{RespondPvp: &pb.RespondPvp{ChallengeId: chal.ChallengeId, Accept: true}}})
	bsA := readUntil(t, ctx, cA, func(e *pb.ServerEnvelope) bool { return e.GetBattleState() != nil }).GetBattleState()
	bsB := readUntil(t, ctx, cB, func(e *pb.ServerEnvelope) bool { return e.GetBattleState() != nil }).GetBattleState()
	if bsA.Kind != pb.BattleKind_BATTLE_KIND_PVP || bsA.TurnDeadlineSec != 60 || bsB.BattleId != bsA.BattleId {
		t.Fatalf("unexpected PvP BattleState: A=%+v B=%+v", bsA.BattleId, bsB.BattleId)
	}

	// Verify /metrics reports 2 online clients and 1 active PvP match!
	mResp, err := http.Get(ts.URL + "/metrics")
	if err != nil || mResp.StatusCode != 200 {
		t.Fatalf("expected /metrics 200, got %v", err)
	}
	var mData map[string]any
	_ = json.NewDecoder(mResp.Body).Decode(&mData)
	mResp.Body.Close()
	if int(mData["onlineClients"].(float64)) != 2 || int(mData["activePvpMatches"].(float64)) != 1 {
		t.Fatalf("unexpected /metrics payload: %+v", mData)
	}

	// Both players execute move slot 0 -> turn resolves cleanly!
	sendEnv(t, ctx, cA, &pb.ClientEnvelope{Payload: &pb.ClientEnvelope_BattleAction{BattleAction: &pb.BattleAction{
		BattleId: bsA.BattleId, Action: &pb.BattleAction_Move{Move: &pb.UseMove{Slot: 0}},
	}}})
	sendEnv(t, ctx, cB, &pb.ClientEnvelope{Payload: &pb.ClientEnvelope_BattleAction{BattleAction: &pb.BattleAction{
		BattleId: bsB.BattleId, Action: &pb.BattleAction_Move{Move: &pb.UseMove{Slot: 0}},
	}}})
	bsA2 := readUntil(t, ctx, cA, func(e *pb.ServerEnvelope) bool { return e.GetBattleState() != nil }).GetBattleState()
	if bsA2.Turn < 2 {
		t.Fatalf("expected PvP battle turn >= 2 after move resolution, got %d", bsA2.Turn)
	}
}
