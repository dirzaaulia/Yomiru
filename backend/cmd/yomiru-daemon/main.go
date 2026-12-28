package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/dirzaaulia/yomiru/backend/adapters/aigw"
	"github.com/dirzaaulia/yomiru/backend/adapters/anilist"
	"github.com/dirzaaulia/yomiru/backend/adapters/fcm"
	"github.com/dirzaaulia/yomiru/backend/adapters/httpapi"
	"github.com/dirzaaulia/yomiru/backend/adapters/postgres"
	"github.com/dirzaaulia/yomiru/backend/adapters/youtube"
	"github.com/dirzaaulia/yomiru/backend/usecases"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	dsn := envOr("DATABASE_URL", "")
	if dsn == "" {
		log.Fatal("[DAEMON] DATABASE_URL is required")
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatalf("[DAEMON] postgres connect failed: %v", err)
	}
	defer pool.Close()

	repo := postgres.NewRepository(pool)
	yt := youtube.NewClient(os.Getenv("YOUTUBE_API_KEY"), nil)
	al := anilist.NewClient(nil)
	ai := aigw.NewClient(os.Getenv("AI_GATEWAY_URL"), nil)
	notifier := fcm.NewClient(envOr("FIREBASE_PROJECT_ID", "yomiru-509304"), os.Getenv("FCM_ENABLED") == "true")

	syncPlaylists := usecases.NewSyncPlaylistsUseCase(repo, yt, al, ai)
	ingestUploads := usecases.NewIngestUploadsUseCase(repo, yt, ai)
	validateVideos := usecases.NewValidateVideosUseCase(repo, yt, ai)
	dispatchAlerts := usecases.NewDispatchAlertsUseCase(repo, notifier)
	autoDiscover := usecases.NewAutoDiscoverChannelsUseCase(repo, yt, yt, 150, 8)

	runFullCycle := func(c context.Context) error {
		matched, err := syncPlaylists.MatchUnmatchedFromDB(c, 250)
		if err != nil {
			log.Printf("[PLAYLIST][WARN] db rematch err=%v", err)
		} else if matched > 0 {
			log.Printf("[PLAYLIST] rematched %d existing playlists from DB", matched)
		}
		if err := ingestUploads.SyncMatchedPlaylists(c); err != nil {
			return err
		}
		if err := validateVideos.Run(c, 250); err != nil {
			return err
		}
		return dispatchAlerts.Run(c)
	}

	// Background tickers
	go runTicker(ctx, 10*time.Minute, func(c context.Context) { _ = ingestUploads.ScanRSS(c) })
	go runTicker(ctx, 6*time.Hour, func(c context.Context) {
		_ = syncPlaylists.Run(c)
		_ = runFullCycle(c)
	})
	go func() {
		// Run an initial discovery check 15s after startup instead of waiting a full 24h.
		select {
		case <-ctx.Done():
			return
		case <-time.After(15 * time.Second):
			_ = autoDiscover.Run(ctx, time.Now().UTC().YearDay())
		}
		runTicker(ctx, 24*time.Hour, func(c context.Context) { _ = autoDiscover.Run(c, time.Now().UTC().YearDay()) })
	}()
	go runTicker(ctx, 1*time.Hour, func(c context.Context) {
		_ = validateVideos.Run(c, 150)
		_ = dispatchAlerts.Run(c)
	})

	addr := envOr("HTTP_ADDR", ":8096")
	api := httpapi.NewServer(repo, os.Getenv("ADMIN_TOKEN"), runFullCycle)
	api.SetDiscoverHandler(func(c context.Context) error {
		return autoDiscover.Run(c, time.Now().UTC().YearDay())
	})
	srv := &http.Server{
		Addr:         addr,
		Handler:      api.Handler(),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 15 * time.Second,
	}

	go func() {
		log.Printf("[DAEMON] yomiru-daemon listening on %s (project=%s)", addr, envOr("FIREBASE_PROJECT_ID", "yomiru-509304"))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("[DAEMON] http server error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("[DAEMON] shutting down gracefully...")
	shutCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutCtx)
}

func runTicker(ctx context.Context, interval time.Duration, fn func(context.Context)) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			fn(ctx)
		}
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
