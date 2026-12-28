package anilist

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/dirzaaulia/yomiru/backend/domain"
)

const defaultEndpoint = "https://graphql.anilist.co"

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

// Client implements ports.AniListClient over AniList's public GraphQL endpoint.
type Client struct {
	httpClient *http.Client
	endpoint   string
}

func NewClient(httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 15 * time.Second}
	}
	return &Client{httpClient: httpClient, endpoint: defaultEndpoint}
}

func (c *Client) SearchAnime(ctx context.Context, query string, perPage int) ([]domain.AnimeSeries, error) {
	if perPage <= 0 {
		perPage = 8
	}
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

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("anilist http %d", resp.StatusCode)
	}

	var parsed struct {
		Data struct {
			Page struct {
				Media []struct {
					ID          int      `json:"id"`
					IDMal       *int     `json:"idMal"`
					Format      string   `json:"format"`
					Status      string   `json:"status"`
					Episodes    *int     `json:"episodes"`
					Season      string   `json:"season"`
					SeasonYear  *int     `json:"seasonYear"`
					Synonyms    []string `json:"synonyms"`
					Title       struct {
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
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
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
	return out, nil
}
