package youtube

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/dirzaaulia/yomiru/backend/domain"
)

const apiBase = "https://www.googleapis.com/youtube/v3"

var isoDurationPattern = regexp.MustCompile(`PT(?:(\d+)H)?(?:(\d+)M)?(?:(\d+)S)?`)

// Client implements ports.YouTubeClient using YouTube Data API v3 and Atom RSS.
type Client struct {
	apiKey     string
	httpClient *http.Client
}

func NewClient(apiKey string, httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 20 * time.Second}
	}
	return &Client{apiKey: apiKey, httpClient: httpClient}
}

func (c *Client) ResolveChannelByHandle(ctx context.Context, handle string) (*domain.OfficialChannel, error) {
	if c.apiKey == "" {
		return nil, fmt.Errorf("youtube api key is empty")
	}
	h := strings.TrimPrefix(strings.TrimSpace(handle), "@")
	q := url.Values{
		"part":      {"snippet,contentDetails"},
		"forHandle": {h},
		"key":       {c.apiKey},
	}
	var resp struct {
		Items []struct {
			ID      string `json:"id"`
			Snippet struct {
				Title       string `json:"title"`
				CustomURL   string `json:"customUrl"`
			} `json:"snippet"`
			ContentDetails struct {
				RelatedPlaylists struct {
					Uploads string `json:"uploads"`
				} `json:"relatedPlaylists"`
			} `json:"contentDetails"`
		} `json:"items"`
	}
	if err := c.getJSON(ctx, "/channels", q, &resp); err != nil {
		return nil, err
	}
	if len(resp.Items) == 0 {
		return nil, fmt.Errorf("channel handle @%s not found", h)
	}
	item := resp.Items[0]
	customHandle := item.Snippet.CustomURL
	if customHandle == "" {
		customHandle = "@" + h
	}
	return &domain.OfficialChannel{
		ChannelID:         item.ID,
		Handle:            customHandle,
		Name:              item.Snippet.Title,
		RegionGroup:       "GLOBAL",
		DefaultAudioLang:  "ja",
		DefaultSubLangs:   []string{"en"},
		UploadsPlaylistID: item.ContentDetails.RelatedPlaylists.Uploads,
		Priority:          100,
		IsActive:          true,
	}, nil
}

func (c *Client) ListChannelPlaylists(ctx context.Context, channelID string, maxResults int) ([]domain.ChannelPlaylist, error) {
	if maxResults <= 0 || maxResults > 50 {
		maxResults = 50
	}
	q := url.Values{
		"part":       {"snippet,contentDetails"},
		"channelId":  {channelID},
		"maxResults": {strconv.Itoa(maxResults)},
		"key":        {c.apiKey},
	}
	var resp struct {
		Items []struct {
			ID      string `json:"id"`
			Snippet struct {
				Title       string `json:"title"`
				Description string `json:"description"`
			} `json:"snippet"`
			ContentDetails struct {
				ItemCount int `json:"itemCount"`
			} `json:"contentDetails"`
		} `json:"items"`
	}
	if err := c.getJSON(ctx, "/playlists", q, &resp); err != nil {
		return nil, err
	}
	out := make([]domain.ChannelPlaylist, 0, len(resp.Items))
	for _, item := range resp.Items {
		out = append(out, domain.ChannelPlaylist{
			PlaylistID:       item.ID,
			ChannelID:        channelID,
			Title:            item.Snippet.Title,
			Description:      item.Snippet.Description,
			MatchSource:      "UNMATCHED",
			AudioLang:        "ja",
			IsDub:            domain.IsDubTitle(item.Snippet.Title),
			AvailabilityType: domain.AvailabilityUnknown,
			ItemCount:        item.ContentDetails.ItemCount,
		})
	}
	return out, nil
}

func (c *Client) ListPlaylistVideoIDs(ctx context.Context, playlistID string, maxResults int) ([]string, error) {
	if maxResults <= 0 || maxResults > 50 {
		maxResults = 50
	}
	q := url.Values{
		"part":       {"contentDetails"},
		"playlistId": {playlistID},
		"maxResults": {strconv.Itoa(maxResults)},
		"key":        {c.apiKey},
	}
	var resp struct {
		Items []struct {
			ContentDetails struct {
				VideoID string `json:"videoId"`
			} `json:"contentDetails"`
		} `json:"items"`
	}
	if err := c.getJSON(ctx, "/playlistItems", q, &resp); err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(resp.Items))
	for _, item := range resp.Items {
		if item.ContentDetails.VideoID != "" {
			ids = append(ids, item.ContentDetails.VideoID)
		}
	}
	return ids, nil
}

// GetVideosBatch fetches up to 50 video IDs in a single 1-unit `videos.list` call.
func (c *Client) GetVideosBatch(ctx context.Context, videoIDs []string) ([]domain.RawYouTubeVideo, error) {
	if len(videoIDs) == 0 {
		return nil, nil
	}
	if len(videoIDs) > 50 {
		videoIDs = videoIDs[:50]
	}
	q := url.Values{
		"part": {"snippet,contentDetails,status,liveStreamingDetails"},
		"id":   {strings.Join(videoIDs, ",")},
		"key":  {c.apiKey},
	}
	var resp struct {
		Items []struct {
			ID      string `json:"id"`
			Snippet struct {
				ChannelID    string    `json:"channelId"`
				Title        string    `json:"title"`
				Description  string    `json:"description"`
				PublishedAt  time.Time `json:"publishedAt"`
				LiveContent  string    `json:"liveBroadcastContent"`
				Thumbnails   struct {
					High   struct{ URL string `json:"url"` } `json:"high"`
					Medium struct{ URL string `json:"url"` } `json:"medium"`
				} `json:"thumbnails"`
			} `json:"snippet"`
			ContentDetails struct {
				Duration          string `json:"duration"`
				RegionRestriction struct {
					Allowed []string `json:"allowed"`
					Blocked []string `json:"blocked"`
				} `json:"regionRestriction"`
			} `json:"contentDetails"`
			Status struct {
				PrivacyStatus string `json:"privacyStatus"`
				Embeddable    bool   `json:"embeddable"`
			} `json:"status"`
		} `json:"items"`
	}
	if err := c.getJSON(ctx, "/videos", q, &resp); err != nil {
		return nil, err
	}

	out := make([]domain.RawYouTubeVideo, 0, len(resp.Items))
	for _, it := range resp.Items {
		thumb := it.Snippet.Thumbnails.High.URL
		if thumb == "" {
			thumb = it.Snippet.Thumbnails.Medium.URL
		}
		out = append(out, domain.RawYouTubeVideo{
			VideoID:         it.ID,
			ChannelID:       it.Snippet.ChannelID,
			Title:           it.Snippet.Title,
			Description:     it.Snippet.Description,
			ThumbnailURL:    thumb,
			DurationSeconds: parseISODuration(it.ContentDetails.Duration),
			PublishedAt:     it.Snippet.PublishedAt,
			PrivacyStatus:   it.Status.PrivacyStatus,
			IsEmbeddable:    it.Status.Embeddable,
			AllowedRegions:  it.ContentDetails.RegionRestriction.Allowed,
			BlockedRegions:  it.ContentDetails.RegionRestriction.Blocked,
			IsLive:          it.Snippet.LiveContent == "live",
			IsUpcoming:      it.Snippet.LiveContent == "upcoming",
		})
	}
	return out, nil
}

// SearchChannelsByRegion runs a targeted YouTube `search.list` query for long-form videos
// in any ISO-3166-1 alpha-2 country code (`regionCode`) without relying on local IP location.
func (c *Client) SearchChannelsByRegion(ctx context.Context, regionCode, language, query string, maxResults int) ([]domain.ChannelProbeResult, error) {
	if maxResults <= 0 || maxResults > 25 {
		maxResults = 25
	}
	q := url.Values{
		"part":              {"snippet"},
		"type":              {"video"},
		"videoDuration":     {"long"},
		"maxResults":        {strconv.Itoa(maxResults)},
		"regionCode":        {strings.ToUpper(strings.TrimSpace(regionCode))},
		"relevanceLanguage": {strings.TrimSpace(language)},
		"q":                 {query},
		"key":               {c.apiKey},
	}
	var resp struct {
		Items []struct {
			Snippet struct {
				ChannelID    string `json:"channelId"`
				ChannelTitle string `json:"channelTitle"`
			} `json:"snippet"`
		} `json:"items"`
	}
	if err := c.getJSON(ctx, "/search", q, &resp); err != nil {
		return nil, err
	}
	seen := make(map[string]bool)
	out := make([]domain.ChannelProbeResult, 0, len(resp.Items))
	for _, it := range resp.Items {
		cid := it.Snippet.ChannelID
		if cid == "" || seen[cid] {
			continue
		}
		seen[cid] = true
		out = append(out, domain.ChannelProbeResult{
			ChannelID: cid,
			Title:     it.Snippet.ChannelTitle,
		})
	}
	return out, nil
}

func (c *Client) getJSON(ctx context.Context, path string, query url.Values, dst any) error {
	endpoint := apiBase + path + "?" + query.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("youtube api %s http %d", path, resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(dst)
}

func parseISODuration(raw string) int {
	m := isoDurationPattern.FindStringSubmatch(raw)
	if len(m) == 0 {
		return 0
	}
	var total int
	if m[1] != "" {
		if h, err := strconv.Atoi(m[1]); err == nil {
			total += h * 3600
		}
	}
	if m[2] != "" {
		if min, err := strconv.Atoi(m[2]); err == nil {
			total += min * 60
		}
	}
	if m[3] != "" {
		if sec, err := strconv.Atoi(m[3]); err == nil {
			total += sec
		}
	}
	return total
}
