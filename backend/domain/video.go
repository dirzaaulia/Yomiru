package domain

import (
	"slices"
	"strings"
	"time"
)

// AvailabilityStatus represents the verified YouTube availability state of a video.
type AvailabilityStatus string

const (
	StatusAvailable        AvailabilityStatus = "AVAILABLE"
	StatusLimitedTime      AvailabilityStatus = "LIMITED_TIME"
	StatusExpiringSoon     AvailabilityStatus = "EXPIRING_SOON"
	StatusPrivate          AvailabilityStatus = "PRIVATE"
	StatusUnlisted         AvailabilityStatus = "UNLISTED"
	StatusDeleted          AvailabilityStatus = "DELETED"
	StatusMembersOnly      AvailabilityStatus = "MEMBERS_ONLY"
	StatusRegionRestricted AvailabilityStatus = "REGION_RESTRICTED"
)

// IsPlayable reports whether the video is currently open for public free viewing.
func (s AvailabilityStatus) IsPlayable() bool {
	return s == StatusAvailable || s == StatusLimitedTime || s == StatusExpiringSoon
}

// AnimeVideo represents a single verified full episode or movie on YouTube.
type AnimeVideo struct {
	VideoID            string
	ChannelID          string
	ChannelName        string
	PlaylistID         *string
	AniListID          int
	EpisodeNumber      *int
	IsMovie            bool
	Title              string
	DescriptionExcerpt string
	ThumbnailURL       string
	DurationSeconds    int
	PublishedAt        time.Time
	AudioLang          string
	SubLangs           []string
	IsDub              bool
	IsEmbeddable       bool
	AllowedRegions     []string
	BlockedRegions     []string
	AvailabilityStatus AvailabilityStatus
	ExpiresAt          *time.Time
	LastVerifiedAt     *time.Time
	NotifiedNewAt      *time.Time
	NotifiedExpiringAt *time.Time
}

// IsWatchableIn evaluates YouTube regionRestriction for an ISO-3166-1 alpha-2 country code.
func (v AnimeVideo) IsWatchableIn(countryCode string) bool {
	cc := strings.ToUpper(strings.TrimSpace(countryCode))
	if cc == "" {
		return true
	}
	if len(v.AllowedRegions) > 0 {
		return slices.Contains(v.AllowedRegions, cc)
	}
	if len(v.BlockedRegions) > 0 {
		return !slices.Contains(v.BlockedRegions, cc)
	}
	return true
}

// RawYouTubeVideo holds metadata returned by YouTube Data API v3 `videos.list` or RSS.
type RawYouTubeVideo struct {
	VideoID         string
	ChannelID       string
	Title           string
	Description     string
	ThumbnailURL    string
	DurationSeconds int
	PublishedAt     time.Time
	PrivacyStatus   string // public, unlisted, private
	IsEmbeddable    bool
	AllowedRegions  []string
	BlockedRegions  []string
	IsLive          bool
	IsUpcoming      bool
}

// IngestionEvent represents a structured English telemetry record.
type IngestionEvent struct {
	Subsystem string
	Level     string
	Action    string
	ChannelID string
	AniListID int
	VideoID   string
	Message   string
}
