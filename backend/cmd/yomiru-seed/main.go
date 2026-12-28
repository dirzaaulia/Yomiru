package main

import (
	"context"
	"flag"
	"log"
	"os"
	"strings"

	"github.com/dirzaaulia/yomiru/backend/adapters/aigw"
	"github.com/dirzaaulia/yomiru/backend/adapters/anilist"
	"github.com/dirzaaulia/yomiru/backend/adapters/postgres"
	"github.com/dirzaaulia/yomiru/backend/adapters/youtube"
	"github.com/dirzaaulia/yomiru/backend/usecases"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	handlesFlag := flag.String("resolve-handles", "", "Comma-separated YouTube handles to resolve & upsert (e.g. @MuseAsia,@AniOneID)")
	runSync := flag.Bool("sync", true, "Run playlist discovery and episode ingestion")
	validateLimit := flag.Int("validate", 150, "Number of videos to re-validate via videos.list")
	flag.Parse()

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("[SEED] DATABASE_URL is required")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatalf("[SEED] postgres connect failed: %v", err)
	}
	defer pool.Close()

	repo := postgres.NewRepository(pool)
	yt := youtube.NewClient(os.Getenv("YOUTUBE_API_KEY"), nil)
	al := anilist.NewClient(nil)
	ai := aigw.NewClient(os.Getenv("AI_GATEWAY_URL"), nil)

	if strings.TrimSpace(*handlesFlag) != "" {
		for _, h := range strings.Split(*handlesFlag, ",") {
			h = strings.TrimSpace(h)
			if h == "" {
				continue
			}
			ch, err := yt.ResolveChannelByHandle(ctx, h)
			if err != nil {
				log.Printf("[SEED][WARN] resolve handle=%s err=%v", h, err)
				continue
			}
			_ = repo.RecordQuota(ctx, "default_units", 1)
			if err := repo.UpsertChannel(ctx, *ch); err != nil {
				log.Printf("[SEED][WARN] upsert channel=%s err=%v", ch.ChannelID, err)
				continue
			}
			log.Printf("[SEED][CHANNEL] resolved %s -> %s (%s)", h, ch.ChannelID, ch.Name)
		}
	}

	if *runSync {
		syncPlaylists := usecases.NewSyncPlaylistsUseCase(repo, yt, al, ai)
		if err := syncPlaylists.Run(ctx); err != nil {
			log.Fatalf("[SEED] playlist sync failed: %v", err)
		}
		ingest := usecases.NewIngestUploadsUseCase(repo, yt, ai)
		if err := ingest.SyncMatchedPlaylists(ctx); err != nil {
			log.Fatalf("[SEED] episode ingest failed: %v", err)
		}
	}

	if *validateLimit > 0 {
		validator := usecases.NewValidateVideosUseCase(repo, yt, ai)
		if err := validator.Run(ctx, *validateLimit); err != nil {
			log.Fatalf("[SEED] validate failed: %v", err)
		}
	}

	log.Println("[SEED] complete")
}
