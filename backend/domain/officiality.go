package domain

import "strings"

// PromotionDecision classifies a discovered YouTube channel candidate.
type PromotionDecision string

const (
	DecisionAutoPromote PromotionDecision = "AUTO_PROMOTE"
	DecisionReview      PromotionDecision = "REVIEW"
	DecisionReject      PromotionDecision = "REJECT"
)

// ChannelProbeResult contains the objective signals gathered for a candidate channel.
type ChannelProbeResult struct {
	ChannelID          string
	Title              string
	Description        string
	SubscriberCount    int64
	FullEpisodesIn25   int
	FoundOnAniList     bool
	LinkedFromOfficial bool
}

// OfficialityVerdict is the deterministic 0–100 score and routing decision.
type OfficialityVerdict struct {
	Score    int
	Decision PromotionDecision
	Reason   string
}

var officialBrandSignals = []string{
	"official", "公式", "oficial", "officiel", "offiziell", "ufficiale", "thuyết minh", "ถูกลิขสิทธิ์",
	"muse", "ani-one", "medialink", "tropics", "remow", "it's anime", "tms", "nozomi",
	"retrocrush", "toei", "bandai", "gundam", "kadokawa", "toho", "kodansha", "pierrot",
	"shopro", "nippon animation", "shueisha", "jump", "tencent", "iqiyi", "youku", "bilibili",
	"pokémon", "pokemon", "beyblade", "yu-gi-oh", "crunchyroll", "mighty media", "spacetoon", "sato",
}

// ScoreChannelOfficiality scores a candidate channel 0–100 for safe automated promotion.
// Thresholds: >= 80 AUTO_PROMOTE, 50..79 REVIEW, < 50 REJECT.
func ScoreChannelOfficiality(info ChannelProbeResult) OfficialityVerdict {
	if bad, reason := IsSuspiciousChannel(info.Title, info.Description); bad {
		return OfficialityVerdict{Score: 0, Decision: DecisionReject, Reason: reason}
	}
	if info.FullEpisodesIn25 <= 0 {
		return OfficialityVerdict{Score: 10, Decision: DecisionReject, Reason: "no_public_full_episodes"}
	}

	score := 0
	lower := strings.ToLower(info.Title + " " + info.Description)

	for _, sig := range officialBrandSignals {
		if strings.Contains(lower, sig) {
			score += 35
			break
		}
	}
	if info.FullEpisodesIn25 >= 5 {
		score += 30
	} else if info.FullEpisodesIn25 >= 2 {
		score += 20
	} else {
		score += 10
	}
	if info.SubscriberCount >= 250_000 {
		score += 20
	} else if info.SubscriberCount >= 50_000 {
		score += 12
	} else if info.SubscriberCount >= 10_000 {
		score += 5
	}
	if info.FoundOnAniList {
		score += 15
	}
	if info.LinkedFromOfficial {
		score += 15
	}
	if score > 100 {
		score = 100
	}

	switch {
	case score >= 80:
		return OfficialityVerdict{Score: score, Decision: DecisionAutoPromote, Reason: "high_confidence_official"}
	case score >= 50:
		return OfficialityVerdict{Score: score, Decision: DecisionReview, Reason: "needs_manual_or_ai_review"}
	default:
		return OfficialityVerdict{Score: score, Decision: DecisionReject, Reason: "low_officiality_score"}
	}
}
