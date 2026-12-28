-- 00004_channel_categories_and_candidates.sql
-- Adds global channel categorization and staging table for AniList reverse-discovery.

ALTER TABLE public.official_channels
    ADD COLUMN IF NOT EXISTS category TEXT NOT NULL DEFAULT 'ANIME', -- ANIME, DONGHUA, FRANCHISE, STUDIO
    ADD COLUMN IF NOT EXISTS source   TEXT NOT NULL DEFAULT 'SEED';  -- SEED, ANILIST, MANUAL

CREATE TABLE IF NOT EXISTS public.channel_candidates (
    candidate_id         BIGSERIAL PRIMARY KEY,
    handle               TEXT,
    channel_id           TEXT,
    source_url           TEXT NOT NULL,
    discovered_from      TEXT NOT NULL DEFAULT 'SEED', -- SEED, ANILIST
    category             TEXT NOT NULL DEFAULT 'ANIME',
    region_group         TEXT NOT NULL DEFAULT 'GLOBAL',
    sample_full_episodes INT NOT NULL DEFAULT 0,
    status               TEXT NOT NULL DEFAULT 'PENDING', -- PENDING, VERIFIED, REJECTED
    reject_reason        TEXT,
    last_checked_at      TIMESTAMPTZ,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (source_url)
);

CREATE INDEX IF NOT EXISTS idx_channel_candidates_status
    ON public.channel_candidates (status);

ALTER TABLE public.channel_candidates ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS p_channel_candidates_daemon ON public.channel_candidates;
CREATE POLICY p_channel_candidates_daemon ON public.channel_candidates
    FOR ALL TO yomiru_daemon USING (TRUE) WITH CHECK (TRUE);

-- Expose category in public directory view
DROP VIEW IF EXISTS public.v_active_channels;
CREATE VIEW public.v_active_channels AS
SELECT
    channel_id,
    handle,
    name,
    category,
    region_group,
    default_audio_lang,
    default_sub_langs,
    priority
FROM public.official_channels
WHERE is_active = TRUE
ORDER BY priority ASC, name ASC;

GRANT SELECT ON public.v_active_channels TO web_anon;
