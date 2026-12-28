package anilist

import "testing"

func TestParseYouTubeChannelURL(t *testing.T) {
	tests := []struct {
		raw       string
		wantOK    bool
		wantID    string
		wantHdl   string
	}{
		{"https://www.youtube.com/@MuseAsia", true, "", "@MuseAsia"},
		{"https://www.youtube.com/@AnimeMangaOfficial/videos", true, "", "@AnimeMangaOfficial"},
		{"https://www.youtube.com/channel/UC0wNSTMWIL3qaorLx0jie6A", true, "UC0wNSTMWIL3qaorLx0jie6A", ""},
		{"https://www.youtube.com/c/GundamInfo", true, "", "@GundamInfo"},
		{"https://www.crunchyroll.com/series/123", false, "", ""},
		{"https://www.youtube.com/watch?v=dQw4w9WgXcQ", false, "", ""},
	}

	for _, tc := range tests {
		got, ok := ParseYouTubeChannelURL(tc.raw)
		if ok != tc.wantOK {
			t.Errorf("ParseYouTubeChannelURL(%q) ok=%v, want %v", tc.raw, ok, tc.wantOK)
			continue
		}
		if got.ChannelID != tc.wantID || got.Handle != tc.wantHdl {
			t.Errorf("ParseYouTubeChannelURL(%q) = %+v, want id=%q handle=%q", tc.raw, got, tc.wantID, tc.wantHdl)
		}
	}
}
