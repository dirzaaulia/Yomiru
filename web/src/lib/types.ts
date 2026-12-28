export interface SeedChannel {
  channel_id: string;
  handle: string;
  name: string;
  category: string;
  region_group: string;
  audio_lang: string;
  sub_langs: string[];
  priority: number;
}

export interface ChannelRow {
  ChannelID: string;
  Handle: string;
  Name: string;
  RegionGroup: string;
  DefaultAudioLang: string;
  DefaultSubLangs: string[];
  Priority: number;
  Category?: string;
  VideoCount?: number;
  MatchedPlaylistCount?: number;
  TotalPlaylistCount?: number;
  LastRSSCheckedAt?: string | null;
  LastPlaylistCheckedAt?: string | null;
}

export interface VideosPageResponse {
  videos: VideoRow[];
  count: number;
  total: number;
  offset: number;
  limit: number;
}

export interface VideoRow {
  video_id: string;
  channel_id: string;
  channel_name: string;
  anilist_id: number;
  series_title: string;
  episode_number: number | null;
  is_movie: boolean;
  title: string;
  duration_seconds: number;
  published_at: string;
  audio_lang: string;
  sub_langs: string[];
  is_dub: boolean;
  is_embeddable: boolean;
  allowed_regions: string[];
  blocked_regions: string[];
  availability_status: string;
  expires_at: string | null;
}

export interface EventRow {
  id: number;
  subsystem: string;
  level: string;
  action: string;
  channel_id: string;
  anilist_id: number;
  video_id: string;
  message: string;
  created_at: string;
}

export interface TelemetrySnapshot {
  active_channels: number;
  matched_playlists: number;
  playable_videos: number;
  expiring_soon: number;
  quota_today: Record<string, number>;
}
