package domain

import (
	"regexp"
	"strconv"
	"strings"
)

var (
	nonEpisodeTerms = []string{
		"pv", "trailer", "teaser", "preview", "promo",
		"opening", "ending", "creditless", "ncop", "nced",
		"amv", "clip", "clips", "highlight", "highlights", "shorts", "reaction",
		"soundtrack", "ost", "music video", "cm", "commercial",
		"behind the scenes", "interview", "cast message", "special digest",
		"recap", "24/7", "livestream", "live stream", "生放送",
		"podcast", "audio commentary", "オーディオコメンタリー", "commentary",
		"members only", "membership", "members premiere", "会员抢先看",
		"预告", "予告", "本予告",
		"tổng hợp", "cuplikan", "funny moments", "best moments", "top 10",
		"which is your favourite", "which is your favorite",
	}

	movieTerms = []string{
		"movie", "theatrical", "full movie", "film", "劇場版", "映画",
	}

	compilationTerms = []string{
		"marathon", "full season", "all episodes", "batch", "binge",
		"complete series", "non-stop", "nonstop", "一挙", "全話", "まとめ",
		"full arc", "part 1-2", "ep 1-", "episodes 1-",
	}

	dubTerms = []string{
		"eng dub", "english dub", "dubbed", "indo dub", "dubbing",
		"sulih suara", "พากย์ไทย", "lồng tiếng", "multi-dub", "multi dub",
	}

	episodeRangePattern = regexp.MustCompile(`(?i)(?:episodes?|ep\.?|e|eps\.?|tập|ตอนที่)\s*0*(\d{1,4})\s*[-~–—to]+\s*(?:ep\.?\s*)?0*(\d{1,4})\b`)

	episodePatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)(?:episode|ep\.?|e)\s*0*(\d{1,4})\b`),
		regexp.MustCompile(`(?i)#\s*0*(\d{1,4})\b`),
		regexp.MustCompile(`(?i)(?:tập|tap|ตอนที่|bagian|eps\.?)\s*0*(\d{1,4})\b`),
		regexp.MustCompile(`第\s*0*(\d{1,4})\s*[話话集回]`),
		regexp.MustCompile(`\[0*(\d{1,4})\]`),
	}

	bracketTagPattern = regexp.MustCompile(`\[[^\]]*\]|\([^)]*\)`)
	whitespacePattern = regexp.MustCompile(`\s+`)
)

// ShouldRejectVideo returns true for PVs, trailers, OP/EDs, short clips, shorts, and live streams.
// Multi-episode continuous uploads (e.g. "Episodes 1-12", "Marathon", "Full Season") are ALLOWED
// as long as duration meets the minimum full-episode threshold.
func ShouldRejectVideo(title string, durationSeconds int) (bool, string) {
	lower := strings.ToLower(strings.TrimSpace(title))
	if lower == "" {
		return true, "empty_title"
	}
	for _, term := range nonEpisodeTerms {
		if containsWordOrPhrase(lower, term) {
			return true, "non_episode_term:" + term
		}
	}
	// Reject shorts and short clips when duration is known.
	if durationSeconds > 0 && durationSeconds < 300 {
		return true, "duration_too_short"
	}
	// If it looks like a compilation/marathon with a short duration (<30m), it's a highlight/recap clip.
	if IsCompilationTitle(title) && durationSeconds > 0 && durationSeconds < 1800 {
		return true, "compilation_too_short"
	}
	return false, ""
}

// IsCompilationTitle reports whether a title denotes continuous/combined full episodes.
func IsCompilationTitle(title string) bool {
	if _, _, ok := ParseEpisodeRange(title); ok {
		return true
	}
	lower := strings.ToLower(title)
	for _, term := range compilationTerms {
		if strings.Contains(lower, term) {
			return true
		}
	}
	return false
}

// ParseEpisodeRange extracts a continuous episode range (e.g. "Ep 1-12" -> 1, 12, true).
func ParseEpisodeRange(title string) (startEp, endEp int, ok bool) {
	m := episodeRangePattern.FindStringSubmatch(title)
	if len(m) < 3 {
		return 0, 0, false
	}
	s, err1 := strconv.Atoi(m[1])
	e, err2 := strconv.Atoi(m[2])
	if err1 != nil || err2 != nil || s <= 0 || e <= s || e > 2000 {
		return 0, 0, false
	}
	return s, e, true
}

// ShouldRejectPlaylist returns true for playlists that do not contain full episodes or movies.
func ShouldRejectPlaylist(title string) (bool, string) {
	lower := strings.ToLower(strings.TrimSpace(title))
	if lower == "" {
		return true, "empty_title"
	}
	for _, term := range []string{"pv", "trailer", "teaser", "opening", "ending", "ost", "soundtrack", "shorts", "clips", "music", "amv", "preview", "interview"} {
		if containsWordOrPhrase(lower, term) {
			return true, "non_episode_playlist:" + term
		}
	}
	return false, ""
}

// IsMovieTitle checks whether a title looks like a full anime movie.
func IsMovieTitle(title string, durationSeconds int) bool {
	if durationSeconds >= 2400 {
		return true
	}
	lower := strings.ToLower(title)
	for _, term := range movieTerms {
		if containsWordOrPhrase(lower, term) {
			return durationSeconds == 0 || durationSeconds >= 1800
		}
	}
	return false
}

// IsDubTitle detects whether a title explicitly denotes a dubbed release.
func IsDubTitle(title string) bool {
	lower := strings.ToLower(title)
	for _, term := range dubTerms {
		if strings.Contains(lower, term) {
			return true
		}
	}
	return false
}

// ParseEpisodeNumber extracts an episode number from multilingual anime video titles.
func ParseEpisodeNumber(title string) (int, bool) {
	for _, re := range episodePatterns {
		if m := re.FindStringSubmatch(title); len(m) >= 2 {
			if n, err := strconv.Atoi(m[1]); err == nil && n > 0 && n <= 2000 {
				return n, true
			}
		}
	}
	return 0, false
}

// CleanSeriesTitle strips bracketed metadata tags and separators for AniList search.
func CleanSeriesTitle(raw string) string {
	s := bracketTagPattern.ReplaceAllString(raw, " ")
	for _, sep := range []string{"|", "【", "】", "｜"} {
		s = strings.ReplaceAll(s, sep, " ")
	}
	lower := strings.ToLower(s)
	for _, noise := range []string{
		"multi-sub", "multi sub", "eng sub", "english sub", "sub indo", "indonesia sub",
		"takarir indonesia", "daftar lengkap", "lengkap", "limited-time broadcast",
		"limited time", "full episode", "full episodes", "free", "พากย์ไทย", "vietsub",
		"malay sub", "hindi dub", "telugu dub", "tagalog dub", "eng dub", "english dub",
		"ani-one", "muse asia", "muse indonesia", "muse india", "muse thailand",
		"muse vietnam", "muse malaysia", "muse philippines",
	} {
		if idx := strings.Index(lower, noise); idx >= 0 {
			s = s[:idx] + " " + s[idx+len(noise):]
			lower = strings.ToLower(s)
		}
	}
	return strings.TrimSpace(whitespacePattern.ReplaceAllString(s, " "))
}

// NormalizeTitle lowercases and strips punctuation for deterministic similarity checks.
func NormalizeTitle(raw string) string {
	var b strings.Builder
	b.Grow(len(raw))
	for _, r := range strings.ToLower(raw) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == ' ' {
			b.WriteRune(r)
		} else {
			b.WriteRune(' ')
		}
	}
	return strings.TrimSpace(whitespacePattern.ReplaceAllString(b.String(), " "))
}

// ScoreSeriesMatch computes a deterministic confidence score [0.0, 1.0] against AniList titles.
func ScoreSeriesMatch(queryTitle string, candidate AnimeSeries) float64 {
	nq := NormalizeTitle(queryTitle)
	if nq == "" {
		return 0
	}
	best := 0.0
	qTokens := tokenSet(nq)
	for _, t := range candidate.AllTitles() {
		nt := NormalizeTitle(t)
		if nt == "" {
			continue
		}
		if nq == nt {
			return 1.0
		}
		if strings.Contains(nt, nq) || strings.Contains(nq, nt) {
			score := 0.86
			if score > best {
				best = score
			}
			continue
		}
		tTokens := tokenSet(nt)
		inter := 0
		for tok := range qTokens {
			if tTokens[tok] {
				inter++
			}
		}
		union := len(qTokens) + len(tTokens) - inter
		if union > 0 {
			jaccard := float64(inter) / float64(union)
			if jaccard > best {
				best = jaccard
			}
		}
	}
	return best
}

func tokenSet(s string) map[string]bool {
	out := make(map[string]bool)
	for _, p := range strings.Fields(s) {
		if len(p) > 0 {
			out[p] = true
		}
	}
	return out
}

func containsWordOrPhrase(haystack, needle string) bool {
	if strings.Contains(needle, " ") || len([]rune(needle)) >= 4 || len(needle) != len([]rune(needle)) {
		return strings.Contains(haystack, needle)
	}
	// Short ASCII tokens like "pv", "cm", "ost", "op", "ed" require word boundaries.
	re := regexp.MustCompile(`\b` + regexp.QuoteMeta(needle) + `\b`)
	return re.MatchString(haystack)
}
