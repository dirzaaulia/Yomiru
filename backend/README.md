# Yomiru Backend — Official Free YouTube Anime Pipeline

Standalone Go backend (hexagonal architecture adapted from `FootballClips/core-go`) that discovers, verifies, maps, and serves **official, legal, free anime episodes & movies on YouTube** anchored to **AniList IDs**.

## Infrastructure
- **Database**: PostgreSQL 16 (`yomiru_anime`, isolated on the shared Oracle Always Free ARM64 VM)
- **GCP / Firebase Project**: `yomiru-509304` (dedicated YouTube Data API v3 key + FCM topic `anime_{anilist_id}`)
- **Edge Read API**: PostgREST at `edge.yomiru.dirzaaulia.com` (`get_anime_episodes_for_country`, `get_available_anime_catalog`)
- **Daemon HTTP API**: Go service at `api.yomiru.dirzaaulia.com` (`/health`, `/v1/playback/{anilistID}/{episode}?country=ID`, `/v1/admin/telemetry`, `/v1/admin/sync`, `/websub`)

## Quick Start

```powershell
cd D:\Android\Projects\Yomiru\backend
go test -v -race ./...
go build ./cmd/yomiru-daemon
go build ./cmd/yomiru-seed
```

## Database Setup

Run migrations in order on the `yomiru_anime` database:
1. `migrations/00001_initial_schema.sql`
2. `migrations/00002_rls_and_postgrest_views.sql`
3. `migrations/00003_seed_official_channels.sql`

## Seeding Additional Channels

Resolve verified channel handles at runtime without guessing IDs:

```bash
export DATABASE_URL="postgres://..."
export YOUTUBE_API_KEY="YOUR_YOMIRU_PROJECT_KEY"
./yomiru-seed --resolve-handles="@MuseAsia,@AniOneID,@MuseThailand,@MuseVietnam,@AniOneThailand,@AniOneVietnam,@AniplusAsia"
```
