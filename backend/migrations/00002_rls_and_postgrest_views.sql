-- 00002_rls_and_postgrest_views.sql
-- Read-only web_anon role, RLS policies, public views, and country-aware RPCs for PostgREST

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'web_anon') THEN
        CREATE ROLE web_anon NOLOGIN;
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'yomiru_daemon') THEN
        CREATE ROLE yomiru_daemon NOLOGIN;
    END IF;
END
$$;

GRANT USAGE ON SCHEMA public TO web_anon;
GRANT USAGE ON SCHEMA public TO yomiru_daemon;

-- Public read-only access on catalog tables
GRANT SELECT ON public.official_channels TO web_anon;
GRANT SELECT ON public.anime_series TO web_anon;
GRANT SELECT ON public.anime_videos TO web_anon;

-- Full write access strictly for daemon role
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO yomiru_daemon;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO yomiru_daemon;

-- Enable RLS
ALTER TABLE public.official_channels ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.anime_series ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.channel_playlists ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.anime_videos ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.ingestion_events ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.quota_usage_daily ENABLE ROW LEVEL SECURITY;

-- Public read policies
DROP POLICY IF EXISTS p_official_channels_anon_read ON public.official_channels;
CREATE POLICY p_official_channels_anon_read ON public.official_channels
    FOR SELECT TO web_anon USING (is_active = TRUE);

DROP POLICY IF EXISTS p_anime_series_anon_read ON public.anime_series;
CREATE POLICY p_anime_series_anon_read ON public.anime_series
    FOR SELECT TO web_anon USING (TRUE);

DROP POLICY IF EXISTS p_anime_videos_anon_read ON public.anime_videos;
CREATE POLICY p_anime_videos_anon_read ON public.anime_videos
    FOR SELECT TO web_anon
    USING (availability_status IN ('AVAILABLE', 'LIMITED_TIME', 'EXPIRING_SOON'));

-- Daemon full-access policies
DROP POLICY IF EXISTS p_official_channels_daemon ON public.official_channels;
CREATE POLICY p_official_channels_daemon ON public.official_channels FOR ALL TO yomiru_daemon USING (TRUE) WITH CHECK (TRUE);
DROP POLICY IF EXISTS p_anime_series_daemon ON public.anime_series;
CREATE POLICY p_anime_series_daemon ON public.anime_series FOR ALL TO yomiru_daemon USING (TRUE) WITH CHECK (TRUE);
DROP POLICY IF EXISTS p_channel_playlists_daemon ON public.channel_playlists;
CREATE POLICY p_channel_playlists_daemon ON public.channel_playlists FOR ALL TO yomiru_daemon USING (TRUE) WITH CHECK (TRUE);
DROP POLICY IF EXISTS p_anime_videos_daemon ON public.anime_videos;
CREATE POLICY p_anime_videos_daemon ON public.anime_videos FOR ALL TO yomiru_daemon USING (TRUE) WITH CHECK (TRUE);
DROP POLICY IF EXISTS p_ingestion_events_daemon ON public.ingestion_events;
CREATE POLICY p_ingestion_events_daemon ON public.ingestion_events FOR ALL TO yomiru_daemon USING (TRUE) WITH CHECK (TRUE);
DROP POLICY IF EXISTS p_quota_usage_daily_daemon ON public.quota_usage_daily;
CREATE POLICY p_quota_usage_daily_daemon ON public.quota_usage_daily FOR ALL TO yomiru_daemon USING (TRUE) WITH CHECK (TRUE);

-- Public directory view
CREATE OR REPLACE VIEW public.v_active_channels AS
SELECT
    channel_id,
    handle,
    name,
    region_group,
    default_audio_lang,
    default_sub_langs,
    priority
FROM public.official_channels
WHERE is_active = TRUE
ORDER BY priority ASC, name ASC;

GRANT SELECT ON public.v_active_channels TO web_anon;

-- Helper: evaluate YouTube regionRestriction against viewer ISO-3166-1 alpha-2 country code
CREATE OR REPLACE FUNCTION public.is_region_watchable(
    p_allowed TEXT[],
    p_blocked TEXT[],
    p_country TEXT
) RETURNS BOOLEAN
LANGUAGE sql
IMMUTABLE
AS $$
    SELECT
        CASE
            WHEN p_country IS NULL OR btrim(p_country) = '' THEN TRUE
            WHEN COALESCE(array_length(p_allowed, 1), 0) > 0 THEN UPPER(btrim(p_country)) = ANY(p_allowed)
            WHEN COALESCE(array_length(p_blocked, 1), 0) > 0 THEN NOT (UPPER(btrim(p_country)) = ANY(p_blocked))
            ELSE TRUE
        END;
$$;

-- Country-aware episode resolver RPC for PostgREST
CREATE OR REPLACE FUNCTION public.get_anime_episodes_for_country(
    p_anilist_id INT,
    p_country TEXT DEFAULT 'ID'
)
RETURNS TABLE (
    video_id TEXT,
    channel_id TEXT,
    channel_name TEXT,
    episode_number INT,
    is_movie BOOLEAN,
    title TEXT,
    thumbnail_url TEXT,
    duration_seconds INT,
    published_at TIMESTAMPTZ,
    audio_lang TEXT,
    sub_langs TEXT[],
    is_dub BOOLEAN,
    is_embeddable BOOLEAN,
    availability_status TEXT,
    expires_at TIMESTAMPTZ
)
LANGUAGE sql
STABLE
SECURITY DEFINER
AS $$
    SELECT
        v.video_id,
        v.channel_id,
        c.name AS channel_name,
        v.episode_number,
        v.is_movie,
        v.title,
        v.thumbnail_url,
        v.duration_seconds,
        v.published_at,
        v.audio_lang,
        v.sub_langs,
        v.is_dub,
        v.is_embeddable,
        v.availability_status,
        v.expires_at
    FROM public.anime_videos v
    JOIN public.official_channels c ON c.channel_id = v.channel_id
    WHERE v.anilist_id = p_anilist_id
      AND v.availability_status IN ('AVAILABLE', 'LIMITED_TIME', 'EXPIRING_SOON')
      AND (v.expires_at IS NULL OR v.expires_at > NOW())
      AND public.is_region_watchable(v.allowed_regions, v.blocked_regions, p_country)
    ORDER BY
        COALESCE(v.episode_number, 0) ASC,
        v.is_embeddable DESC,
        c.priority ASC,
        v.published_at DESC;
$$;

GRANT EXECUTE ON FUNCTION public.get_anime_episodes_for_country(INT, TEXT) TO web_anon;

-- Discovery catalog RPC for PostgREST
-- p_filter: 'all' | 'new' | 'expiring_soon' | 'free_forever' | 'movies'
CREATE OR REPLACE FUNCTION public.get_available_anime_catalog(
    p_country TEXT DEFAULT 'ID',
    p_filter TEXT DEFAULT 'all',
    p_limit INT DEFAULT 24,
    p_offset INT DEFAULT 0
)
RETURNS TABLE (
    anilist_id INT,
    title_romaji TEXT,
    title_english TEXT,
    format TEXT,
    cover_image_url TEXT,
    banner_image_url TEXT,
    season_year INT,
    available_episodes BIGINT,
    latest_published_at TIMESTAMPTZ,
    earliest_expires_at TIMESTAMPTZ,
    has_embeddable BOOLEAN
)
LANGUAGE sql
STABLE
SECURITY DEFINER
AS $$
    SELECT
        s.anilist_id,
        s.title_romaji,
        s.title_english,
        s.format,
        s.cover_image_url,
        s.banner_image_url,
        s.season_year,
        COUNT(DISTINCT COALESCE(v.episode_number, 0)) AS available_episodes,
        MAX(v.published_at) AS latest_published_at,
        MIN(v.expires_at) AS earliest_expires_at,
        BOOL_OR(v.is_embeddable) AS has_embeddable
    FROM public.anime_series s
    JOIN public.anime_videos v ON v.anilist_id = s.anilist_id
    WHERE v.availability_status IN ('AVAILABLE', 'LIMITED_TIME', 'EXPIRING_SOON')
      AND (v.expires_at IS NULL OR v.expires_at > NOW())
      AND public.is_region_watchable(v.allowed_regions, v.blocked_regions, p_country)
      AND (
          p_filter = 'all'
          OR (p_filter = 'new' AND v.published_at >= NOW() - INTERVAL '14 days')
          OR (p_filter = 'expiring_soon' AND v.expires_at IS NOT NULL AND v.expires_at <= NOW() + INTERVAL '14 days')
          OR (p_filter = 'free_forever' AND v.availability_status = 'AVAILABLE' AND v.expires_at IS NULL)
          OR (p_filter = 'movies' AND v.is_movie = TRUE)
      )
    GROUP BY s.anilist_id
    ORDER BY
        CASE WHEN p_filter = 'expiring_soon' THEN MIN(v.expires_at) END ASC NULLS LAST,
        MAX(v.published_at) DESC
    LIMIT LEAST(GREATEST(p_limit, 1), 100)
    OFFSET GREATEST(p_offset, 0);
$$;

GRANT EXECUTE ON FUNCTION public.get_available_anime_catalog(TEXT, TEXT, INT, INT) TO web_anon;
