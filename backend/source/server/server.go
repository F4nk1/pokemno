package server

import (
	"context"
	"net/http"
	"time"

	"github.com/gorilla/mux"

	"github.com/F4nk1/pokemno/backend/source/auth"
	"github.com/F4nk1/pokemno/backend/source/common"
	"github.com/F4nk1/pokemno/backend/source/config"
	"github.com/F4nk1/pokemno/backend/source/gamedata"
	"github.com/F4nk1/pokemno/backend/source/middleware"
	"github.com/F4nk1/pokemno/backend/source/realtime"
	"github.com/F4nk1/pokemno/backend/source/service"
)

type Server struct {
	Handler   http.Handler
	Service   service.Service
	Catalog   *gamedata.Catalog
	Auth      *auth.Auth
	Hub       *realtime.Hub
	Config    *config.Config
	StartedAt time.Time
}

func NewServer(svc service.Service, cat *gamedata.Catalog, hub *realtime.Hub, cfg *config.Config) *Server {
	s := &Server{
		Service:   svc,
		Catalog:   cat,
		Auth:      auth.NewAuth(cfg.Server.AccessSecret, cfg.Server.RefreshSecret),
		Hub:       hub,
		Config:    cfg,
		StartedAt: time.Now(),
	}
	s.Handler = s.buildHandler()
	return s
}

func (s *Server) buildHandler() http.Handler {
	router := mux.NewRouter()

	router.HandleFunc("/health", s.health).Methods(http.MethodGet)
	router.HandleFunc("/metrics", s.metrics).Methods(http.MethodGet)
	router.HandleFunc("/ws", s.handleWS).Methods(http.MethodGet)

	api := router.PathPrefix("/api/v1").Subrouter()

	// Public auth routes with IP rate limiting (protects against brute force)
	authLimit := 60
	if !s.Config.IsDev() {
		authLimit = 20
	}
	authPublic := api.NewRoute().Subrouter()
	authPublic.Use(middleware.RateLimitByIP(authLimit))
	authPublic.HandleFunc("/register", s.register).Methods(http.MethodPost)
	authPublic.HandleFunc("/login", s.login).Methods(http.MethodPost)
	api.HandleFunc("/refresh", s.refreshToken).Methods(http.MethodPost)
	api.HandleFunc("/logout", s.logout).Methods(http.MethodPost)

	// Protected routes
	protected := api.NewRoute().Subrouter()
	protected.Use(middleware.Auth(s.Auth))

	protected.HandleFunc("/me", s.me).Methods(http.MethodGet)
	protected.HandleFunc("/rooms", s.listRooms).Methods(http.MethodGet)
	protected.HandleFunc("/rooms", s.createRoom).Methods(http.MethodPost)
	protected.HandleFunc("/rooms/{id}/join", s.joinRoom).Methods(http.MethodPost)
	protected.HandleFunc("/rooms/code/{code}/join", s.joinRoomByCode).Methods(http.MethodPost)

	var handler http.Handler = router
	handler = middleware.Logging(handler)
	handler = middleware.CorsWithOrigins(s.Config.Server.AllowedOrigins)(handler)
	handler = middleware.Correlation(handler)
	return handler
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.Service.Ping(ctx); err != nil {
		common.WriteErrorResponse(w, common.DATABASE_ERROR)
		return
	}
	common.WriteObjectResponse(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) metrics(w http.ResponseWriter, r *http.Request) {
	rooms, clients, battles, pvp := s.Hub.Stats()
	common.WriteObjectResponse(w, http.StatusOK, map[string]any{
		"uptimeSec":        int64(time.Since(s.StartedAt).Seconds()),
		"activeRooms":      rooms,
		"onlineClients":    clients,
		"activeBattles":    battles,
		"activePvpMatches": pvp,
		"speciesCount":     len(s.Catalog.SpeciesList),
		"mapsCount":        len(s.Catalog.Maps),
	})
}
