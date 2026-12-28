package main

import (
	"context"
	"encoding/json"
	"flag"
	"log"
	"os"
	"strings"

	"github.com/dirzaaulia/yomiru/backend/adapters/anilist"
	"github.com/dirzaaulia/yomiru/backend/adapters/postgres"
	"github.com/dirzaaulia/yomiru/backend/adapters/youtube"
	"github.com/dirzaaulia/yomiru/backend/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

type seedEntry struct {
	Handle      string   `json:"handle"`
	Name        string   `json:"name"`
	Category    string   `json:"category"`
	RegionGroup string   `json:"region_group"`
	AudioLang   string   `json:"audio_lang"`
	SubLangs    []string `json:"sub_langs"`
	Priority    int      `json:"priority"`
}

func main() {
	seedFile := flag.String("from-seed", "", "Path to seeds/official_handles.json")
	fromAniList := flag.Bool("from-anilist", false, "Discover YouTube channel URLs from AniList GraphQL")
	pages := flag.Int("pages", 10, "Number of AniList pages (50 anime/page) to scan")
	dryRun := flag.Bool("dry-run", false, "Log discoveries without requiring DATABASE_URL")
	flag.Parse()

	ctx := context.Background()
	yt := youtube.NewClient(os.Getenv("YOUTUBE_API_KEY"), nil)
	al := anilist.NewClient(nil)

	var repo *postgres.Repository
	if !*dryRun {
		dsn := os.Getenv("DATABASE_URL")
		if dsn == "" {
			log.Fatal("[DISCOVER] DATABASE_URL is required unless --dry-run is set")
		}
		pool, err := pgxpool.New(ctx, dsn)
		if err != nil {
			log.Fatalf("[DISCOVER] postgres connect failed: %v", err)
		}
		defer pool.Close()
		repo = postgres.NewRepository(pool)
	}

	if *seedFile != "" {
		entries, err := loadSeed(*seedFile)
		if err != nil {
			log.Fatalf("[DISCOVER] load seed failed: %v", err)
		}
		for _, e := range entries {
			if *dryRun || os.Getenv("YOUTUBE_API_KEY") == "" {
				log.Printf("[DISCOVER][DRY_RUN] seed=%s category=%s region=%s", e.Handle, e.Category, e.RegionGroup)
				continue
			}
			ch, err := yt.ResolveChannelByHandle(ctx, e.Handle)
			if err != nil {
				log.Printf("[DISCOVER][REJECTED] handle=%s err=%v", e.Handle, err)
				continue
			}
			fullCount := countFullEpisodes(ctx, yt, ch.ChannelID)
			if fullCount == 0 {
				log.Printf("[DISCOVER][SKIP_NO_FULL_EP] handle=%s id=%s", e.Handle, ch.ChannelID)
				continue
			}
			ch.Name = e.Name
			ch.RegionGroup = e.RegionGroup
			ch.DefaultAudioLang = e.AudioLang
			ch.DefaultSubLangs = e.SubLangs
			ch.Priority = e.Priority
			if err := repo.UpsertChannel(ctx, *ch); err != nil {
				log.Printf("[DISCOVER][WARN] upsert handle=%s err=%v", e.Handle, err)
				continue
			}
			_ = repo.RecordQuota(ctx, "default_units", 2)
			log.Printf("[DISCOVER][VERIFIED] handle=%s id=%s sample_full_eps=%d", e.Handle, ch.ChannelID, fullCount)
		}
	}

	if *fromAniList {
		found, err := al.DiscoverYouTubeChannels(ctx, *pages)
		if err != nil {
			log.Fatalf("[DISCOVER] anilist scan failed: %v", err)
		}
		log.Printf("[DISCOVER][ANILIST] found %d unique YouTube channel URLs across %d pages", len(found), *pages)
		for _, ch := range found {
			log.Printf("[DISCOVER][CANDIDATE] url=%s handle=%s id=%s", ch.SourceURL, ch.Handle, ch.ChannelID)
		}
	}
}

func loadSeed(path string) ([]seedEntry, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var entries []seedEntry
	if err := json.Unmarshal(data, &entries); err != nil {
		return nil, err
	}
	return entries, nil
}

func countFullEpisodes(ctx context.Context, yt *youtube.Client, channelID string) int {
	entries, err := yt.FetchChannelRSS(ctx, channelID)
	if err != nil || len(entries) == 0 {
		return 0
	}
	ids := make([]string, 0, len(entries))
	for _, e := range entries {
		if strings.TrimSpace(e.VideoID) != "" {
			ids = append(ids, e.VideoID)
		}
	}
	raws, err := yt.GetVideosBatch(ctx, ids)
	if err != nil {
		return 0
	}
	count := 0
	for _, r := range raws {
		if reject, _ := domain.ShouldRejectVideo(r.Title, r.DurationSeconds); !reject && r.PrivacyStatus == "public" {
			count++
		}
	}
	return count
}
