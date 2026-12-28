package anilist

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/dirzaaulia/yomiru/backend/domain"
)

const (
	defaultEndpoint    = "https://graphql.anilist.co"
	defaultMinInterval = 1400 * time.Millisecond // ~42 req/min (safely under AniList rate limit)
)

const searchQuery = `
query ($search: String!, $perPage: Int!) {
  Page(page: 1, perPage: $perPage) {
    media(search: $search, type: ANIME, sort: [SEARCH_MATCH, POPULARITY_DESC]) {
      id
      idMal
      format
      status
      episodes
      season
      seasonYear
      synonyms
      title {
        romaji
        english
        native
      }
      coverImage {
        large
      }
      bannerImage
    }
  }
}`

// Client implements ports.AniListClient over AniList's public GraphQL endpoint
// with built-in pacing, 429 retry/backoff, and in-memory query caching.
type Client struct {
	httpClient  *http.Client
	endpoint    string
	minInterval time.Duration

	mu      sync.Mutex
	lastReq time.Time
	cache   map[string][]domain.AnimeSeries
}

func NewClient(httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 15 * time.Second}
	}
	return &Client{
		httpClient:  httpClient,
		endpoint:    defaultEndpoint,
		minInterval: defaultMinInterval,
		cache:       make(map[string][]domain.AnimeSeries),
	}
}

func (c *Client) SearchAnime(ctx context.Context, query string, perPage int) ([]domain.AnimeSeries, error) {
	if perPage <= 0 {
		perPage = 8
	}
	cacheKey := strings.ToLower(strings.TrimSpace(query)) + "|" + strconv.Itoa(perPage)
	c.mu.Lock()
	if cached, ok := c.cache[cacheKey]; ok {
		c.mu.Unlock()
		return cached, nil
	}
	c.mu.Unlock()

	payload := map[string]any{
		"query": searchQuery,
		"variables": map[string]any{
			"search":  query,
			"perPage": perPage,
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	backoffs := []time.Duration{5 * time.Second, 15 * time.Second, 30 * time.Second}
	var lastErr error
	for attempt := 0; attempt <= len(backoffs); attempt++ {
		if err := c.waitTurn(ctx); err != nil {
			return nil, err
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json")

		resp, err := c.httpClient.Do(req)
		if err != nil {
			lastErr = err
			if attempt < len(backoffs) {
				if err := sleepCtx(ctx, backoffs[attempt]); err != nil {
					return nil, err
				}
				continue
			}
			return nil, lastErr
		}

		if resp.StatusCode == http.StatusTooManyRequests {
			wait := backoffs[min(attempt, len(backoffs)-1)]
			if ra := resp.Header.Get("Retry-After"); ra != "" {
				if secs, parseErr := strconv.Atoi(ra); parseErr == nil && secs > 0 && secs <= 120 {
					wait = time.Duration(secs) * time.Second
				}
			}
			resp.Body.Close()
			lastErr = fmt.Errorf("anilist http 429 (retry after %s)", wait)
			if attempt < len(backoffs) {
				if err := sleepCtx(ctx, wait); err != nil {
					return nil, err
				}
				continue
			}
			return nil, lastErr
		}

		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			return nil, fmt.Errorf("anilist http %d", resp.StatusCode)
		}

		var parsed struct {
			Data struct {
				Page struct {
					Media []struct {
						ID         int      `json:"id"`
						IDMal      *int     `json:"idMal"`
						Format     string   `json:"format"`
						Status     string   `json:"status"`
						Episodes   *int     `json:"episodes"`
						Season     string   `json:"season"`
						SeasonYear *int     `json:"seasonYear"`
						Synonyms   []string `json:"synonyms"`
						Title      struct {
							Romaji  string `json:"romaji"`
							English string `json:"english"`
							Native  string `json:"native"`
						} `json:"title"`
						CoverImage struct {
							Large string `json:"large"`
						} `json:"coverImage"`
						BannerImage string `json:"bannerImage"`
					} `json:"media"`
				} `json:"Page"`
			} `json:"data"`
		}
		err = json.NewDecoder(resp.Body).Decode(&parsed)
		resp.Body.Close()
		if err != nil {
			return nil, err
		}

		out := make([]domain.AnimeSeries, 0, len(parsed.Data.Page.Media))
		for _, m := range parsed.Data.Page.Media {
			out = append(out, domain.AnimeSeries{
				AniListID:      m.ID,
				MalID:          m.IDMal,
				TitleRomaji:    m.Title.Romaji,
				TitleEnglish:   m.Title.English,
				TitleNative:    m.Title.Native,
				Synonyms:       m.Synonyms,
				Format:         domain.MediaFormat(m.Format),
				Status:         m.Status,
				EpisodesTotal:  m.Episodes,
				CoverImageURL:  m.CoverImage.Large,
				BannerImageURL: m.BannerImage,
				Season:         m.Season,
				SeasonYear:     m.SeasonYear,
				LastSyncedAt:   time.Now().UTC(),
			})
		}

		c.mu.Lock()
		c.cache[cacheKey] = out
		c.mu.Unlock()
		return out, nil
	}
	return nil, lastErr
}

func (c *Client) waitTurn(ctx context.Context) error {
	c.mu.Lock()
	next := c.lastReq.Add(c.minInterval)
	now := time.Now()
	var wait time.Duration
	if next.After(now) {
		wait = next.Sub(now)
		c.lastReq = next
	} else {
		c.lastReq = now
	}
	c.mu.Unlock()
	if wait > 0 {
		return sleepCtx(ctx, wait)
	}
	return nil
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}
