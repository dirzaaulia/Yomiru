package anilist

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

const discoverQuery = `
query ($page: Int!, $perPage: Int!) {
  Page(page: $page, perPage: $perPage) {
    media(type: ANIME, sort: [TRENDING_DESC, POPULARITY_DESC]) {
      id
      externalLinks {
        site
        type
        url
      }
      streamingEpisodes {
        site
        url
      }
    }
  }
}`

// DiscoveredChannel represents a unique YouTube URL harvested from AniList.
type DiscoveredChannel struct {
	SourceURL string
	Handle    string
	ChannelID string
}

// DiscoverYouTubeChannels scans AniList trending/popular anime externalLinks & streamingEpisodes
// and extracts unique official YouTube channel references across all countries.
func (c *Client) DiscoverYouTubeChannels(ctx context.Context, pages int) ([]DiscoveredChannel, error) {
	if pages <= 0 {
		pages = 5
	}
	seen := make(map[string]DiscoveredChannel)
	for p := 1; p <= pages; p++ {
		payload := map[string]any{
			"query": discoverQuery,
			"variables": map[string]any{
				"page":    p,
				"perPage": 50,
			},
		}
		body, err := json.Marshal(payload)
		if err != nil {
			return nil, err
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := c.httpClient.Do(req)
		if err != nil {
			return nil, err
		}
		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			return nil, fmt.Errorf("anilist discover http %d", resp.StatusCode)
		}
		var parsed struct {
			Data struct {
				Page struct {
					Media []struct {
						ExternalLinks []struct {
							Site string `json:"site"`
							Type string `json:"type"`
							URL  string `json:"url"`
						} `json:"externalLinks"`
						StreamingEpisodes []struct {
							Site string `json:"site"`
							URL  string `json:"url"`
						} `json:"streamingEpisodes"`
					} `json:"media"`
				} `json:"Page"`
			} `json:"data"`
		}
		err = json.NewDecoder(resp.Body).Decode(&parsed)
		resp.Body.Close()
		if err != nil {
			return nil, err
		}

		for _, m := range parsed.Data.Page.Media {
			for _, link := range m.ExternalLinks {
				if ch, ok := ParseYouTubeChannelURL(link.URL); ok {
					seen[ch.SourceURL] = ch
				}
			}
			for _, ep := range m.StreamingEpisodes {
				if ch, ok := ParseYouTubeChannelURL(ep.URL); ok {
					seen[ch.SourceURL] = ch
				}
			}
		}
	}

	out := make([]DiscoveredChannel, 0, len(seen))
	for _, ch := range seen {
		out = append(out, ch)
	}
	return out, nil
}

// ParseYouTubeChannelURL extracts normalized YouTube channel references (`@handle` or `UC...` ID).
func ParseYouTubeChannelURL(raw string) (DiscoveredChannel, bool) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" {
		return DiscoveredChannel{}, false
	}
	host := strings.ToLower(u.Host)
	if !strings.Contains(host, "youtube.com") {
		return DiscoveredChannel{}, false
	}
	path := strings.Trim(u.Path, "/")
	if path == "" {
		return DiscoveredChannel{}, false
	}

	parts := strings.Split(path, "/")
	switch {
	case strings.HasPrefix(parts[0], "@"):
		h := parts[0]
		return DiscoveredChannel{
			SourceURL: "https://www.youtube.com/" + h,
			Handle:    h,
		}, true
	case parts[0] == "channel" && len(parts) >= 2 && strings.HasPrefix(parts[1], "UC"):
		id := parts[1]
		return DiscoveredChannel{
			SourceURL: "https://www.youtube.com/channel/" + id,
			ChannelID: id,
		}, true
	case (parts[0] == "c" || parts[0] == "user") && len(parts) >= 2:
		return DiscoveredChannel{
			SourceURL: "https://www.youtube.com/" + parts[0] + "/" + parts[1],
			Handle:    "@" + parts[1],
		}, true
	default:
		return DiscoveredChannel{}, false
	}
}
