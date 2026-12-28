package domain

import "testing"

func TestSelectRegionBatchRoundRobin(t *testing.T) {
	if len(GlobalAnimeRegions) < 60 {
		t.Fatalf("expected >= 60 global regions, got %d", len(GlobalAnimeRegions))
	}
	b0 := SelectRegionBatch(0, 10)
	b1 := SelectRegionBatch(1, 10)
	if len(b0) != 10 || len(b1) != 10 {
		t.Fatalf("unexpected batch sizes: %d, %d", len(b0), len(b1))
	}
	if b0[0].RegionCode == b1[0].RegionCode {
		t.Fatalf("expected rotating start region, both started with %s", b0[0].RegionCode)
	}
}

func TestScoreChannelOfficiality(t *testing.T) {
	// Strong official powerhouse -> AUTO_PROMOTE
	muse := ScoreChannelOfficiality(ChannelProbeResult{
		ChannelID:       "UCGbshtvS9t-8CW11W7TooQg",
		Title:           "Muse Asia",
		Description:     "Official Muse Communication channel",
		SubscriberCount: 6_000_000,
		FullEpisodesIn25: 12,
		FoundOnAniList:  true,
	})
	if muse.Decision != DecisionAutoPromote || muse.Score < 80 {
		t.Fatalf("expected AUTO_PROMOTE >= 80 for Muse Asia, got %+v", muse)
	}

	// Caught fanpage -> REJECT (score 0)
	fan := ScoreChannelOfficiality(ChannelProbeResult{
		ChannelID:       "UCfake",
		Title:           "MUSE HINDI [FANPAGE]  •  36k views  •  9 hours ago",
		SubscriberCount: 100_000,
		FullEpisodesIn25: 10,
	})
	if fan.Decision != DecisionReject || fan.Score != 0 {
		t.Fatalf("expected REJECT 0 for fanpage, got %+v", fan)
	}

	// Ambiguous legitimate-looking channel -> REVIEW
	mid := ScoreChannelOfficiality(ChannelProbeResult{
		ChannelID:       "UCmid",
		Title:           "Studio Sample Official",
		SubscriberCount: 60_000,
		FullEpisodesIn25: 2,
	})
	if mid.Decision != DecisionReview {
		t.Fatalf("expected REVIEW for mid-confidence channel, got %+v", mid)
	}

	// Zero full episodes -> REJECT
	promo := ScoreChannelOfficiality(ChannelProbeResult{
		ChannelID:       "UCpromo",
		Title:           "Promo Only Official",
		SubscriberCount: 500_000,
		FullEpisodesIn25: 0,
	})
	if promo.Decision != DecisionReject {
		t.Fatalf("expected REJECT for 0 full episodes, got %+v", promo)
	}
}
