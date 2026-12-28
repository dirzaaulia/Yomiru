package aigw

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/dirzaaulia/yomiru/backend/domain"
)

// Client talks to the Oracle VM AI Gateway (`jarvis-gateway:8080`) for disambiguation.
type Client struct {
	baseURL    string
	httpClient *http.Client
}

func NewClient(baseURL string, httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 20 * time.Second}
	}
	return &Client{
		baseURL:    strings.TrimRight(baseURL, "/"),
		httpClient: httpClient,
	}
}

func (c *Client) MatchPlaylistToSeries(ctx context.Context, playlistTitle, description string, candidates []domain.AnimeSeries) (int, float64, error) {
	if c.baseURL == "" || len(candidates) == 0 {
		return 0, 0, fmt.Errorf("ai gateway unavailable")
	}
	var sb strings.Builder
	sb.WriteString("Match this YouTube anime playlist to the best AniList candidate. Return JSON only: {\"anilist_id\":int,\"confidence\":float}.\n")
	sb.WriteString("Playlist: " + playlistTitle + "\n")
	if description != "" {
		sb.WriteString("Description: " + truncate(description, 240) + "\n")
	}
	sb.WriteString("Candidates:\n")
	for _, cand := range candidates {
		fmt.Fprintf(&sb, "- id=%d romaji=%q english=%q format=%s year=%v\n", cand.AniListID, cand.TitleRomaji, cand.TitleEnglish, cand.Format, cand.SeasonYear)
	}

	raw, err := c.complete(ctx, sb.String())
	if err != nil {
		return 0, 0, err
	}
	var res struct {
		AniListID  int     `json:"anilist_id"`
		Confidence float64 `json:"confidence"`
	}
	if err := json.Unmarshal([]byte(extractJSON(raw)), &res); err != nil {
		return 0, 0, err
	}
	return res.AniListID, res.Confidence, nil
}

func (c *Client) ExtractExpiryDate(ctx context.Context, title, description string) (*time.Time, error) {
	if c.baseURL == "" {
		return nil, fmt.Errorf("ai gateway unavailable")
	}
	prompt := fmt.Sprintf(
		"Extract the free streaming expiration date from this YouTube anime listing if explicitly stated. Return JSON only: {\"expires_at\":\"YYYY-MM-DD\" or null}.\nTitle: %s\nDescription: %s",
		title,
		truncate(description, 400),
	)
	raw, err := c.complete(ctx, prompt)
	if err != nil {
		return nil, err
	}
	var res struct {
		ExpiresAt *string `json:"expires_at"`
	}
	if err := json.Unmarshal([]byte(extractJSON(raw)), &res); err != nil {
		return nil, err
	}
	if res.ExpiresAt == nil || *res.ExpiresAt == "" {
		return nil, nil
	}
	t, err := time.Parse("2006-01-02", *res.ExpiresAt)
	if err != nil {
		return nil, err
	}
	end := time.Date(t.Year(), t.Month(), t.Day(), 23, 59, 59, 0, time.UTC)
	return &end, nil
}

func (c *Client) complete(ctx context.Context, prompt string) (string, error) {
	body, err := json.Marshal(map[string]any{
		"messages": []map[string]string{{"role": "user", "content": prompt}},
	})
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("ai gateway http %d", resp.StatusCode)
	}
	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", err
	}
	if len(out.Choices) == 0 {
		return "", fmt.Errorf("ai gateway empty response")
	}
	return out.Choices[0].Message.Content, nil
}

func extractJSON(raw string) string {
	start := strings.IndexByte(raw, '{')
	end := strings.LastIndexByte(raw, '}')
	if start >= 0 && end > start {
		return raw[start : end+1]
	}
	return raw
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max]
}
