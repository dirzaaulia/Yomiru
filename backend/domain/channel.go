package domain

import "time"

// OfficialChannel represents a verified anime licensor or publisher YouTube channel.
type OfficialChannel struct {
	ChannelID             string
	Handle                string
	Name                  string
	RegionGroup           string
	DefaultAudioLang      string
	DefaultSubLangs       []string
	UploadsPlaylistID     string
	Priority              int
	IsActive              bool
	LastRSSCheckedAt      *time.Time
	LastPlaylistCheckedAt *time.Time
}

// AvailabilityType tracks whether a playlist or video is free forever or limited-time.
type AvailabilityType string

const (
	AvailabilityUnknown      AvailabilityType = "UNKNOWN"
	AvailabilityFreeForever  AvailabilityType = "FREE_FOREVER"
	AvailabilityLimitedTime  AvailabilityType = "LIMITED_TIME"
)

// ChannelPlaylist represents an official series playlist discovered on a channel.
type ChannelPlaylist struct {
	PlaylistID       string
	ChannelID        string
	Title            string
	Description      string
	AniListID        *int
	MatchConfidence  float64
	MatchSource      string // EXACT, AI, MANUAL, UNMATCHED
	AudioLang        string
	SubLangs         []string
	IsDub            bool
	AvailabilityType AvailabilityType
	ExpiresAt        *time.Time
	ItemCount        int
	IsIgnored        bool
	LastSyncedAt     *time.Time
}
