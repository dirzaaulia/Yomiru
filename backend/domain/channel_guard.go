package domain

import "strings"

var suspiciousChannelTerms = []string{
	"fanpage", "fan page", "fan club", "fanclub", "unofficial",
	"reupload", "re-upload", "fandub", "fan dub", "editz",
	"amv channel", "clips only", "clip channel", "memes",
	"views  •", "hours ago", "days ago",
}

// IsSuspiciousChannel rejects fanpages, unofficial reuploaders, and clickbait impostor titles.
func IsSuspiciousChannel(title, description string) (bool, string) {
	lowerTitle := strings.ToLower(strings.TrimSpace(title))
	if lowerTitle == "" {
		return true, "empty_channel_title"
	}
	for _, term := range suspiciousChannelTerms {
		if strings.Contains(lowerTitle, term) {
			return true, "suspicious_channel_term:" + term
		}
	}
	lowerDesc := strings.ToLower(description)
	for _, term := range []string{"not official", "fan-made channel", "unofficial channel"} {
		if strings.Contains(lowerDesc, term) {
			return true, "suspicious_description:" + term
		}
	}
	return false, ""
}
