package domain

import (
	"testing"
	"time"
)

func TestExtractExpiryHints(t *testing.T) {
	info := ExtractExpiryHints(
		"Attack on Titan Ep 1 (Limited Time)",
		"Available until Dec 31, 2026 in selected regions.",
	)
	if !info.IsLimitedTime {
		t.Fatal("expected limited time true")
	}
	if info.ExpiresAt == nil {
		t.Fatal("expected parsed expiry date")
	}
	if info.ExpiresAt.Year() != 2026 || info.ExpiresAt.Month() != time.December || info.ExpiresAt.Day() != 31 {
		t.Fatalf("unexpected expiry date: %v", info.ExpiresAt)
	}

	idInfo := ExtractExpiryHints("Anime Gratis", "Tersedia hingga 2027-01-15 di Muse Indonesia")
	if !idInfo.IsLimitedTime || idInfo.ExpiresAt == nil {
		t.Fatalf("expected Indonesian ISO expiry, got %+v", idInfo)
	}

	jpInfo := ExtractExpiryHints(
		"【7～11話】もやしもんリターンズ (2期) 2027年1月8日（金）16:59まで 7～11話 期間限定イッキ見！",
		"",
	)
	if !jpInfo.IsLimitedTime || jpInfo.ExpiresAt == nil {
		t.Fatalf("expected Japanese expiry date parsed, got %+v", jpInfo)
	}
	if jpInfo.ExpiresAt.Year() != 2027 || jpInfo.ExpiresAt.Month() != time.January || jpInfo.ExpiresAt.Day() != 8 {
		t.Fatalf("unexpected Japanese expiry date: %v", jpInfo.ExpiresAt)
	}

	aiNeeded := ExtractExpiryHints("Special Streaming", "期間限定で無料配信中！")
	if !aiNeeded.IsLimitedTime || !aiNeeded.NeedsAI {
		t.Fatalf("expected NeedsAI for Japanese phrase without date, got %+v", aiNeeded)
	}
}

func TestClassifyStatus(t *testing.T) {
	now := time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)

	if got := ClassifyStatus(StatusAvailable, nil, now); got != StatusAvailable {
		t.Fatalf("expected AVAILABLE, got %s", got)
	}

	soon := now.Add(24 * time.Hour)
	if got := ClassifyStatus(StatusAvailable, &soon, now); got != StatusExpiringSoon {
		t.Fatalf("expected EXPIRING_SOON, got %s", got)
	}

	later := now.Add(10 * 24 * time.Hour)
	if got := ClassifyStatus(StatusAvailable, &later, now); got != StatusLimitedTime {
		t.Fatalf("expected LIMITED_TIME, got %s", got)
	}

	past := now.Add(-1 * time.Hour)
	if got := ClassifyStatus(StatusAvailable, &past, now); got != StatusPrivate {
		t.Fatalf("expected PRIVATE for past expiry, got %s", got)
	}
}
