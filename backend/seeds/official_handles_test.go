package seeds

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/dirzaaulia/yomiru/backend/domain"
)

func TestOfficialHandlesSeedIntegrity(t *testing.T) {
	data, err := os.ReadFile("official_handles.json")
	if err != nil {
		t.Fatalf("read seed file: %v", err)
	}
	var entries []struct {
		ChannelID   string   `json:"channel_id"`
		Handle      string   `json:"handle"`
		Name        string   `json:"name"`
		Category    string   `json:"category"`
		RegionGroup string   `json:"region_group"`
		SubLangs    []string `json:"sub_langs"`
	}
	if err := json.Unmarshal(data, &entries); err != nil {
		t.Fatalf("unmarshal seed: %v", err)
	}
	if len(entries) < 45 {
		t.Fatalf("expected >= 45 verified official channels, got %d", len(entries))
	}

	validCats := map[string]bool{"ANIME": true, "DONGHUA": true, "FRANCHISE": true, "STUDIO": true}
	seenHandles := map[string]bool{}
	seenIDs := map[string]bool{}
	foundAnimeMangaOfficial := false

	for _, e := range entries {
		if !strings.HasPrefix(e.ChannelID, "UC") {
			t.Errorf("channel_id must be verified UC... ID for %s, got %q", e.Handle, e.ChannelID)
		}
		if seenIDs[e.ChannelID] {
			t.Errorf("duplicate channel_id: %s", e.ChannelID)
		}
		seenIDs[e.ChannelID] = true

		if !strings.HasPrefix(e.Handle, "@") {
			t.Errorf("handle must start with @: %q", e.Handle)
		}
		key := strings.ToLower(e.Handle)
		if seenHandles[key] {
			t.Errorf("duplicate handle: %s", e.Handle)
		}
		seenHandles[key] = true

		if bad, reason := domain.IsSuspiciousChannel(e.Name, ""); bad {
			t.Errorf("suspicious channel name in seed %s (%s): %s", e.Handle, e.Name, reason)
		}
		if !validCats[e.Category] {
			t.Errorf("invalid category %q for %s", e.Category, e.Handle)
		}
		if len(e.SubLangs) == 0 {
			t.Errorf("missing sub_langs for %s", e.Handle)
		}
		if strings.EqualFold(e.Handle, "@AnimeMangaOfficial") {
			foundAnimeMangaOfficial = true
		}
	}

	if !foundAnimeMangaOfficial {
		t.Fatal("expected @AnimeMangaOfficial to be included in official_handles.json")
	}
}
