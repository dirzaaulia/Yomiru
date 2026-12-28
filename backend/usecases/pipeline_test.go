package usecases

import (
	"context"
	"testing"
	"time"

	"github.com/dirzaaulia/yomiru/backend/domain"
	"github.com/dirzaaulia/yomiru/backend/ports"
)

type fakeRepo struct {
	videos  map[string]domain.AnimeVideo
	updated map[string]domain.AvailabilityStatus
	quota   int
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{
		videos:  map[string]domain.AnimeVideo{},
		updated: map[string]domain.AvailabilityStatus{},
	}
}

func (f *fakeRepo) ListActiveChannels(context.Context) ([]domain.OfficialChannel, error) { return nil, nil }
func (f *fakeRepo) UpsertChannel(context.Context, domain.OfficialChannel) error           { return nil }
func (f *fakeRepo) MarkChannelRSSChecked(context.Context, string, time.Time) error        { return nil }
func (f *fakeRepo) MarkChannelPlaylistsChecked(context.Context, string, time.Time) error  { return nil }
func (f *fakeRepo) UpsertAnimeSeries(context.Context, domain.AnimeSeries) error           { return nil }
func (f *fakeRepo) UpsertPlaylist(context.Context, domain.ChannelPlaylist) error          { return nil }
func (f *fakeRepo) ListMatchedPlaylists(context.Context, string) ([]domain.ChannelPlaylist, error) {
	return nil, nil
}
func (f *fakeRepo) UpsertVideo(_ context.Context, v domain.AnimeVideo) error {
	f.videos[v.VideoID] = v
	return nil
}
func (f *fakeRepo) GetVideoByID(_ context.Context, id string) (*domain.AnimeVideo, error) {
	if v, ok := f.videos[id]; ok {
		return &v, nil
	}
	return nil, nil
}
func (f *fakeRepo) ListVideosForValidation(context.Context, int) ([]domain.AnimeVideo, error) {
	out := make([]domain.AnimeVideo, 0, len(f.videos))
	for _, v := range f.videos {
		out = append(out, v)
	}
	return out, nil
}
func (f *fakeRepo) UpdateVideoAvailability(_ context.Context, id string, st domain.AvailabilityStatus, _ bool, _, _ []string, _ *time.Time, _ time.Time) error {
	f.updated[id] = st
	return nil
}
func (f *fakeRepo) ResolvePlayableVideos(context.Context, int, int, string) ([]domain.AnimeVideo, error) {
	return nil, nil
}
func (f *fakeRepo) ListUnnotifiedNewEpisodes(context.Context, time.Time, int) ([]domain.AnimeVideo, error) {
	return nil, nil
}
func (f *fakeRepo) MarkVideoNewNotified(context.Context, string, time.Time) error { return nil }
func (f *fakeRepo) ListUnnotifiedExpiring(context.Context, time.Duration, int) ([]domain.AnimeVideo, error) {
	return nil, nil
}
func (f *fakeRepo) MarkVideoExpiringNotified(context.Context, string, time.Time) error { return nil }
func (f *fakeRepo) RecordQuota(_ context.Context, _ string, u int) error {
	f.quota += u
	return nil
}
func (f *fakeRepo) LogEvent(context.Context, domain.IngestionEvent) error { return nil }
func (f *fakeRepo) GetTelemetrySnapshot(context.Context) (ports.TelemetrySnapshot, error) {
	return ports.TelemetrySnapshot{}, nil
}
func (f *fakeRepo) ListVideosAdmin(context.Context, string, string, string, int, int) ([]ports.AdminVideoRow, int, error) {
	return nil, 0, nil
}
func (f *fakeRepo) ListRecentEvents(context.Context, int) ([]ports.AdminEventRow, error) {
	return nil, nil
}
func (f *fakeRepo) GetChannelStatsAdmin(context.Context) ([]ports.AdminChannelRow, error) {
	return nil, nil
}
func (f *fakeRepo) ListUnmatchedPlaylists(context.Context, int) ([]domain.ChannelPlaylist, error) {
	return nil, nil
}
func (f *fakeRepo) GetCatalogForCountry(context.Context, string, string, int, int) ([]ports.CatalogRow, error) {
	return nil, nil
}
func (f *fakeRepo) GetEpisodesForCountry(context.Context, int, string) ([]ports.EpisodeRow, error) {
	return nil, nil
}

type fakeYT struct {
	raws []domain.RawYouTubeVideo
}

func (f fakeYT) ResolveChannelByHandle(context.Context, string) (*domain.OfficialChannel, error) {
	return nil, nil
}
func (f fakeYT) ListChannelPlaylists(context.Context, string, int) ([]domain.ChannelPlaylist, error) {
	return nil, nil
}
func (f fakeYT) ListPlaylistVideoIDs(context.Context, string, int) ([]string, error) { return nil, nil }
func (f fakeYT) GetVideosBatch(context.Context, []string) ([]domain.RawYouTubeVideo, error) {
	return f.raws, nil
}
func (f fakeYT) FetchChannelRSS(context.Context, string) ([]domain.RawYouTubeVideo, error) {
	return nil, nil
}

func TestValidateVideosDetectsPrivateAndDeleted(t *testing.T) {
	repo := newFakeRepo()
	repo.videos["vid-ok"] = domain.AnimeVideo{VideoID: "vid-ok", AvailabilityStatus: domain.StatusAvailable}
	repo.videos["vid-priv"] = domain.AnimeVideo{VideoID: "vid-priv", AvailabilityStatus: domain.StatusAvailable}
	repo.videos["vid-gone"] = domain.AnimeVideo{VideoID: "vid-gone", AvailabilityStatus: domain.StatusAvailable}

	yt := fakeYT{raws: []domain.RawYouTubeVideo{
		{VideoID: "vid-ok", PrivacyStatus: "public", IsEmbeddable: true},
		{VideoID: "vid-priv", PrivacyStatus: "private", IsEmbeddable: false},
	}}

	uc := NewValidateVideosUseCase(repo, yt, nil)
	if err := uc.Run(context.Background(), 50); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if repo.updated["vid-ok"] != domain.StatusAvailable {
		t.Fatalf("expected vid-ok AVAILABLE, got %s", repo.updated["vid-ok"])
	}
	if repo.updated["vid-priv"] != domain.StatusPrivate {
		t.Fatalf("expected vid-priv PRIVATE, got %s", repo.updated["vid-priv"])
	}
	if repo.updated["vid-gone"] != domain.StatusDeleted {
		t.Fatalf("expected vid-gone DELETED, got %s", repo.updated["vid-gone"])
	}
	if repo.quota != 1 {
		t.Fatalf("expected 1 quota unit spent, got %d", repo.quota)
	}
}
