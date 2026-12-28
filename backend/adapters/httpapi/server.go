package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/dirzaaulia/yomiru/backend/ports"
)

// Server exposes lightweight operational and playback resolution endpoints.
type Server struct {
	repo       ports.Repository
	adminToken string
	onSync     func(ctx context.Context) error
	onDiscover func(ctx context.Context) error
	mux        *http.ServeMux
}

func NewServer(repo ports.Repository, adminToken string, onSync func(ctx context.Context) error) *Server {
	s := &Server{
		repo:       repo,
		adminToken: adminToken,
		onSync:     onSync,
		mux:        http.NewServeMux(),
	}
	s.routes()
	return s
}

func (s *Server) SetDiscoverHandler(fn func(ctx context.Context) error) {
	s.onDiscover = fn
}

func (s *Server) Handler() http.Handler {
	return withCORS(s.mux)
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /health", s.handleHealth)
	s.mux.HandleFunc("GET /v1/catalog", s.handleCatalog)
	s.mux.HandleFunc("GET /v1/episodes/{anilistID}", s.handleEpisodes)
	s.mux.HandleFunc("GET /v1/playback/{anilistID}/{episode}", s.handlePlayback)
	s.mux.HandleFunc("GET /v1/admin/telemetry", s.requireAdmin(s.handleTelemetry))
	s.mux.HandleFunc("GET /v1/admin/channels", s.requireAdmin(s.handleChannels))
	s.mux.HandleFunc("GET /v1/admin/videos", s.requireAdmin(s.handleVideos))
	s.mux.HandleFunc("GET /v1/admin/events", s.requireAdmin(s.handleEvents))
	s.mux.HandleFunc("POST /v1/admin/sync", s.requireAdmin(s.handleSync))
	s.mux.HandleFunc("POST /v1/admin/discover", s.requireAdmin(s.handleDiscover))
	s.mux.HandleFunc("GET /websub", s.handleWebSubVerify)
	s.mux.HandleFunc("POST /websub", s.handleWebSubPush)
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "yomiru-daemon"})
}

func (s *Server) handleCatalog(w http.ResponseWriter, r *http.Request) {
	country := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("country")))
	if country == "" {
		country = "ID"
	}
	filter := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("filter")))
	if filter == "" {
		filter = "all"
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	rows, err := s.repo.GetCatalogForCountry(r.Context(), country, filter, limit, offset)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "catalog lookup failed"})
		return
	}
	writeJSON(w, http.StatusOK, rows)
}

func (s *Server) handleEpisodes(w http.ResponseWriter, r *http.Request) {
	anilistID, err := strconv.Atoi(r.PathValue("anilistID"))
	if err != nil || anilistID <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid anilist_id"})
		return
	}
	country := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("country")))
	if country == "" {
		country = "ID"
	}
	rows, err := s.repo.GetEpisodesForCountry(r.Context(), anilistID, country)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "episodes lookup failed"})
		return
	}
	writeJSON(w, http.StatusOK, rows)
}

func (s *Server) handlePlayback(w http.ResponseWriter, r *http.Request) {
	anilistID, err := strconv.Atoi(r.PathValue("anilistID"))
	if err != nil || anilistID <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid anilist_id"})
		return
	}
	episode, err := strconv.Atoi(r.PathValue("episode"))
	if err != nil || episode < 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid episode"})
		return
	}
	country := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("country")))
	if country == "" {
		country = "ID"
	}
	videos, err := s.repo.ResolvePlayableVideos(r.Context(), anilistID, episode, country)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "lookup failed"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"anilist_id": anilistID,
		"episode":    episode,
		"country":    country,
		"videos":     videos,
	})
}

func (s *Server) handleTelemetry(w http.ResponseWriter, r *http.Request) {
	snap, err := s.repo.GetTelemetrySnapshot(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "telemetry failed"})
		return
	}
	writeJSON(w, http.StatusOK, snap)
}

func (s *Server) handleSync(w http.ResponseWriter, r *http.Request) {
	if s.onSync == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "sync handler not wired"})
		return
	}
	go func() {
		_ = s.onSync(context.Background())
	}()
	writeJSON(w, http.StatusAccepted, map[string]string{"status": "triggered"})
}

func (s *Server) handleDiscover(w http.ResponseWriter, _ *http.Request) {
	if s.onDiscover == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "discover handler not wired"})
		return
	}
	go func() {
		_ = s.onDiscover(context.Background())
	}()
	writeJSON(w, http.StatusAccepted, map[string]string{"status": "discover_triggered"})
}

func (s *Server) handleChannels(w http.ResponseWriter, r *http.Request) {
	channels, err := s.repo.GetChannelStatsAdmin(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "channels lookup failed"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"channels": channels, "count": len(channels)})
}

func (s *Server) handleVideos(w http.ResponseWriter, r *http.Request) {
	statusFilter := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("status")))
	channelID := strings.TrimSpace(r.URL.Query().Get("channel"))
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if offset < 0 {
		offset = 0
	}
	videos, total, err := s.repo.ListVideosAdmin(r.Context(), statusFilter, channelID, query, limit, offset)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "videos lookup failed"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"videos": videos,
		"count":  len(videos),
		"total":  total,
		"offset": offset,
		"limit":  limit,
	})
}

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	events, err := s.repo.ListRecentEvents(r.Context(), limit)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "events lookup failed"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"events": events, "count": len(events)})
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Admin-Token")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) handleWebSubVerify(w http.ResponseWriter, r *http.Request) {
	challenge := r.URL.Query().Get("hub.challenge")
	if challenge == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(challenge))
}

func (s *Server) handleWebSubPush(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusAccepted)
}

func (s *Server) requireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.adminToken == "" {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "admin api disabled"})
			return
		}
		got := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if got == "" {
			got = r.Header.Get("X-Admin-Token")
		}
		if got != s.adminToken {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			return
		}
		next(w, r)
	}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
