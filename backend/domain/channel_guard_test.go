package domain

import "testing"

func TestIsSuspiciousChannel(t *testing.T) {
	tests := []struct {
		name  string
		title string
		desc  string
		want  bool
	}{
		{"Caught fanpage Muse Hindi", "MUSE HINDI [FANPAGE]  •  36k views  •  9 hours ago", "", true},
		{"Unofficial reupload", "Anime Free Unofficial Reupload", "", true},
		{"Fandub channel", "Naruto Fandub Indonesia", "", true},
		{"Official Muse Asia", "Muse Asia", "Official Muse Communication channel", false},
		{"Official Ani-One Indonesia", "Ani-One Indonesia", "Official Medialink channel", false},
		{"Official Anime Manga Official", "Anime Manga Official", "", false},
		{"Official Full Anime TV", "フル☆アニメTV", "講談社公式", false},
		{"Official Studio Pierrot", "スタジオぴえろ【公式】", "", false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, reason := IsSuspiciousChannel(tc.title, tc.desc)
			if got != tc.want {
				t.Errorf("IsSuspiciousChannel(%q) = (%v, %q), want %v", tc.title, got, reason, tc.want)
			}
		})
	}
}
