-- 00001_initial_schema.sql
-- Yomiru Anime YouTube Pipeline — PostgreSQL 16 baseline schema
-- Database: yomiru_anime (isolated on shared Oracle Always Free ARM64 VM)

CREATE TABLE IF NOT EXISTS public.official_channels (
    channel_id              TEXT PRIMARY KEY,
    handle                  TEXT NOT NULL UNIQUE,
    name                    TEXT NOT NULL,
    region_group            TEXT NOT NULL DEFAULT 'GLOBAL', -- GLOBAL, SEA, ID, TH, VN, TW, JP, NA
    default_audio_lang      TEXT NOT NULL DEFAULT 'ja',
    default_sub_langs       TEXT[] NOT NULL DEFAULT ARRAY['en'],
    uploads_playlist_id     TEXT,
    priority                INT NOT NULL DEFAULT 100,
    is_active               BOOLEAN NOT NULL DEFAULT TRUE,
    last_rss_checked_at     TIMESTAMPTZ,
    last_playlist_checked_at TIMESTAMPTZ,
    created_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS public.anime_series (
    anilist_id          INT PRIMARY KEY,
    mal_id              INT,
    title_romaji        TEXT NOT NULL,
    title_english       TEXT,
    title_native        TEXT,
    synonyms            TEXT[] NOT NULL DEFAULT '{}',
    format              TEXT NOT NULL DEFAULT 'TV', -- TV, TV_SHORT, OVA, ONA, SPECIAL, MOVIE
    status              TEXT NOT NULL DEFAULT 'RELEASING',
    episodes_total      INT,
    cover_image_url     TEXT,
    banner_image_url    TEXT,
    season              TEXT,
    season_year         INT,
    last_synced_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS public.channel_playlists (
    playlist_id         TEXT PRIMARY KEY,
    channel_id          TEXT NOT NULL REFERENCES public.official_channels(channel_id) ON DELETE CASCADE,
    title               TEXT NOT NULL,
    description         TEXT NOT NULL DEFAULT '',
    anilist_id          INT REFERENCES public.anime_series(anilist_id) ON DELETE SET NULL,
    match_confidence    DOUBLE PRECISION NOT NULL DEFAULT 0.0,
    match_source        TEXT NOT NULL DEFAULT 'UNMATCHED', -- EXACT, AI, MANUAL, UNMATCHED
    audio_lang          TEXT NOT NULL DEFAULT 'ja',
    sub_langs           TEXT[] NOT NULL DEFAULT '{}',
    is_dub              BOOLEAN NOT NULL DEFAULT FALSE,
    availability_type   TEXT NOT NULL DEFAULT 'UNKNOWN', -- FREE_FOREVER, LIMITED_TIME, UNKNOWN
    expires_at          TIMESTAMPTZ,
    item_count          INT NOT NULL DEFAULT 0,
    is_ignored          BOOLEAN NOT NULL DEFAULT FALSE,
    last_synced_at      TIMESTAMPTZ,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_channel_playlists_channel
    ON public.channel_playlists (channel_id);
CREATE INDEX IF NOT EXISTS idx_channel_playlists_anilist
    ON public.channel_playlists (anilist_id) WHERE anilist_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS public.anime_videos (
    video_id            TEXT PRIMARY KEY,
    channel_id          TEXT NOT NULL REFERENCES public.official_channels(channel_id) ON DELETE CASCADE,
    playlist_id         TEXT REFERENCES public.channel_playlists(playlist_id) ON DELETE SET NULL,
    anilist_id          INT NOT NULL REFERENCES public.anime_series(anilist_id) ON DELETE CASCADE,
    episode_number      INT,
    is_movie            BOOLEAN NOT NULL DEFAULT FALSE,
    title               TEXT NOT NULL,
    description_excerpt TEXT NOT NULL DEFAULT '',
    thumbnail_url       TEXT,
    duration_seconds    INT NOT NULL DEFAULT 0,
    published_at        TIMESTAMPTZ NOT NULL,
    audio_lang          TEXT NOT NULL DEFAULT 'ja',
    sub_langs           TEXT[] NOT NULL DEFAULT '{}',
    is_dub              BOOLEAN NOT NULL DEFAULT FALSE,
    is_embeddable       BOOLEAN NOT NULL DEFAULT TRUE,
    allowed_regions     TEXT[] NOT NULL DEFAULT '{}', -- empty means no explicit allowlist
    blocked_regions     TEXT[] NOT NULL DEFAULT '{}',
    availability_status TEXT NOT NULL DEFAULT 'AVAILABLE',
    -- AVAILABLE, LIMITED_TIME, EXPIRING_SOON, PRIVATE, UNLISTED, DELETED, MEMBERS_ONLY, REGION_RESTRICTED
    expires_at          TIMESTAMPTZ,
    last_verified_at    TIMESTAMPTZ,
    notified_new_at     TIMESTAMPTZ,
    notified_expiring_at TIMESTAMPTZ,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_availability_status CHECK (
        availability_status IN (
            'AVAILABLE',
            'LIMITED_TIME',
            'EXPIRING_SOON',
            'PRIVATE',
            'UNLISTED',
            'DELETED',
            'MEMBERS_ONLY',
            'REGION_RESTRICTED'
        )
    )
);

CREATE INDEX IF NOT EXISTS idx_anime_videos_anilist_ep
    ON public.anime_videos (anilist_id, episode_number, availability_status);
CREATE INDEX IF NOT EXISTS idx_anime_videos_expiry
    ON public.anime_videos (expires_at)
    WHERE expires_at IS NOT NULL AND availability_status IN ('AVAILABLE', 'LIMITED_TIME', 'EXPIRING_SOON');
CREATE INDEX IF NOT EXISTS idx_anime_videos_published
    ON public.anime_videos (published_at DESC)
    WHERE availability_status IN ('AVAILABLE', 'LIMITED_TIME', 'EXPIRING_SOON');
CREATE INDEX IF NOT EXISTS idx_anime_videos_verify_queue
    ON public.anime_videos (last_verified_at NULLS FIRST);

CREATE TABLE IF NOT EXISTS public.ingestion_events (
    id                  BIGSERIAL PRIMARY KEY,
    subsystem           TEXT NOT NULL, -- PLAYLIST, RSS, WEBSUB, VALIDATE, EXPIRY, FCM, HTTP
    level               TEXT NOT NULL DEFAULT 'INFO',
    action              TEXT NOT NULL, -- [PROCESS], [LINKED], [REJECTED], [EXPIRED], [ALERT], etc.
    channel_id          TEXT,
    anilist_id          INT,
    video_id            TEXT,
    message             TEXT NOT NULL,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_ingestion_events_created
    ON public.ingestion_events (created_at DESC);

CREATE TABLE IF NOT EXISTS public.quota_usage_daily (
    usage_date          DATE NOT NULL,
    bucket              TEXT NOT NULL, -- default_units, search_calls
    units_used          INT NOT NULL DEFAULT 0,
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (usage_date, bucket)
);
