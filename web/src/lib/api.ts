import seedData from "@/data/verified_channels.json";
import type { ChannelRow, EventRow, SeedChannel, TelemetrySnapshot, VideoRow, VideosPageResponse } from "./types";

export const DEFAULT_API_BASE = "https://api.yomiru.dirzaaulia.com";
export const TAILSCALE_API_BASE = "http://100.82.171.21:8096";

export function loadSeedChannels(): ChannelRow[] {
  return (seedData as SeedChannel[]).map((s) => ({
    ChannelID: s.channel_id,
    Handle: s.handle,
    Name: s.name,
    Category: s.category,
    RegionGroup: s.region_group,
    DefaultAudioLang: s.audio_lang,
    DefaultSubLangs: s.sub_langs,
    Priority: s.priority,
  }));
}

export async function detectActiveEndpoint(): Promise<{ baseUrl: string; viaTailscale: boolean }> {
  try {
    const controller = new AbortController();
    const timer = setTimeout(() => controller.abort(), 1200);
    const res = await fetch(`${TAILSCALE_API_BASE}/health`, { signal: controller.signal });
    clearTimeout(timer);
    if (res.ok) {
      return { baseUrl: TAILSCALE_API_BASE, viaTailscale: true };
    }
  } catch {
    // Not on Tailscale VPN or mixed-content blocked by HTTPS page — fall back seamlessly to Caddy HTTPS.
  }
  return { baseUrl: DEFAULT_API_BASE, viaTailscale: false };
}

export async function fetchTelemetry(baseUrl: string): Promise<TelemetrySnapshot> {
  const res = await fetch(`${baseUrl}/v1/admin/telemetry`);
  if (!res.ok) throw new Error(`Telemetry HTTP ${res.status}`);
  return res.json();
}

export async function fetchChannels(baseUrl: string): Promise<ChannelRow[]> {
  const res = await fetch(`${baseUrl}/v1/admin/channels`);
  if (!res.ok) throw new Error(`Channels HTTP ${res.status}`);
  const data = await res.json();
  return data.channels ?? [];
}

export async function fetchVideos(
  baseUrl: string,
  status: string,
  channelId: string,
  query: string,
  limit = 100,
  offset = 0,
): Promise<VideosPageResponse> {
  const params = new URLSearchParams();
  if (status && status !== "ALL") params.set("status", status);
  if (channelId && channelId !== "ALL") params.set("channel", channelId);
  if (query.trim()) params.set("q", query.trim());
  params.set("limit", String(limit));
  params.set("offset", String(offset));
  const res = await fetch(`${baseUrl}/v1/admin/videos?${params.toString()}`);
  if (!res.ok) throw new Error(`Videos HTTP ${res.status}`);
  const data = await res.json();
  return {
    videos: data.videos ?? [],
    count: data.count ?? 0,
    total: data.total ?? (data.videos?.length ?? 0),
    offset: data.offset ?? offset,
    limit: data.limit ?? limit,
  };
}

export async function fetchEvents(baseUrl: string): Promise<EventRow[]> {
  const res = await fetch(`${baseUrl}/v1/admin/events?limit=100`);
  if (!res.ok) throw new Error(`Events HTTP ${res.status}`);
  const data = await res.json();
  return data.events ?? [];
}

export async function triggerAdminAction(
  baseUrl: string,
  action: "sync" | "discover",
): Promise<void> {
  const res = await fetch(`${baseUrl}/v1/admin/${action}`, { method: "POST" });
  if (!res.ok) throw new Error(`${action} requires Tailscale VPN or admin auth (HTTP ${res.status})`);
}

export function isWatchableInCountry(video: VideoRow, country: string): boolean {
  const cc = country.trim().toUpperCase();
  if (!cc || cc === "ALL") return true;
  if (video.allowed_regions && video.allowed_regions.length > 0) {
    return video.allowed_regions.includes(cc);
  }
  if (video.blocked_regions && video.blocked_regions.length > 0) {
    return !video.blocked_regions.includes(cc);
  }
  return true;
}
