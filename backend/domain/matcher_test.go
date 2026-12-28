package domain

import "testing"

func TestShouldRejectVideoComprehensive(t *testing.T) {
	tests := []struct {
		name     string
		title    string
		duration int
		reject   bool
	}{
		// MUST ACCEPT: Single full episodes
		{"Standard episode", "Frieren: Beyond Journey's End - Episode 01 [Muse Asia]", 1440, false},
		{"Multi-sub episode", "Dandadan Episode 1 [Multi-Sub]", 1420, false},
		{"Japanese full episode", "葬送のフリーレン 第1話", 1430, false},
		{"Vietnamese episode", "Spy x Family Tập 5 [Muse Vietnam]", 1400, false},
		{"Thai episode", "Demon Slayer ตอนที่ 7", 1450, false},
		{"Short format TV_SHORT", "Mini Anime Episode 1", 320, false},

		// MUST ACCEPT: Full movies
		{"Full movie", "Mobile Suit Gundam: Hathaway (Full Movie)", 5700, false},
		{"Anime movie JP", "劇場版 呪術廻戦 0", 6300, false},

		// MUST ACCEPT: Continuous / multi-episode full compilations (user requirement!)
		{"Episode range marathon", "One Punch Man Episodes 1-12 Full Season [Muse Asia]", 16800, false},
		{"Marathon hyphen", "Attack on Titan Ep 1-6 Marathon", 8400, false},
		{"JP full binge", "【全話一挙】人気アニメ 第1話〜第12話", 17000, false},
		{"Long anime manga official upload", "Anime Full Episodes Part 1 (Continuous)", 5400, false},
		{"All episodes binge", "Frieren All Episodes Binge Watch", 18000, false},

		// MUST REJECT: Clips, PVs, trailers, OP/ED, AMVs, shorts, recaps, reactions
		{"Official trailer PV", "Solo Leveling Season 2 Official Trailer PV", 120, true},
		{"Creditless OP", "Frieren Opening Theme Creditless", 90, true},
		{"Creditless ED", "Dandadan Ending Theme NCED", 95, true},
		{"Short clip", "Epic Fight Clip #Shorts", 45, true},
		{"Highlight video", "Anime Highlights Short", 180, true},
		{"Best moments clip", "Top 10 Best Moments from Demon Slayer", 600, true},
		{"Funny moments clip", "Anya Funny Moments Compilation", 480, true},
		{"AMV", "Jujutsu Kaisen Fight AMV", 210, true},
		{"Reaction", "Anime Episode 1 Reaction", 1200, true},
		{"Interview", "Voice Actor Interview Special", 900, true},
		{"Short video under 5m", "Random Anime Scene", 240, true},
		{"Short marathon fakeout (<30m)", "One Piece Marathon", 900, true},
		{"Short ep range clip (<30m)", "Naruto Ep 1-3", 600, true},
		{"24/7 livestream", "Anime 24/7 Livestream", 3600, true},
		{"Members only", "Episode 5 [Members Only]", 1440, true},
		{"Recap digest", "Season 1 Full Recap", 1500, true},
		// Real-world noise caught during live YouTube API audit
		{"RetroCrush Podcast", "Accel World and Hikaru No Go HEAT UP | Retrocrush Podcast Ep 98", 3600, true},
		{"TOHO audio commentary", "ミニチュアアニメ スタッフオーディオコメンタリー第12話", 1800, true},
		{"Pony Canyon livestream", "TVアニメ 活動報告生放送 7駅目", 3600, true},
		{"Tencent members premiere", "【会员抢先看 Members Premiere】MULTI SUB《大王饶命 第3季》", 1400, true},
		{"RetroCrush poll compilation", "Which Is Your Favourite? | The BEST Shoujo Anime Compilation", 1500, true},
		{"Empty title", "", 1440, true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, reason := ShouldRejectVideo(tc.title, tc.duration)
			if got != tc.reject {
				t.Errorf("ShouldRejectVideo(%q, %d) = (%v, %q), want %v", tc.title, tc.duration, got, reason, tc.reject)
			}
		})
	}
}

func TestParseEpisodeRange(t *testing.T) {
	tests := []struct {
		title   string
		startEp int
		endEp   int
		ok      bool
	}{
		{"One Punch Man Episodes 1-12 [Muse Asia]", 1, 12, true},
		{"Frieren Ep 1~4 Multi-Sub", 1, 4, true},
		{"Naruto Ep. 5 to 10", 5, 10, true},
		{"Demon Slayer Episode 1", 0, 0, false},
		{"Your Name Full Movie", 0, 0, false},
	}

	for _, tc := range tests {
		s, e, ok := ParseEpisodeRange(tc.title)
		if ok != tc.ok || s != tc.startEp || e != tc.endEp {
			t.Errorf("ParseEpisodeRange(%q) = (%d, %d, %v), want (%d, %d, %v)", tc.title, s, e, ok, tc.startEp, tc.endEp, tc.ok)
		}
	}
}

func TestParseEpisodeNumber(t *testing.T) {
	tests := []struct {
		title string
		want  int
		ok    bool
	}{
		{"Frieren - Episode 01 [Muse Asia]", 1, true},
		{"Dandadan Ep.12 [Multi-Sub]", 12, true},
		{"One Piece #1089", 1089, true},
		{"Jujutsu Kaisen 第23話", 23, true},
		{"Spy x Family Tập 5", 5, true},
		{"Demon Slayer ตอนที่ 7", 7, true},
		{"Gundam [03] Sub Indo", 3, true},
		{"Your Name Full Movie", 0, false},
	}

	for _, tc := range tests {
		got, ok := ParseEpisodeNumber(tc.title)
		if ok != tc.ok || got != tc.want {
			t.Errorf("ParseEpisodeNumber(%q) = (%d, %v), want (%d, %v)", tc.title, got, ok, tc.want, tc.ok)
		}
	}
}

func TestScoreSeriesMatch(t *testing.T) {
	series := AnimeSeries{
		AniListID:    154587,
		TitleRomaji:  "Sousou no Frieren",
		TitleEnglish: "Frieren: Beyond Journey's End",
	}

	if got := ScoreSeriesMatch("Frieren: Beyond Journey's End", series); got != 1.0 {
		t.Fatalf("expected exact match 1.0, got %f", got)
	}
	if got := ScoreSeriesMatch("Sousou no Frieren Season 1 [Multi-Sub]", series); got < 0.85 {
		t.Fatalf("expected strong match >= 0.85, got %f", got)
	}
	if got := ScoreSeriesMatch("One Punch Man", series); got > 0.3 {
		t.Fatalf("expected low score <= 0.3, got %f", got)
	}
}

func TestWatchabilityInCountry(t *testing.T) {
	allowOnly := AnimeVideo{AllowedRegions: []string{"ID", "SG", "MY"}}
	if !allowOnly.IsWatchableIn("id") {
		t.Fatal("expected ID to be watchable")
	}
	if allowOnly.IsWatchableIn("US") {
		t.Fatal("expected US to be blocked")
	}

	blockOnly := AnimeVideo{BlockedRegions: []string{"JP", "KR"}}
	if !blockOnly.IsWatchableIn("ID") {
		t.Fatal("expected ID to be watchable")
	}
	if blockOnly.IsWatchableIn("JP") {
		t.Fatal("expected JP to be blocked")
	}
}
