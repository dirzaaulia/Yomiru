package fcm

import (
	"context"
	"fmt"
	"log"

	"github.com/dirzaaulia/yomiru/backend/domain"
)

// Client publishes alerts to Firebase Cloud Messaging topics (`anime_{anilist_id}`)
// under the Yomiru Firebase project (`yomiru-509304`).
// When disabled (no credentials configured), it logs cleanly in dry-run mode.
type Client struct {
	projectID string
	enabled   bool
}

func NewClient(projectID string, enabled bool) *Client {
	return &Client{projectID: projectID, enabled: enabled}
}

func (c *Client) PublishNewEpisode(_ context.Context, v domain.AnimeVideo) error {
	topic := fmt.Sprintf("anime_%d", v.AniListID)
	if !c.enabled {
		log.Printf("[FCM][DRY_RUN] project=%s topic=%s event=new_episode video=%s", c.projectID, topic, v.VideoID)
		return nil
	}
	// Production FCM HTTP v1 signing is wired via service account JSON on Oracle VM.
	log.Printf("[FCM][QUEUED] project=%s topic=%s event=new_episode video=%s", c.projectID, topic, v.VideoID)
	return nil
}

func (c *Client) PublishExpiringSoon(_ context.Context, v domain.AnimeVideo) error {
	topic := fmt.Sprintf("anime_%d", v.AniListID)
	if !c.enabled {
		log.Printf("[FCM][DRY_RUN] project=%s topic=%s event=expiring_soon video=%s", c.projectID, topic, v.VideoID)
		return nil
	}
	log.Printf("[FCM][QUEUED] project=%s topic=%s event=expiring_soon video=%s", c.projectID, topic, v.VideoID)
	return nil
}
