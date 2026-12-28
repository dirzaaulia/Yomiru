package domain

import (
	"regexp"
	"strings"
	"time"
)

// ExpiryInfo holds the result of parsing limited-time availability hints from text.
type ExpiryInfo struct {
	IsLimitedTime bool
	ExpiresAt     *time.Time
	MatchedText   string
	NeedsAI       bool
}

var (
	limitedTimeKeywords = []string{
		"limited time", "limited-time", "for a limited time", "available until",
		"streaming until", "watch until", "leaving soon", "available through",
		"waktu terbatas", "tersedia hingga", "tersedia sampai", "sampai tanggal",
		"期間限定", "配信終了", "公開終了", "まで", "限時", "限時公開", "限時免費",
	}

	isoDatePattern = regexp.MustCompile(`\b(20\d{2})[-/](0?[1-9]|1[0-2])[-/](0?[1-9]|[12]\d|3[01])\b`)
	jpDatePattern  = regexp.MustCompile(`(20\d{2})年\s*(0?[1-9]|1[0-2])月\s*(0?[1-9]|[12]\d|3[01])日`)

	enMonthDatePattern = regexp.MustCompile(`(?i)\b(?:until|through|ends?|before|till|hingga|sampai)\s+(?:on\s+)?([A-Za-z]{3,9}\s+\d{1,2},?\s+20\d{2})\b`)
	enDayMonthPattern  = regexp.MustCompile(`(?i)\b(?:until|through|ends?|before|till|hingga|sampai)\s+(?:on\s+)?(\d{1,2}\s+[A-Za-z]{3,9}\s+20\d{2})\b`)
)

// ExtractExpiryHints scans title and description for limited-time markers and explicit dates.
func ExtractExpiryHints(title, description string) ExpiryInfo {
	combined := strings.TrimSpace(title + "\n" + description)
	lower := strings.ToLower(combined)

	info := ExpiryInfo{}
	for _, kw := range limitedTimeKeywords {
		if strings.Contains(lower, kw) {
			info.IsLimitedTime = true
			info.MatchedText = kw
			break
		}
	}

	// Attempt explicit ISO date extraction when limited-time signal is present.
	if info.IsLimitedTime {
		if t := parseFirstDate(combined); t != nil {
			info.ExpiresAt = t
			return info
		}
		info.NeedsAI = true
		return info
	}

	// Also catch explicit "until <date>" without a separate "limited time" phrase.
	if t := parseExplicitUntilDate(combined); t != nil {
		info.IsLimitedTime = true
		info.ExpiresAt = t
		info.MatchedText = "explicit_until_date"
	}
	return info
}

// ClassifyStatus maps expiry info and current time into an AvailabilityStatus.
func ClassifyStatus(base AvailabilityStatus, expiresAt *time.Time, now time.Time) AvailabilityStatus {
	if !base.IsPlayable() {
		return base
	}
	if expiresAt == nil {
		return StatusAvailable
	}
	if !expiresAt.After(now) {
		return StatusPrivate
	}
	if expiresAt.Sub(now) <= 72*time.Hour {
		return StatusExpiringSoon
	}
	return StatusLimitedTime
}

func parseFirstDate(text string) *time.Time {
	if m := jpDatePattern.FindStringSubmatch(text); len(m) == 4 {
		normalized := m[1] + "-" + m[2] + "-" + m[3]
		for _, layout := range []string{"2006-1-2", "2006-01-02"} {
			if t, err := time.Parse(layout, normalized); err == nil {
				endOfDay := time.Date(t.Year(), t.Month(), t.Day(), 23, 59, 59, 0, time.UTC)
				return &endOfDay
			}
		}
	}
	if m := isoDatePattern.FindString(text); m != "" {
		normalized := strings.ReplaceAll(m, "/", "-")
		for _, layout := range []string{"2006-1-2", "2006-01-02"} {
			if t, err := time.Parse(layout, normalized); err == nil {
				endOfDay := time.Date(t.Year(), t.Month(), t.Day(), 23, 59, 59, 0, time.UTC)
				return &endOfDay
			}
		}
	}
	return parseExplicitUntilDate(text)
}

func parseExplicitUntilDate(text string) *time.Time {
	if m := enMonthDatePattern.FindStringSubmatch(text); len(m) >= 2 {
		cleaned := strings.ReplaceAll(m[1], ",", "")
		for _, layout := range []string{"January 2 2006", "Jan 2 2006"} {
			if t, err := time.Parse(layout, cleaned); err == nil {
				endOfDay := time.Date(t.Year(), t.Month(), t.Day(), 23, 59, 59, 0, time.UTC)
				return &endOfDay
			}
		}
	}
	if m := enDayMonthPattern.FindStringSubmatch(text); len(m) >= 2 {
		for _, layout := range []string{"2 January 2006", "2 Jan 2006"} {
			if t, err := time.Parse(layout, m[1]); err == nil {
				endOfDay := time.Date(t.Year(), t.Month(), t.Day(), 23, 59, 59, 0, time.UTC)
				return &endOfDay
			}
		}
	}
	return nil
}
