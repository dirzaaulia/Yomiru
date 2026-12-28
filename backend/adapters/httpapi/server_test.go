package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/dirzaaulia/yomiru/backend/domain"
	"github.com/dirzaaulia/yomiru/backend/ports"
)

type stubRepo struct{}

func (stubRepo) ListActiveChannels(context.Context) ([]domain.OfficialChannel, error) { return nil, nil }
func (stubRepo) UpsertChannel(context.Context, domain.OfficialChannel) error           { return nil }
func (stubRepo) MarkChannelRSSChecked(context.Context, string, time.Time) error        { return nil }
func (stubRepo) MarkChannelPlaylistsChecked(context.Context, string, time.Time) error  { return nil }
func (stubRepo) UpsertAnimeSeries(context.Context, domain.AnimeSeries) error           { return nil }
func (stubRepo) UpsertPlaylist(context.Context, domain.ChannelPlaylist) error          { return nil }
func (stubRepo) ListMatchedPlaylists(context.Context, string) ([]domain.ChannelPlaylist, error) {
	return nil, nil
}
func (stubRepo) UpsertVideo(context.Context, domain.AnimeVideo) error            { return nil }
func (stubRepo) GetVideoByID(context.Context, string) (*domain.AnimeVideo, error) { return nil, nil }
func (stubRepo) ListVideosForValidation(context.Context, int) ([]domain.AnimeVideo, error) {
	return nil, nil
}
func (stubRepo) UpdateVideoAvailability(context.Context, string, domain.AvailabilityStatus, bool, []string, []string, *time.Time, time.Time) error {
	return nil
}
func (stubRepo) ResolvePlayableVideos(_ context.Context, anilistID, ep int, country string) ([]domain.AnimeVideo, error) {
	if country == "ID" {
		return []domain.AnimeVideo{{VideoID: "abc123", AniListID: anilistID, EpisodeNumber: &ep, IsEmbeddable: true}}, nil
	}
	return nil, nil
}
func (stubRepo) ListUnnotifiedNewEpisodes(context.Context, time.Time, int) ([]domain.AnimeVideo, error) {
	return nil, nil
}
func (stubRepo) MarkVideoNewNotified(context.Context, string, time.Time) error { return nil }
func (stubRepo) ListUnnotifiedExpiring(context.Context, time.Duration, int) ([]domain.AnimeVideo, error) {
	return nil, nil
}
func (stubRepo) MarkVideoExpiringNotified(context.Context, string, time.Time) error { return nil }
func (stubRepo) RecordQuota(context.Context, string, int) error                     { return nil }
func (stubRepo) LogEvent(context.Context, domain.IngestionEvent) error              { return nil }
func (stubRepo) GetTelemetrySnapshot(context.Context) (ports.TelemetrySnapshot, error) {
	return ports.TelemetrySnapshot{ActiveChannels: 5}, nil
}
func (stubRepo) ListVideosAdmin(context.Context, string, string, string, int, int) ([]ports.AdminVideoRow, int, error) {
	return []ports.AdminVideoRow{{VideoID: "vid1", Title: "Episode 1", AvailabilityStatus: "AVAILABLE"}}, 1, nil
}
func (stubRepo) ListRecentEvents(context.Context, int) ([]ports.AdminEventRow, error) {
	return []ports.AdminEventRow{{ID: 1, Subsystem: "DISCOVER", Action: "[AUTO_PROMOTED]", Message: "ok"}}, nil
}
func (stubRepo) GetChannelStatsAdmin(context.Context) ([]ports.AdminChannelRow, error) {
	return []ports.AdminChannelRow{{ChannelID: "UC1", Name: "Muse Asia", VideoCount: 10, MatchedPlaylistCount: 2, TotalPlaylistCount: 50}}, nil
}
func (stubRepo) ListUnmatchedPlaylists(context.Context, int) ([]domain.ChannelPlaylist, error) {
	return nil, nil
}
func (stubRepo) GetCatalogForCountry(context.Context, string, string, int, int) ([]ports.CatalogRow, error) {
	return []ports.CatalogRow{{AniListID: 154587, TitleRomaji: "Sousou no Frieren", AvailableEpisodes: 12, HasEmbeddable: true}}, nil
}
func (stubRepo) GetEpisodesForCountry(context.Context, int, string) ([]ports.EpisodeRow, error) {
	return []ports.EpisodeRow{{VideoID: "vid1", Title: "Episode 1", IsEmbeddable: true, AvailabilityStatus: "AVAILABLE"}}, nil
}

func TestServerRoutesAndAuth(t *testing.T) {
	srv := NewServer(stubRepo{}, "secret-token", nil)
	h := srv.Handler()

	// Health check
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on /health, got %d", rec.Code)
	}

	// Admin auth guard
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/admin/telemetry", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got %d", rec.Code)
	}

	req := httptest.NewRequest(http.MethodGet, "/v1/admin/telemetry", nil)
	req.Header.Set("Authorization", "Bearer secret-token")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 with valid token, got %d", rec.Code)
	}

	// Admin channels / videos / events
	for _, path := range []string{"/v1/admin/channels", "/v1/admin/videos", "/v1/admin/events"} {
		r := httptest.NewRequest(http.MethodGet, path, nil)
		r.Header.Set("Authorization", "Bearer secret-token")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != http.StatusOK {
			t.Fatalf("expected 200 on %s, got %d", path, w.Code)
		}
	}

	// Playback endpoint
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/playback/154587/1?country=ID", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on /v1/playback, got %d", rec.Code)
	}
}
