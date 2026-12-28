package youtube

import (
	"context"
	"encoding/xml"
	"fmt"
	"net/http"
	"time"

	"github.com/dirzaaulia/yomiru/backend/domain"
)

type atomFeed struct {
	Entries []struct {
		VideoID   string    `xml:"http://www.youtube.com/xml/schemas/2015 videoId"`
		ChannelID string    `xml:"http://www.youtube.com/xml/schemas/2015 channelId"`
		Title     string    `xml:"title"`
		Published time.Time `xml:"published"`
	} `xml:"entry"`
}

// FetchChannelRSS reads the 0-quota YouTube Atom feed for an official channel.
func (c *Client) FetchChannelRSS(ctx context.Context, channelID string) ([]domain.RawYouTubeVideo, error) {
	feedURL := fmt.Sprintf("https://www.youtube.com/feeds/videos.xml?channel_id=%s", channelID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, feedURL, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("youtube rss http %d", resp.StatusCode)
	}

	var feed atomFeed
	if err := xml.NewDecoder(resp.Body).Decode(&feed); err != nil {
		return nil, err
	}

	out := make([]domain.RawYouTubeVideo, 0, len(feed.Entries))
	for _, e := range feed.Entries {
		if e.VideoID == "" {
			continue
		}
		out = append(out, domain.RawYouTubeVideo{
			VideoID:       e.VideoID,
			ChannelID:     e.ChannelID,
			Title:         e.Title,
			PublishedAt:   e.Published,
			PrivacyStatus: "public",
			IsEmbeddable:  true,
		})
	}
	return out, nil
}
