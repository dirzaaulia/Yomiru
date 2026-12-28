package usecases

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/dirzaaulia/yomiru/backend/domain"
	"github.com/dirzaaulia/yomiru/backend/ports"
)

// IngestUploadsUseCase populates anime_videos from matched official playlists and
// 0-quota YouTube Atom RSS feeds.
type IngestUploadsUseCase struct {
	repo ports.Repository
	yt   ports.YouTubeClient
	ai   ports.AIGateway
}

func NewIngestUploadsUseCase(repo ports.Repository, yt ports.YouTubeClient, ai ports.AIGateway) *IngestUploadsUseCase {
	return &IngestUploadsUseCase{repo: repo, yt: yt, ai: ai}
}

// SyncMatchedPlaylists ingests episodes from all matched series playlists for active channels.
func (uc *IngestUploadsUseCase) SyncMatchedPlaylists(ctx context.Context) error {
	channels, err := uc.repo.ListActiveChannels(ctx)
	if err != nil {
		return err
	}
	for _, ch := range channels {
		playlists, err := uc.repo.ListMatchedPlaylists(ctx, ch.ChannelID)
		if err != nil {
			continue
		}
		for _, pl := range playlists {
			if err := uc.ingestPlaylist(ctx, ch, pl); err != nil {
				log.Printf("[INGEST][WARN] playlist=%s err=%v", pl.PlaylistID, err)
			}
		}
	}
	return nil
}

// ScanRSS runs the 0-quota Atom RSS check across active channels.
func (uc *IngestUploadsUseCase) ScanRSS(ctx context.Context) error {
	channels, err := uc.repo.ListActiveChannels(ctx)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	for _, ch := range channels {
		entries, err := uc.yt.FetchChannelRSS(ctx, ch.ChannelID)
		if err != nil {
			log.Printf("[RSS][WARN] channel=%s err=%v", ch.ChannelID, err)
			continue
		}
		for _, e := range entries {
			if reject, _ := domain.ShouldRejectVideo(e.Title, 0); reject {
				continue
			}
			// Only enqueue telemetry if the video is brand new; full matching happens via playlist sync.
			if existing, _ := uc.repo.GetVideoByID(ctx, e.VideoID); existing == nil {
				log.Printf("[RSS][NEW_CANDIDATE] channel=%s video=%s title=%q", ch.ChannelID, e.VideoID, e.Title)
			}
		}
		_ = uc.repo.MarkChannelRSSChecked(ctx, ch.ChannelID, now)
	}
	return nil
}

func (uc *IngestUploadsUseCase) ingestPlaylist(ctx context.Context, ch domain.OfficialChannel, pl domain.ChannelPlaylist) error {
	if pl.AniListID == nil {
		return nil
	}
	videoIDs, err := uc.yt.ListPlaylistVideoIDs(ctx, pl.PlaylistID, 50)
	if err != nil {
		return err
	}
	_ = uc.repo.RecordQuota(ctx, "default_units", 1)

	if len(videoIDs) == 0 {
		return nil
	}
	raws, err := uc.yt.GetVideosBatch(ctx, videoIDs)
	if err != nil {
		return err
	}
	_ = uc.repo.RecordQuota(ctx, "default_units", 1)

	now := time.Now().UTC()
	for _, raw := range raws {
		if raw.IsLive || raw.IsUpcoming {
			continue
		}
		if reject, reason := domain.ShouldRejectVideo(raw.Title, raw.DurationSeconds); reject {
			log.Printf("[INGEST][REJECTED] video=%s title=%q reason=%s", raw.VideoID, raw.Title, reason)
			continue
		}

		isMovie := domain.IsMovieTitle(raw.Title, raw.DurationSeconds)
		isCompilation := domain.IsCompilationTitle(raw.Title)
		var epNum *int
		if startEp, _, ok := domain.ParseEpisodeRange(raw.Title); ok {
			epNum = &startEp
		} else if n, ok := domain.ParseEpisodeNumber(raw.Title); ok {
			epNum = &n
		} else if !isMovie && !isCompilation {
			// Skip unnumbered non-movie, non-compilation videos to keep the catalog clean.
			continue
		}

		expiresAt := pl.ExpiresAt
		hints := domain.ExtractExpiryHints(raw.Title, raw.Description)
		if hints.ExpiresAt != nil {
			expiresAt = hints.ExpiresAt
		} else if hints.NeedsAI && uc.ai != nil {
			if parsed, err := uc.ai.ExtractExpiryDate(ctx, raw.Title, raw.Description); err == nil && parsed != nil {
				expiresAt = parsed
			}
		}

		baseStatus := domain.StatusAvailable
		switch raw.PrivacyStatus {
		case "private":
			baseStatus = domain.StatusPrivate
		case "unlisted":
			baseStatus = domain.StatusUnlisted
		}
		status := domain.ClassifyStatus(baseStatus, expiresAt, now)

		desc := raw.Description
		if len(desc) > 360 {
			desc = desc[:360]
		}
		plID := pl.PlaylistID
		video := domain.AnimeVideo{
			VideoID:            raw.VideoID,
			ChannelID:          ch.ChannelID,
			PlaylistID:         &plID,
			AniListID:          *pl.AniListID,
			EpisodeNumber:      epNum,
			IsMovie:            isMovie,
			Title:              raw.Title,
			DescriptionExcerpt: desc,
			ThumbnailURL:       raw.ThumbnailURL,
			DurationSeconds:    raw.DurationSeconds,
			PublishedAt:        raw.PublishedAt,
			AudioLang:          pl.AudioLang,
			SubLangs:           pl.SubLangs,
			IsDub:              pl.IsDub || domain.IsDubTitle(raw.Title),
			IsEmbeddable:       raw.IsEmbeddable,
			AllowedRegions:     raw.AllowedRegions,
			BlockedRegions:     raw.BlockedRegions,
			AvailabilityStatus: status,
			ExpiresAt:          expiresAt,
			LastVerifiedAt:     &now,
		}
		if err := uc.repo.UpsertVideo(ctx, video); err != nil {
			return err
		}
		_ = uc.repo.LogEvent(ctx, domain.IngestionEvent{
			Subsystem: "INGEST",
			Level:     "INFO",
			Action:    "[LINKED]",
			ChannelID: ch.ChannelID,
			AniListID: *pl.AniListID,
			VideoID:   raw.VideoID,
			Message:   fmt.Sprintf("Linked video %s (%s) status=%s", raw.VideoID, raw.Title, status),
		})
	}
	return nil
}
