package domain

import "time"

// MediaFormat mirrors AniList MediaFormat values supported by Yomiru.
type MediaFormat string

const (
	FormatTV      MediaFormat = "TV"
	FormatTVShort MediaFormat = "TV_SHORT"
	FormatOVA     MediaFormat = "OVA"
	FormatONA     MediaFormat = "ONA"
	FormatSpecial MediaFormat = "SPECIAL"
	FormatMovie   MediaFormat = "MOVIE"
)

// AnimeSeries represents an anime entry anchored to AniList.
type AnimeSeries struct {
	AniListID      int
	MalID          *int
	TitleRomaji    string
	TitleEnglish   string
	TitleNative    string
	Synonyms       []string
	Format         MediaFormat
	Status         string
	EpisodesTotal  *int
	CoverImageURL  string
	BannerImageURL string
	Season         string
	SeasonYear     *int
	LastSyncedAt   time.Time
}

// AllTitles returns every non-empty title variant for deterministic matching.
func (s AnimeSeries) AllTitles() []string {
	out := make([]string, 0, 3+len(s.Synonyms))
	if s.TitleRomaji != "" {
		out = append(out, s.TitleRomaji)
	}
	if s.TitleEnglish != "" {
		out = append(out, s.TitleEnglish)
	}
	if s.TitleNative != "" {
		out = append(out, s.TitleNative)
	}
	out = append(out, s.Synonyms...)
	return out
}
