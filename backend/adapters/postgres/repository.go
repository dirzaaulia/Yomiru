package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/dirzaaulia/yomiru/backend/domain"
	"github.com/dirzaaulia/yomiru/backend/ports"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository implements ports.Repository backed by PostgreSQL 16 (pgxpool).
type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) ListActiveChannels(ctx context.Context) ([]domain.OfficialChannel, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT channel_id, handle, name, region_group, default_audio_lang, default_sub_langs,
		       COALESCE(uploads_playlist_id, ''), priority, is_active, last_rss_checked_at, last_playlist_checked_at
		FROM public.official_channels
		WHERE is_active = TRUE
		ORDER BY priority ASC, name ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.OfficialChannel
	for rows.Next() {
		var ch domain.OfficialChannel
		if err := rows.Scan(
			&ch.ChannelID, &ch.Handle, &ch.Name, &ch.RegionGroup,
			&ch.DefaultAudioLang, &ch.DefaultSubLangs, &ch.UploadsPlaylistID,
			&ch.Priority, &ch.IsActive, &ch.LastRSSCheckedAt, &ch.LastPlaylistCheckedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, ch)
	}
	return out, rows.Err()
}

func (r *Repository) UpsertChannel(ctx context.Context, ch domain.OfficialChannel) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO public.official_channels (
			channel_id, handle, name, region_group, default_audio_lang, default_sub_langs,
			uploads_playlist_id, priority, is_active, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,NOW())
		ON CONFLICT (channel_id) DO UPDATE SET
			handle = EXCLUDED.handle,
			name = EXCLUDED.name,
			uploads_playlist_id = COALESCE(EXCLUDED.uploads_playlist_id, public.official_channels.uploads_playlist_id),
			updated_at = NOW()`,
		ch.ChannelID, ch.Handle, ch.Name, ch.RegionGroup, ch.DefaultAudioLang,
		ch.DefaultSubLangs, ch.UploadsPlaylistID, ch.Priority, ch.IsActive,
	)
	return err
}

func (r *Repository) MarkChannelRSSChecked(ctx context.Context, channelID string, at time.Time) error {
	_, err := r.pool.Exec(ctx, `UPDATE public.official_channels SET last_rss_checked_at = $2, updated_at = NOW() WHERE channel_id = $1`, channelID, at)
	return err
}

func (r *Repository) MarkChannelPlaylistsChecked(ctx context.Context, channelID string, at time.Time) error {
	_, err := r.pool.Exec(ctx, `UPDATE public.official_channels SET last_playlist_checked_at = $2, updated_at = NOW() WHERE channel_id = $1`, channelID, at)
	return err
}

func (r *Repository) UpsertAnimeSeries(ctx context.Context, s domain.AnimeSeries) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO public.anime_series (
			anilist_id, mal_id, title_romaji, title_english, title_native, synonyms,
			format, status, episodes_total, cover_image_url, banner_image_url,
			season, season_year, last_synced_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,NOW())
		ON CONFLICT (anilist_id) DO UPDATE SET
			mal_id = COALESCE(EXCLUDED.mal_id, public.anime_series.mal_id),
			title_romaji = EXCLUDED.title_romaji,
			title_english = EXCLUDED.title_english,
			title_native = EXCLUDED.title_native,
			synonyms = EXCLUDED.synonyms,
			format = EXCLUDED.format,
			status = EXCLUDED.status,
			episodes_total = EXCLUDED.episodes_total,
			cover_image_url = EXCLUDED.cover_image_url,
			banner_image_url = EXCLUDED.banner_image_url,
			season = EXCLUDED.season,
			season_year = EXCLUDED.season_year,
			last_synced_at = NOW()`,
		s.AniListID, s.MalID, s.TitleRomaji, s.TitleEnglish, s.TitleNative, s.Synonyms,
		string(s.Format), s.Status, s.EpisodesTotal, s.CoverImageURL, s.BannerImageURL,
		s.Season, s.SeasonYear,
	)
	return err
}

func (r *Repository) UpsertPlaylist(ctx context.Context, p domain.ChannelPlaylist) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO public.channel_playlists (
			playlist_id, channel_id, title, description, anilist_id, match_confidence,
			match_source, audio_lang, sub_langs, is_dub, availability_type, expires_at,
			item_count, is_ignored, last_synced_at, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,NOW())
		ON CONFLICT (playlist_id) DO UPDATE SET
			title = EXCLUDED.title,
			description = EXCLUDED.description,
			anilist_id = COALESCE(EXCLUDED.anilist_id, public.channel_playlists.anilist_id),
			match_confidence = GREATEST(EXCLUDED.match_confidence, public.channel_playlists.match_confidence),
			match_source = CASE WHEN EXCLUDED.anilist_id IS NOT NULL THEN EXCLUDED.match_source ELSE public.channel_playlists.match_source END,
			availability_type = EXCLUDED.availability_type,
			expires_at = COALESCE(EXCLUDED.expires_at, public.channel_playlists.expires_at),
			item_count = EXCLUDED.item_count,
			is_ignored = EXCLUDED.is_ignored,
			last_synced_at = EXCLUDED.last_synced_at,
			updated_at = NOW()`,
		p.PlaylistID, p.ChannelID, p.Title, p.Description, p.AniListID, p.MatchConfidence,
		p.MatchSource, p.AudioLang, p.SubLangs, p.IsDub, string(p.AvailabilityType), p.ExpiresAt,
		p.ItemCount, p.IsIgnored, p.LastSyncedAt,
	)
	return err
}

func (r *Repository) ListMatchedPlaylists(ctx context.Context, channelID string) ([]domain.ChannelPlaylist, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT playlist_id, channel_id, title, description, anilist_id, match_confidence,
		       match_source, audio_lang, sub_langs, is_dub, availability_type, expires_at,
		       item_count, is_ignored, last_synced_at
		FROM public.channel_playlists
		WHERE channel_id = $1 AND anilist_id IS NOT NULL AND is_ignored = FALSE`, channelID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.ChannelPlaylist
	for rows.Next() {
		var p domain.ChannelPlaylist
		var avail string
		if err := rows.Scan(
			&p.PlaylistID, &p.ChannelID, &p.Title, &p.Description, &p.AniListID,
			&p.MatchConfidence, &p.MatchSource, &p.AudioLang, &p.SubLangs, &p.IsDub,
			&avail, &p.ExpiresAt, &p.ItemCount, &p.IsIgnored, &p.LastSyncedAt,
		); err != nil {
			return nil, err
		}
		p.AvailabilityType = domain.AvailabilityType(avail)
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *Repository) UpsertVideo(ctx context.Context, v domain.AnimeVideo) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO public.anime_videos (
			video_id, channel_id, playlist_id, anilist_id, episode_number, is_movie,
			title, description_excerpt, thumbnail_url, duration_seconds, published_at,
			audio_lang, sub_langs, is_dub, is_embeddable, allowed_regions, blocked_regions,
			availability_status, expires_at, last_verified_at, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,COALESCE($13::text[],'{}'),$14,$15,COALESCE($16::text[],'{}'),COALESCE($17::text[],'{}'),$18,$19,$20,NOW())
		ON CONFLICT (video_id) DO UPDATE SET
			playlist_id = COALESCE(EXCLUDED.playlist_id, public.anime_videos.playlist_id),
			title = EXCLUDED.title,
			description_excerpt = EXCLUDED.description_excerpt,
			thumbnail_url = COALESCE(EXCLUDED.thumbnail_url, public.anime_videos.thumbnail_url),
			duration_seconds = CASE WHEN EXCLUDED.duration_seconds > 0 THEN EXCLUDED.duration_seconds ELSE public.anime_videos.duration_seconds END,
			is_embeddable = EXCLUDED.is_embeddable,
			allowed_regions = COALESCE(EXCLUDED.allowed_regions, '{}'::text[]),
			blocked_regions = COALESCE(EXCLUDED.blocked_regions, '{}'::text[]),
			availability_status = EXCLUDED.availability_status,
			expires_at = COALESCE(EXCLUDED.expires_at, public.anime_videos.expires_at),
			last_verified_at = COALESCE(EXCLUDED.last_verified_at, public.anime_videos.last_verified_at),
			updated_at = NOW()`,
		v.VideoID, v.ChannelID, v.PlaylistID, v.AniListID, v.EpisodeNumber, v.IsMovie,
		v.Title, v.DescriptionExcerpt, v.ThumbnailURL, v.DurationSeconds, v.PublishedAt,
		v.AudioLang, v.SubLangs, v.IsDub, v.IsEmbeddable, v.AllowedRegions, v.BlockedRegions,
		string(v.AvailabilityStatus), v.ExpiresAt, v.LastVerifiedAt,
	)
	return err
}

func (r *Repository) GetVideoByID(ctx context.Context, videoID string) (*domain.AnimeVideo, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT video_id, channel_id, playlist_id, anilist_id, episode_number, is_movie,
		       title, description_excerpt, COALESCE(thumbnail_url,''), duration_seconds,
		       published_at, audio_lang, sub_langs, is_dub, is_embeddable,
		       allowed_regions, blocked_regions, availability_status, expires_at, last_verified_at
		FROM public.anime_videos WHERE video_id = $1`, videoID)
	var v domain.AnimeVideo
	var status string
	if err := row.Scan(
		&v.VideoID, &v.ChannelID, &v.PlaylistID, &v.AniListID, &v.EpisodeNumber, &v.IsMovie,
		&v.Title, &v.DescriptionExcerpt, &v.ThumbnailURL, &v.DurationSeconds,
		&v.PublishedAt, &v.AudioLang, &v.SubLangs, &v.IsDub, &v.IsEmbeddable,
		&v.AllowedRegions, &v.BlockedRegions, &status, &v.ExpiresAt, &v.LastVerifiedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	v.AvailabilityStatus = domain.AvailabilityStatus(status)
	return &v, nil
}

func (r *Repository) ListVideosForValidation(ctx context.Context, limit int) ([]domain.AnimeVideo, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := r.pool.Query(ctx, `
		SELECT video_id, channel_id, playlist_id, anilist_id, episode_number, is_movie,
		       title, description_excerpt, COALESCE(thumbnail_url,''), duration_seconds,
		       published_at, audio_lang, sub_langs, is_dub, is_embeddable,
		       allowed_regions, blocked_regions, availability_status, expires_at, last_verified_at
		FROM public.anime_videos
		ORDER BY
			CASE WHEN availability_status = 'EXPIRING_SOON' THEN 0
			     WHEN availability_status = 'LIMITED_TIME' THEN 1
			     ELSE 2 END ASC,
			last_verified_at ASC NULLS FIRST
		LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanVideos(rows)
}

func (r *Repository) UpdateVideoAvailability(ctx context.Context, videoID string, status domain.AvailabilityStatus, embeddable bool, allowed, blocked []string, expiresAt *time.Time, verifiedAt time.Time) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE public.anime_videos
		SET availability_status = $2,
		    is_embeddable = $3,
		    allowed_regions = COALESCE($4::text[], '{}'::text[]),
		    blocked_regions = COALESCE($5::text[], '{}'::text[]),
		    expires_at = COALESCE($6, expires_at),
		    last_verified_at = $7,
		    updated_at = NOW()
		WHERE video_id = $1`,
		videoID, string(status), embeddable, allowed, blocked, expiresAt, verifiedAt,
	)
	return err
}

func (r *Repository) ResolvePlayableVideos(ctx context.Context, anilistID int, episode int, country string) ([]domain.AnimeVideo, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT video_id, channel_id, channel_name, episode_number, is_movie, title,
		       COALESCE(thumbnail_url,''), duration_seconds, published_at, audio_lang,
		       sub_langs, is_dub, is_embeddable, availability_status, expires_at
		FROM public.get_anime_episodes_for_country($1, $2)
		WHERE ($3 = 0 OR COALESCE(episode_number, 0) = $3)`,
		anilistID, country, episode,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.AnimeVideo
	for rows.Next() {
		var v domain.AnimeVideo
		var status string
		if err := rows.Scan(
			&v.VideoID, &v.ChannelID, &v.ChannelName, &v.EpisodeNumber, &v.IsMovie, &v.Title,
			&v.ThumbnailURL, &v.DurationSeconds, &v.PublishedAt, &v.AudioLang,
			&v.SubLangs, &v.IsDub, &v.IsEmbeddable, &status, &v.ExpiresAt,
		); err != nil {
			return nil, err
		}
		v.AniListID = anilistID
		v.AvailabilityStatus = domain.AvailabilityStatus(status)
		out = append(out, v)
	}
	return out, rows.Err()
}

func (r *Repository) ListUnnotifiedNewEpisodes(ctx context.Context, since time.Time, limit int) ([]domain.AnimeVideo, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT video_id, channel_id, playlist_id, anilist_id, episode_number, is_movie,
		       title, description_excerpt, COALESCE(thumbnail_url,''), duration_seconds,
		       published_at, audio_lang, sub_langs, is_dub, is_embeddable,
		       allowed_regions, blocked_regions, availability_status, expires_at, last_verified_at
		FROM public.anime_videos
		WHERE notified_new_at IS NULL
		  AND published_at >= $1
		  AND availability_status IN ('AVAILABLE', 'LIMITED_TIME', 'EXPIRING_SOON')
		ORDER BY published_at DESC
		LIMIT $2`, since, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanVideos(rows)
}

func (r *Repository) MarkVideoNewNotified(ctx context.Context, videoID string, at time.Time) error {
	_, err := r.pool.Exec(ctx, `UPDATE public.anime_videos SET notified_new_at = $2 WHERE video_id = $1`, videoID, at)
	return err
}

func (r *Repository) ListUnnotifiedExpiring(ctx context.Context, within time.Duration, limit int) ([]domain.AnimeVideo, error) {
	cutoff := time.Now().UTC().Add(within)
	rows, err := r.pool.Query(ctx, `
		SELECT video_id, channel_id, playlist_id, anilist_id, episode_number, is_movie,
		       title, description_excerpt, COALESCE(thumbnail_url,''), duration_seconds,
		       published_at, audio_lang, sub_langs, is_dub, is_embeddable,
		       allowed_regions, blocked_regions, availability_status, expires_at, last_verified_at
		FROM public.anime_videos
		WHERE notified_expiring_at IS NULL
		  AND expires_at IS NOT NULL
		  AND expires_at > NOW()
		  AND expires_at <= $1
		  AND availability_status IN ('LIMITED_TIME', 'EXPIRING_SOON')
		ORDER BY expires_at ASC
		LIMIT $2`, cutoff, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanVideos(rows)
}

func (r *Repository) MarkVideoExpiringNotified(ctx context.Context, videoID string, at time.Time) error {
	_, err := r.pool.Exec(ctx, `UPDATE public.anime_videos SET notified_expiring_at = $2 WHERE video_id = $1`, videoID, at)
	return err
}

func (r *Repository) RecordQuota(ctx context.Context, bucket string, units int) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO public.quota_usage_daily (usage_date, bucket, units_used, updated_at)
		VALUES (CURRENT_DATE, $1, $2, NOW())
		ON CONFLICT (usage_date, bucket) DO UPDATE SET
			units_used = public.quota_usage_daily.units_used + EXCLUDED.units_used,
			updated_at = NOW()`, bucket, units)
	return err
}

func (r *Repository) LogEvent(ctx context.Context, ev domain.IngestionEvent) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO public.ingestion_events (subsystem, level, action, channel_id, anilist_id, video_id, message)
		VALUES ($1,$2,$3,NULLIF($4,''),NULLIF($5,0),NULLIF($6,''),$7)`,
		ev.Subsystem, ev.Level, ev.Action, ev.ChannelID, ev.AniListID, ev.VideoID, ev.Message,
	)
	return err
}

func (r *Repository) GetTelemetrySnapshot(ctx context.Context) (ports.TelemetrySnapshot, error) {
	snap := ports.TelemetrySnapshot{QuotaToday: map[string]int{}}
	_ = r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM public.official_channels WHERE is_active = TRUE`).Scan(&snap.ActiveChannels)
	_ = r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM public.channel_playlists WHERE anilist_id IS NOT NULL AND is_ignored = FALSE`).Scan(&snap.MatchedPlaylists)
	_ = r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM public.anime_videos WHERE availability_status IN ('AVAILABLE','LIMITED_TIME','EXPIRING_SOON')`).Scan(&snap.PlayableVideos)
	_ = r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM public.anime_videos WHERE availability_status = 'EXPIRING_SOON'`).Scan(&snap.ExpiringSoon)

	rows, err := r.pool.Query(ctx, `SELECT bucket, units_used FROM public.quota_usage_daily WHERE usage_date = CURRENT_DATE`)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var b string
			var u int
			if rows.Scan(&b, &u) == nil {
				snap.QuotaToday[b] = u
			}
		}
	}
	return snap, nil
}

func (r *Repository) ListVideosAdmin(ctx context.Context, statusFilter, channelID, query string, limit, offset int) ([]ports.AdminVideoRow, int, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	var total int
	_ = r.pool.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM public.anime_videos v
		JOIN public.anime_series s ON s.anilist_id = v.anilist_id
		WHERE ($1 = '' OR v.availability_status = $1)
		  AND ($2 = '' OR v.channel_id = $2)
		  AND ($3 = '' OR v.title ILIKE '%' || $3 || '%' OR s.title_romaji ILIKE '%' || $3 || '%' OR COALESCE(s.title_english,'') ILIKE '%' || $3 || '%')`,
		statusFilter, channelID, query,
	).Scan(&total)

	rows, err := r.pool.Query(ctx, `
		SELECT v.video_id, v.channel_id, c.name, v.anilist_id,
		       COALESCE(NULLIF(s.title_english,''), s.title_romaji),
		       v.episode_number, v.is_movie, v.title, v.duration_seconds,
		       v.published_at, v.audio_lang, v.sub_langs, v.is_dub,
		       v.is_embeddable, v.allowed_regions, v.blocked_regions,
		       v.availability_status, v.expires_at
		FROM public.anime_videos v
		JOIN public.official_channels c ON c.channel_id = v.channel_id
		JOIN public.anime_series s ON s.anilist_id = v.anilist_id
		WHERE ($1 = '' OR v.availability_status = $1)
		  AND ($2 = '' OR v.channel_id = $2)
		  AND ($3 = '' OR v.title ILIKE '%' || $3 || '%' OR s.title_romaji ILIKE '%' || $3 || '%' OR COALESCE(s.title_english,'') ILIKE '%' || $3 || '%')
		ORDER BY v.published_at DESC
		LIMIT $4 OFFSET $5`,
		statusFilter, channelID, query, limit, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var out []ports.AdminVideoRow
	for rows.Next() {
		var row ports.AdminVideoRow
		if err := rows.Scan(
			&row.VideoID, &row.ChannelID, &row.ChannelName, &row.AniListID,
			&row.SeriesTitle, &row.EpisodeNumber, &row.IsMovie, &row.Title,
			&row.DurationSeconds, &row.PublishedAt, &row.AudioLang, &row.SubLangs,
			&row.IsDub, &row.IsEmbeddable, &row.AllowedRegions, &row.BlockedRegions,
			&row.AvailabilityStatus, &row.ExpiresAt,
		); err != nil {
			return nil, 0, err
		}
		out = append(out, row)
	}
	return out, total, rows.Err()
}

func (r *Repository) GetChannelStatsAdmin(ctx context.Context) ([]ports.AdminChannelRow, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT c.channel_id, c.handle, c.name, COALESCE(c.category, 'ANIME'), c.region_group,
		       c.default_audio_lang, c.default_sub_langs, c.priority,
		       COUNT(DISTINCT v.video_id)::int AS video_count,
		       COUNT(DISTINCT p.playlist_id) FILTER (WHERE p.anilist_id IS NOT NULL)::int AS matched_pl,
		       COUNT(DISTINCT p.playlist_id)::int AS total_pl,
		       c.last_rss_checked_at, c.last_playlist_checked_at
		FROM public.official_channels c
		LEFT JOIN public.anime_videos v ON v.channel_id = c.channel_id
		LEFT JOIN public.channel_playlists p ON p.channel_id = c.channel_id
		WHERE c.is_active = TRUE
		GROUP BY c.channel_id
		ORDER BY video_count DESC, matched_pl DESC, c.priority ASC, c.name ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]ports.AdminChannelRow, 0)
	for rows.Next() {
		var row ports.AdminChannelRow
		if err := rows.Scan(
			&row.ChannelID, &row.Handle, &row.Name, &row.Category, &row.RegionGroup,
			&row.DefaultAudioLang, &row.DefaultSubLangs, &row.Priority,
			&row.VideoCount, &row.MatchedPlaylistCount, &row.TotalPlaylistCount,
			&row.LastRSSCheckedAt, &row.LastPlaylistCheckedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

func (r *Repository) ListUnmatchedPlaylists(ctx context.Context, limit int) ([]domain.ChannelPlaylist, error) {
	if limit <= 0 || limit > 2000 {
		limit = 300
	}
	rows, err := r.pool.Query(ctx, `
		SELECT p.playlist_id, p.channel_id, p.title, p.description, p.audio_lang, p.sub_langs,
		       p.is_dub, p.availability_type, p.expires_at, p.item_count
		FROM public.channel_playlists p
		JOIN public.official_channels c ON c.channel_id = p.channel_id
		WHERE p.anilist_id IS NULL
		  AND p.is_ignored = FALSE
		  AND c.is_active = TRUE
		ORDER BY c.priority ASC, p.item_count DESC
		LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.ChannelPlaylist
	for rows.Next() {
		var p domain.ChannelPlaylist
		var avail string
		if err := rows.Scan(
			&p.PlaylistID, &p.ChannelID, &p.Title, &p.Description, &p.AudioLang,
			&p.SubLangs, &p.IsDub, &avail, &p.ExpiresAt, &p.ItemCount,
		); err != nil {
			return nil, err
		}
		p.AvailabilityType = domain.AvailabilityType(avail)
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *Repository) ListRecentEvents(ctx context.Context, limit int) ([]ports.AdminEventRow, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	rows, err := r.pool.Query(ctx, `
		SELECT id, subsystem, level, action,
		       COALESCE(channel_id,''), COALESCE(anilist_id,0), COALESCE(video_id,''),
		       message, created_at
		FROM public.ingestion_events
		ORDER BY created_at DESC
		LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []ports.AdminEventRow
	for rows.Next() {
		var row ports.AdminEventRow
		if err := rows.Scan(
			&row.ID, &row.Subsystem, &row.Level, &row.Action,
			&row.ChannelID, &row.AniListID, &row.VideoID,
			&row.Message, &row.CreatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

func scanVideos(rows pgx.Rows) ([]domain.AnimeVideo, error) {
	var out []domain.AnimeVideo
	for rows.Next() {
		var v domain.AnimeVideo
		var status string
		if err := rows.Scan(
			&v.VideoID, &v.ChannelID, &v.PlaylistID, &v.AniListID, &v.EpisodeNumber, &v.IsMovie,
			&v.Title, &v.DescriptionExcerpt, &v.ThumbnailURL, &v.DurationSeconds,
			&v.PublishedAt, &v.AudioLang, &v.SubLangs, &v.IsDub, &v.IsEmbeddable,
			&v.AllowedRegions, &v.BlockedRegions, &status, &v.ExpiresAt, &v.LastVerifiedAt,
		); err != nil {
			return nil, err
		}
		v.AvailabilityStatus = domain.AvailabilityStatus(status)
		out = append(out, v)
	}
	return out, rows.Err()
}

func (r *Repository) GetCatalogForCountry(ctx context.Context, country, filter string, limit, offset int) ([]ports.CatalogRow, error) {
	if limit <= 0 || limit > 100 {
		limit = 36
	}
	if offset < 0 {
		offset = 0
	}
	rows, err := r.pool.Query(ctx, `
		SELECT anilist_id, title_romaji, title_english, format, cover_image_url, banner_image_url,
		       season_year, available_episodes::int,
		       CASE WHEN latest_published_at IS NOT NULL THEN to_char(latest_published_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"') END,
		       CASE WHEN earliest_expires_at IS NOT NULL THEN to_char(earliest_expires_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"') END,
		       has_embeddable
		FROM public.get_available_anime_catalog($1, $2, $3, $4)`,
		country, filter, limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]ports.CatalogRow, 0)
	for rows.Next() {
		var row ports.CatalogRow
		if err := rows.Scan(
			&row.AniListID, &row.TitleRomaji, &row.TitleEnglish, &row.Format,
			&row.CoverImageURL, &row.BannerImageURL, &row.SeasonYear,
			&row.AvailableEpisodes, &row.LatestPublishedAt, &row.EarliestExpiresAt,
			&row.HasEmbeddable,
		); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

func (r *Repository) GetEpisodesForCountry(ctx context.Context, anilistID int, country string) ([]ports.EpisodeRow, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT video_id, channel_id, channel_name, episode_number, is_movie, title,
		       thumbnail_url, duration_seconds,
		       CASE WHEN published_at IS NOT NULL THEN to_char(published_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"') END,
		       audio_lang, sub_langs, is_dub, is_embeddable, availability_status,
		       CASE WHEN expires_at IS NOT NULL THEN to_char(expires_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"') END
		FROM public.get_anime_episodes_for_country($1, $2)`,
		anilistID, country,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]ports.EpisodeRow, 0)
	for rows.Next() {
		var row ports.EpisodeRow
		if err := rows.Scan(
			&row.VideoID, &row.ChannelID, &row.ChannelName, &row.EpisodeNumber,
			&row.IsMovie, &row.Title, &row.ThumbnailURL, &row.DurationSeconds,
			&row.PublishedAt, &row.AudioLang, &row.SubLangs, &row.IsDub,
			&row.IsEmbeddable, &row.AvailabilityStatus, &row.ExpiresAt,
		); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}
