package usecases

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/dirzaaulia/yomiru/backend/domain"
	"github.com/dirzaaulia/yomiru/backend/ports"
)

// RegionalSearcher abstracts YouTube `search.list` by ISO regionCode.
type RegionalSearcher interface {
	SearchChannelsByRegion(ctx context.Context, regionCode, language, query string, maxResults int) ([]domain.ChannelProbeResult, error)
}

// AutoDiscoverChannelsUseCase runs the $0 YouTube-first global round-robin channel discovery pipeline.
type AutoDiscoverChannelsUseCase struct {
	repo           ports.Repository
	yt             ports.YouTubeClient
	searcher       RegionalSearcher
	dailyQuotaCap  int
	regionsPerRun  int
}

func NewAutoDiscoverChannelsUseCase(
	repo ports.Repository,
	yt ports.YouTubeClient,
	searcher RegionalSearcher,
	dailyQuotaCap int,
	regionsPerRun int,
) *AutoDiscoverChannelsUseCase {
	if dailyQuotaCap <= 0 {
		dailyQuotaCap = 150
	}
	if regionsPerRun <= 0 {
		regionsPerRun = 8
	}
	return &AutoDiscoverChannelsUseCase{
		repo:          repo,
		yt:            yt,
		searcher:      searcher,
		dailyQuotaCap: dailyQuotaCap,
		regionsPerRun: regionsPerRun,
	}
}

func (uc *AutoDiscoverChannelsUseCase) Run(ctx context.Context, dayIndex int) error {
	existing, err := uc.repo.ListActiveChannels(ctx)
	if err != nil {
		return err
	}
	known := make(map[string]bool, len(existing))
	for _, ch := range existing {
		known[ch.ChannelID] = true
	}

	regions := domain.SelectRegionBatch(dayIndex, uc.regionsPerRun)
	quotaUsed := 0
	candidates := make(map[string]domain.ChannelProbeResult)

	for _, rq := range regions {
		if quotaUsed+3 > uc.dailyQuotaCap {
			log.Printf("[DISCOVER][QUOTA_CAP] reached %d/%d units", quotaUsed, uc.dailyQuotaCap)
			break
		}
		found, err := uc.searcher.SearchChannelsByRegion(ctx, rq.RegionCode, rq.Language, rq.Query, 20)
		quotaUsed++
		_ = uc.repo.RecordQuota(ctx, "search_calls", 1)
		if err != nil {
			log.Printf("[DISCOVER][WARN] region=%s err=%v", rq.RegionCode, err)
			continue
		}
		for _, c := range found {
			if !known[c.ChannelID] {
				candidates[c.ChannelID] = c
			}
		}
	}

	for cid, cand := range candidates {
		if quotaUsed+2 > uc.dailyQuotaCap {
			break
		}
		if bad, reason := domain.IsSuspiciousChannel(cand.Title, cand.Description); bad {
			_ = uc.repo.LogEvent(ctx, domain.IngestionEvent{
				Subsystem: "DISCOVER",
				Level:     "INFO",
				Action:    "[AUTO_REJECTED]",
				ChannelID: cid,
				Message:   fmt.Sprintf("Rejected %q: %s", cand.Title, reason),
			})
			continue
		}

		uploadsID := "UU" + strings.TrimPrefix(cid, "UC")
		vids, err := uc.yt.ListPlaylistVideoIDs(ctx, uploadsID, 25)
		quotaUsed++
		_ = uc.repo.RecordQuota(ctx, "default_units", 1)
		if err != nil || len(vids) == 0 {
			continue
		}
		raws, err := uc.yt.GetVideosBatch(ctx, vids)
		quotaUsed++
		_ = uc.repo.RecordQuota(ctx, "default_units", 1)
		if err != nil {
			continue
		}
		fullCount := 0
		for _, r := range raws {
			if r.PrivacyStatus != "public" {
				continue
			}
			if reject, _ := domain.ShouldRejectVideo(r.Title, r.DurationSeconds); !reject {
				fullCount++
			}
		}
		cand.FullEpisodesIn25 = fullCount
		verdict := domain.ScoreChannelOfficiality(cand)

		switch verdict.Decision {
		case domain.DecisionAutoPromote:
			ch := domain.OfficialChannel{
				ChannelID:         cid,
				Handle:            "@" + cid,
				Name:              cand.Title,
				RegionGroup:       "GLOBAL",
				DefaultAudioLang:  "ja",
				DefaultSubLangs:   []string{"en"},
				UploadsPlaylistID: uploadsID,
				Priority:          90,
				IsActive:          true,
			}
			if err := uc.repo.UpsertChannel(ctx, ch); err == nil {
				_ = uc.repo.LogEvent(ctx, domain.IngestionEvent{
					Subsystem: "DISCOVER",
					Level:     "INFO",
					Action:    "[AUTO_PROMOTED]",
					ChannelID: cid,
					Message:   fmt.Sprintf("Auto-promoted %q (score=%d, full_eps=%d)", cand.Title, verdict.Score, fullCount),
				})
			}
		case domain.DecisionReview:
			_ = uc.repo.LogEvent(ctx, domain.IngestionEvent{
				Subsystem: "DISCOVER",
				Level:     "INFO",
				Action:    "[NEEDS_REVIEW]",
				ChannelID: cid,
				Message:   fmt.Sprintf("Candidate %q queued for review (score=%d, full_eps=%d)", cand.Title, verdict.Score, fullCount),
			})
		}
	}

	log.Printf("[DISCOVER][DONE] day=%d regions=%d candidates=%d quota_used=%d", dayIndex, len(regions), len(candidates), quotaUsed)
	_ = time.Now()
	return nil
}
