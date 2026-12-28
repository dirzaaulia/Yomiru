package ports

import (
	"context"
	"time"

	"github.com/dirzaaulia/yomiru/backend/domain"
)

// Repository abstracts PostgreSQL 16 persistence for the anime pipeline.
type Repository interface {
	ListActiveChannels(ctx context.Context) ([]domain.OfficialChannel, error)
	UpsertChannel(ctx context.Context, ch domain.OfficialChannel) error
	MarkChannelRSSChecked(ctx context.Context, channelID string, at time.Time) error
	MarkChannelPlaylistsChecked(ctx context.Context, channelID string, at time.Time) error

	UpsertAnimeSeries(ctx context.Context, s domain.AnimeSeries) error
	UpsertPlaylist(ctx context.Context, p domain.ChannelPlaylist) error
	ListMatchedPlaylists(ctx context.Context, channelID string) ([]domain.ChannelPlaylist, error)

	UpsertVideo(ctx context.Context, v domain.AnimeVideo) error
	GetVideoByID(ctx context.Context, videoID string) (*domain.AnimeVideo, error)
	ListVideosForValidation(ctx context.Context, limit int) ([]domain.AnimeVideo, error)
	UpdateVideoAvailability(ctx context.Context, videoID string, status domain.AvailabilityStatus, embeddable bool, allowed, blocked []string, expiresAt *time.Time, verifiedAt time.Time) error
	ResolvePlayableVideos(ctx context.Context, anilistID int, episode int, country string) ([]domain.AnimeVideo, error)

	ListUnnotifiedNewEpisodes(ctx context.Context, since time.Time, limit int) ([]domain.AnimeVideo, error)
	MarkVideoNewNotified(ctx context.Context, videoID string, at time.Time) error
	ListUnnotifiedExpiring(ctx context.Context, within time.Duration, limit int) ([]domain.AnimeVideo, error)
	MarkVideoExpiringNotified(ctx context.Context, videoID string, at time.Time) error

	RecordQuota(ctx context.Context, bucket string, units int) error
	LogEvent(ctx context.Context, ev domain.IngestionEvent) error
	GetTelemetrySnapshot(ctx context.Context) (TelemetrySnapshot, error)
	ListVideosAdmin(ctx context.Context, statusFilter, channelID, query string, limit, offset int) ([]AdminVideoRow, int, error)
	ListRecentEvents(ctx context.Context, limit int) ([]AdminEventRow, error)
	GetChannelStatsAdmin(ctx context.Context) ([]AdminChannelRow, error)
	GetCatalogForCountry(ctx context.Context, country, filter string, limit, offset int) ([]CatalogRow, error)
	GetEpisodesForCountry(ctx context.Context, anilistID int, country string) ([]EpisodeRow, error)
	ListUnmatchedPlaylists(ctx context.Context, limit int) ([]domain.ChannelPlaylist, error)
}

// AdminChannelRow represents an official channel enriched with live ingest counts.
type AdminChannelRow struct {
	ChannelID             string     `json:"ChannelID"`
	Handle                string     `json:"Handle"`
	Name                  string     `json:"Name"`
	Category              string     `json:"Category"`
	RegionGroup           string     `json:"RegionGroup"`
	DefaultAudioLang      string     `json:"DefaultAudioLang"`
	DefaultSubLangs       []string   `json:"DefaultSubLangs"`
	Priority              int        `json:"Priority"`
	VideoCount            int        `json:"VideoCount"`
	MatchedPlaylistCount  int        `json:"MatchedPlaylistCount"`
	TotalPlaylistCount    int        `json:"TotalPlaylistCount"`
	LastRSSCheckedAt      *time.Time `json:"LastRSSCheckedAt"`
	LastPlaylistCheckedAt *time.Time `json:"LastPlaylistCheckedAt"`
}

// CatalogRow matches Android WatchCatalogItem snake_case JSON schema.
type CatalogRow struct {
	AniListID         int     `json:"anilist_id"`
	TitleRomaji       string  `json:"title_romaji"`
	TitleEnglish      *string `json:"title_english"`
	Format            string  `json:"format"`
	CoverImageURL     *string `json:"cover_image_url"`
	BannerImageURL    *string `json:"banner_image_url"`
	SeasonYear        *int    `json:"season_year"`
	AvailableEpisodes int     `json:"available_episodes"`
	LatestPublishedAt *string `json:"latest_published_at"`
	EarliestExpiresAt *string `json:"earliest_expires_at"`
	HasEmbeddable     bool    `json:"has_embeddable"`
}

// EpisodeRow matches Android WatchEpisodeItem snake_case JSON schema.
type EpisodeRow struct {
	VideoID            string   `json:"video_id"`
	ChannelID          string   `json:"channel_id"`
	ChannelName        string   `json:"channel_name"`
	EpisodeNumber      *int     `json:"episode_number"`
	IsMovie            bool     `json:"is_movie"`
	Title              string   `json:"title"`
	ThumbnailURL       *string  `json:"thumbnail_url"`
	DurationSeconds    int      `json:"duration_seconds"`
	PublishedAt        *string  `json:"published_at"`
	AudioLang          string   `json:"audio_lang"`
	SubLangs           []string `json:"sub_langs"`
	IsDub              bool     `json:"is_dub"`
	IsEmbeddable       bool     `json:"is_embeddable"`
	AvailabilityStatus string   `json:"availability_status"`
	ExpiresAt          *string  `json:"expires_at"`
}

// AdminVideoRow represents an ingested anime video joined with series & channel metadata.
type AdminVideoRow struct {
	VideoID            string    `json:"video_id"`
	ChannelID          string    `json:"channel_id"`
	ChannelName        string    `json:"channel_name"`
	AniListID          int       `json:"anilist_id"`
	SeriesTitle        string    `json:"series_title"`
	EpisodeNumber      *int      `json:"episode_number"`
	IsMovie            bool      `json:"is_movie"`
	Title              string    `json:"title"`
	DurationSeconds    int       `json:"duration_seconds"`
	PublishedAt        time.Time `json:"published_at"`
	AudioLang          string    `json:"audio_lang"`
	SubLangs           []string  `json:"sub_langs"`
	IsDub              bool      `json:"is_dub"`
	IsEmbeddable       bool      `json:"is_embeddable"`
	AllowedRegions     []string  `json:"allowed_regions"`
	BlockedRegions     []string  `json:"blocked_regions"`
	AvailabilityStatus string    `json:"availability_status"`
	ExpiresAt          *time.Time `json:"expires_at"`
}

// AdminEventRow represents a row from public.ingestion_events.
type AdminEventRow struct {
	ID        int64     `json:"id"`
	Subsystem string    `json:"subsystem"`
	Level     string    `json:"level"`
	Action    string    `json:"action"`
	ChannelID string    `json:"channel_id"`
	AniListID int       `json:"anilist_id"`
	VideoID   string    `json:"video_id"`
	Message   string    `json:"message"`
	CreatedAt time.Time `json:"created_at"`
}

// TelemetrySnapshot summarizes daemon & catalog health.
type TelemetrySnapshot struct {
	ActiveChannels   int            `json:"active_channels"`
	MatchedPlaylists int            `json:"matched_playlists"`
	PlayableVideos   int            `json:"playable_videos"`
	ExpiringSoon     int            `json:"expiring_soon"`
	QuotaToday       map[string]int `json:"quota_today"`
}

// YouTubeClient covers Data API v3 calls plus 0-quota RSS feed scanning.
type YouTubeClient interface {
	ResolveChannelByHandle(ctx context.Context, handle string) (*domain.OfficialChannel, error)
	ListChannelPlaylists(ctx context.Context, channelID string, maxResults int) ([]domain.ChannelPlaylist, error)
	ListPlaylistVideoIDs(ctx context.Context, playlistID string, maxResults int) ([]string, error)
	GetVideosBatch(ctx context.Context, videoIDs []string) ([]domain.RawYouTubeVideo, error)
	FetchChannelRSS(ctx context.Context, channelID string) ([]domain.RawYouTubeVideo, error)
}

// AniListClient searches AniList GraphQL API for canonical series metadata.
type AniListClient interface {
	SearchAnime(ctx context.Context, query string, perPage int) ([]domain.AnimeSeries, error)
}

// AIGateway provides optional AI disambiguation and expiry date extraction.
type AIGateway interface {
	MatchPlaylistToSeries(ctx context.Context, playlistTitle, description string, candidates []domain.AnimeSeries) (anilistID int, confidence float64, err error)
	ExtractExpiryDate(ctx context.Context, title, description string) (*time.Time, error)
}

// Notifier dispatches FCM topic alerts (`anime_{anilist_id}`).
type Notifier interface {
	PublishNewEpisode(ctx context.Context, v domain.AnimeVideo) error
	PublishExpiringSoon(ctx context.Context, v domain.AnimeVideo) error
}
