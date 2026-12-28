package usecases

import (
	"context"
	"log"
	"time"

	"github.com/dirzaaulia/yomiru/backend/ports"
)

// DispatchAlertsUseCase publishes deduplicated FCM topic alerts (`anime_{anilist_id}`)
// for newly ingested episodes and videos expiring within 48 hours.
type DispatchAlertsUseCase struct {
	repo     ports.Repository
	notifier ports.Notifier
}

func NewDispatchAlertsUseCase(repo ports.Repository, notifier ports.Notifier) *DispatchAlertsUseCase {
	return &DispatchAlertsUseCase{repo: repo, notifier: notifier}
}

func (uc *DispatchAlertsUseCase) Run(ctx context.Context) error {
	now := time.Now().UTC()

	newEps, err := uc.repo.ListUnnotifiedNewEpisodes(ctx, now.Add(-24*time.Hour), 25)
	if err == nil {
		for _, v := range newEps {
			if err := uc.notifier.PublishNewEpisode(ctx, v); err != nil {
				log.Printf("[FCM][WARN] new_episode video=%s err=%v", v.VideoID, err)
				continue
			}
			_ = uc.repo.MarkVideoNewNotified(ctx, v.VideoID, now)
		}
	}

	expiring, err := uc.repo.ListUnnotifiedExpiring(ctx, 48*time.Hour, 25)
	if err == nil {
		for _, v := range expiring {
			if err := uc.notifier.PublishExpiringSoon(ctx, v); err != nil {
				log.Printf("[FCM][WARN] expiring_soon video=%s err=%v", v.VideoID, err)
				continue
			}
			_ = uc.repo.MarkVideoExpiringNotified(ctx, v.VideoID, now)
		}
	}
	return nil
}
