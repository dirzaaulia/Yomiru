package usecases

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/dirzaaulia/yomiru/backend/domain"
	"github.com/dirzaaulia/yomiru/backend/ports"
)

// SyncPlaylistsUseCase discovers official anime playlists per channel and maps them to AniList IDs.
type SyncPlaylistsUseCase struct {
	repo    ports.Repository
	yt      ports.YouTubeClient
	anilist ports.AniListClient
	ai      ports.AIGateway
}

func NewSyncPlaylistsUseCase(repo ports.Repository, yt ports.YouTubeClient, anilist ports.AniListClient, ai ports.AIGateway) *SyncPlaylistsUseCase {
	return &SyncPlaylistsUseCase{repo: repo, yt: yt, anilist: anilist, ai: ai}
}

func (uc *SyncPlaylistsUseCase) Run(ctx context.Context) error {
	channels, err := uc.repo.ListActiveChannels(ctx)
	if err != nil {
		return err
	}
	for _, ch := range channels {
		if err := uc.syncChannel(ctx, ch); err != nil {
			log.Printf("[PLAYLIST][WARN] channel=%s err=%v", ch.ChannelID, err)
		}
	}
	return nil
}

func (uc *SyncPlaylistsUseCase) syncChannel(ctx context.Context, ch domain.OfficialChannel) error {
	playlists, err := uc.yt.ListChannelPlaylists(ctx, ch.ChannelID, 50)
	if err != nil {
		return err
	}
	_ = uc.repo.RecordQuota(ctx, "default_units", 1)

	alreadyMatched := make(map[string]bool)
	if matched, err := uc.repo.ListMatchedPlaylists(ctx, ch.ChannelID); err == nil {
		for _, m := range matched {
			alreadyMatched[m.PlaylistID] = true
		}
	}

	now := time.Now().UTC()
	for _, pl := range playlists {
		if alreadyMatched[pl.PlaylistID] {
			continue
		}
		pl.AudioLang = ch.DefaultAudioLang
		pl.SubLangs = ch.DefaultSubLangs
		pl.LastSyncedAt = &now

		if reject, reason := domain.ShouldRejectPlaylist(pl.Title); reject {
			pl.IsIgnored = true
			_ = uc.repo.UpsertPlaylist(ctx, pl)
			log.Printf("[PLAYLIST][REJECTED] channel=%s title=%q reason=%s", ch.ChannelID, pl.Title, reason)
			continue
		}

		expiry := domain.ExtractExpiryHints(pl.Title, pl.Description)
		if expiry.IsLimitedTime {
			pl.AvailabilityType = domain.AvailabilityLimitedTime
			pl.ExpiresAt = expiry.ExpiresAt
		} else {
			pl.AvailabilityType = domain.AvailabilityFreeForever
		}

		series, conf, source := uc.matchPlaylist(ctx, pl)
		if series != nil {
			id := series.AniListID
			pl.AniListID = &id
			pl.MatchConfidence = conf
			pl.MatchSource = source
			_ = uc.repo.UpsertAnimeSeries(ctx, *series)
			_ = uc.repo.LogEvent(ctx, domain.IngestionEvent{
				Subsystem: "PLAYLIST",
				Level:     "INFO",
				Action:    "[LINKED]",
				ChannelID: ch.ChannelID,
				AniListID: series.AniListID,
				Message:   fmt.Sprintf("Matched playlist %q via %s (%.2f)", pl.Title, source, conf),
			})
		}

		_ = uc.repo.UpsertPlaylist(ctx, pl)
	}
	return uc.repo.MarkChannelPlaylistsChecked(ctx, ch.ChannelID, now)
}

// MatchUnmatchedFromDB retries AniList matching on playlists already stored in PostgreSQL (0 YouTube quota).
func (uc *SyncPlaylistsUseCase) MatchUnmatchedFromDB(ctx context.Context, limit int) (int, error) {
	playlists, err := uc.repo.ListUnmatchedPlaylists(ctx, limit)
	if err != nil {
		return 0, err
	}
	matchedCount := 0
	now := time.Now().UTC()
	for _, pl := range playlists {
		pl.LastSyncedAt = &now
		if reject, _ := domain.ShouldRejectPlaylist(pl.Title); reject {
			pl.IsIgnored = true
			_ = uc.repo.UpsertPlaylist(ctx, pl)
			continue
		}
		series, conf, source := uc.matchPlaylist(ctx, pl)
		if series != nil {
			id := series.AniListID
			pl.AniListID = &id
			pl.MatchConfidence = conf
			pl.MatchSource = source
			_ = uc.repo.UpsertAnimeSeries(ctx, *series)
			_ = uc.repo.UpsertPlaylist(ctx, pl)
			matchedCount++
			_ = uc.repo.LogEvent(ctx, domain.IngestionEvent{
				Subsystem: "PLAYLIST",
				Level:     "INFO",
				Action:    "[LINKED]",
				ChannelID: pl.ChannelID,
				AniListID: series.AniListID,
				Message:   fmt.Sprintf("Matched playlist %q via %s (%.2f)", pl.Title, source, conf),
			})
		}
	}
	return matchedCount, nil
}

func (uc *SyncPlaylistsUseCase) matchPlaylist(ctx context.Context, pl domain.ChannelPlaylist) (*domain.AnimeSeries, float64, string) {
	cleaned := domain.CleanSeriesTitle(pl.Title)
	if cleaned == "" {
		return nil, 0, "UNMATCHED"
	}
	candidates, err := uc.anilist.SearchAnime(ctx, cleaned, 8)
	if err != nil || len(candidates) == 0 {
		return nil, 0, "UNMATCHED"
	}

	var best *domain.AnimeSeries
	bestScore := 0.0
	for i := range candidates {
		score := domain.ScoreSeriesMatch(cleaned, candidates[i])
		if score > bestScore {
			bestScore = score
			best = &candidates[i]
		}
	}

	if best != nil && bestScore >= 0.85 {
		return best, bestScore, "EXACT"
	}

	// Ambiguous match — ask AI Gateway if configured.
	if uc.ai != nil && bestScore >= 0.45 {
		if id, conf, err := uc.ai.MatchPlaylistToSeries(ctx, pl.Title, pl.Description, candidates); err == nil && conf >= 0.70 {
			for i := range candidates {
				if candidates[i].AniListID == id {
					return &candidates[i], conf, "AI"
				}
			}
		}
	}

	if best != nil && bestScore >= 0.75 {
		return best, bestScore, "EXACT"
	}
	return nil, bestScore, "UNMATCHED"
}
