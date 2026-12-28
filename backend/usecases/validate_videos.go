package usecases

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/dirzaaulia/yomiru/backend/domain"
	"github.com/dirzaaulia/yomiru/backend/ports"
)

// ValidateVideosUseCase batches video IDs (50 per 1 quota unit) to refresh privacy,
// embeddability, regionRestriction, and limited-time expiration status.
type ValidateVideosUseCase struct {
	repo ports.Repository
	yt   ports.YouTubeClient
	ai   ports.AIGateway
}

func NewValidateVideosUseCase(repo ports.Repository, yt ports.YouTubeClient, ai ports.AIGateway) *ValidateVideosUseCase {
	return &ValidateVideosUseCase{repo: repo, yt: yt, ai: ai}
}

func (uc *ValidateVideosUseCase) Run(ctx context.Context, limit int) error {
	if limit <= 0 {
		limit = 200
	}
	videos, err := uc.repo.ListVideosForValidation(ctx, limit)
	if err != nil || len(videos) == 0 {
		return err
	}

	now := time.Now().UTC()
	for i := 0; i < len(videos); i += 50 {
		end := min(i+50, len(videos))
		chunk := videos[i:end]

		ids := make([]string, len(chunk))
		byID := make(map[string]domain.AnimeVideo, len(chunk))
		for idx, v := range chunk {
			ids[idx] = v.VideoID
			byID[v.VideoID] = v
		}

		raws, err := uc.yt.GetVideosBatch(ctx, ids)
		if err != nil {
			log.Printf("[VALIDATE][WARN] batch failed: %v", err)
			continue
		}
		_ = uc.repo.RecordQuota(ctx, "default_units", 1)

		seen := make(map[string]bool, len(raws))
		for _, raw := range raws {
			seen[raw.VideoID] = true
			prev := byID[raw.VideoID]

			baseStatus := domain.StatusAvailable
			switch raw.PrivacyStatus {
			case "private":
				baseStatus = domain.StatusPrivate
			case "unlisted":
				baseStatus = domain.StatusUnlisted
			}

			expiresAt := prev.ExpiresAt
			if expiresAt == nil {
				hints := domain.ExtractExpiryHints(raw.Title, raw.Description)
				if hints.ExpiresAt != nil {
					expiresAt = hints.ExpiresAt
				} else if hints.NeedsAI && uc.ai != nil {
					if parsed, err := uc.ai.ExtractExpiryDate(ctx, raw.Title, raw.Description); err == nil {
						expiresAt = parsed
					}
				}
			}

			status := domain.ClassifyStatus(baseStatus, expiresAt, now)
			_ = uc.repo.UpdateVideoAvailability(ctx, raw.VideoID, status, raw.IsEmbeddable, raw.AllowedRegions, raw.BlockedRegions, expiresAt, now)

			if status != prev.AvailabilityStatus {
				_ = uc.repo.LogEvent(ctx, domain.IngestionEvent{
					Subsystem: "VALIDATE",
					Level:     "INFO",
					Action:    "[STATUS_UPDATE]",
					ChannelID: prev.ChannelID,
					AniListID: prev.AniListID,
					VideoID:   prev.VideoID,
					Message:   fmt.Sprintf("Video %s transitioned %s -> %s", prev.VideoID, prev.AvailabilityStatus, status),
				})
			}
		}

		// Any video absent from YouTube response is treated as deleted.
		for _, v := range chunk {
			if !seen[v.VideoID] {
				_ = uc.repo.UpdateVideoAvailability(ctx, v.VideoID, domain.StatusDeleted, false, v.AllowedRegions, v.BlockedRegions, v.ExpiresAt, now)
			}
		}
	}
	return nil
}
