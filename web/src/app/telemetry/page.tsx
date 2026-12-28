"use client";

import { useCallback, useEffect, useMemo, useState } from "react";
import {
  Activity,
  Compass,
  ExternalLink,
  Film,
  RefreshCw,
  Search,
  Tv,
} from "lucide-react";
import {
  DEFAULT_API_BASE,
  detectActiveEndpoint,
  fetchChannels,
  fetchEvents,
  fetchTelemetry,
  fetchVideos,
  isWatchableInCountry,
  loadSeedChannels,
  triggerAdminAction,
} from "@/lib/api";
import type { ChannelRow, EventRow, TelemetrySnapshot, VideoRow } from "@/lib/types";

type Tab = "videos" | "channels" | "events";

const CATEGORIES = ["ALL", "ANIME", "DONGHUA", "STUDIO", "FRANCHISE"];
const STATUSES = ["ALL", "AVAILABLE", "LIMITED_TIME", "EXPIRING_SOON", "PRIVATE", "DELETED"];
const COUNTRIES = ["ALL", "ID", "US", "JP", "IN", "TH", "VN", "MY", "PH", "TW", "GB", "DE", "FR", "BR", "MX", "SA"];
const PAGE_SIZE = 100;

export default function TelemetryPage() {
  const [apiBase, setApiBase] = useState(DEFAULT_API_BASE);
  const [viaTailscale, setViaTailscale] = useState(false);
  const [mode, setMode] = useState<"CONNECTING" | "LIVE" | "FALLBACK">("CONNECTING");
  const [tab, setTab] = useState<Tab>("videos");
  const [loading, setLoading] = useState(false);
  const [loadingMore, setLoadingMore] = useState(false);
  const [notice, setNotice] = useState<string | null>(null);
  const [lastUpdated, setLastUpdated] = useState<string | null>(null);

  const [snapshot, setSnapshot] = useState<TelemetrySnapshot | null>(null);
  const [channels, setChannels] = useState<ChannelRow[]>(() => loadSeedChannels());
  const [videos, setVideos] = useState<VideoRow[]>([]);
  const [videosTotal, setVideosTotal] = useState(0);
  const [events, setEvents] = useState<EventRow[]>([]);

  const [channelQuery, setChannelQuery] = useState("");
  const [categoryFilter, setCategoryFilter] = useState("ALL");
  const [videoQuery, setVideoQuery] = useState("");
  const [videoChannelFilter, setVideoChannelFilter] = useState("ALL");
  const [statusFilter, setStatusFilter] = useState("ALL");
  const [countryFilter, setCountryFilter] = useState("ALL");

  const refreshLive = useCallback(async () => {
    setLoading(true);
    setNotice(null);
    try {
      const detected = await detectActiveEndpoint();
      setApiBase(detected.baseUrl);
      setViaTailscale(detected.viaTailscale);

      const [snap, chs, vidsPage, evs] = await Promise.all([
        fetchTelemetry(detected.baseUrl),
        fetchChannels(detected.baseUrl),
        fetchVideos(detected.baseUrl, statusFilter, videoChannelFilter, videoQuery, PAGE_SIZE, 0),
        fetchEvents(detected.baseUrl),
      ]);
      setSnapshot(snap);
      setChannels(chs);
      setVideos(vidsPage.videos);
      setVideosTotal(vidsPage.total);
      setEvents(evs);
      setMode("LIVE");
      setLastUpdated(new Date().toLocaleTimeString());
    } catch (err) {
      setMode("FALLBACK");
      setNotice(`Live API temporarily unreachable (${err instanceof Error ? err.message : "network error"}). Showing verified seed catalog.`);
    } finally {
      setLoading(false);
    }
  }, [statusFilter, videoChannelFilter, videoQuery]);

  const loadMoreVideos = useCallback(async () => {
    if (loadingMore || videos.length >= videosTotal) return;
    setLoadingMore(true);
    try {
      const page = await fetchVideos(apiBase, statusFilter, videoChannelFilter, videoQuery, PAGE_SIZE, videos.length);
      setVideos((prev) => {
        const seen = new Set(prev.map((v) => v.video_id));
        return [...prev, ...page.videos.filter((v) => !seen.has(v.video_id))];
      });
      setVideosTotal(page.total);
    } catch (err) {
      setNotice(`Failed to load more videos: ${err instanceof Error ? err.message : "error"}`);
    } finally {
      setLoadingMore(false);
    }
  }, [apiBase, loadingMore, statusFilter, videoChannelFilter, videoQuery, videos.length, videosTotal]);

  useEffect(() => {
    void refreshLive();
    const timer = setInterval(() => void refreshLive(), 60_000);
    return () => clearInterval(timer);
  }, [refreshLive]);

  const runAction = async (action: "sync" | "discover") => {
    try {
      await triggerAdminAction(apiBase, action);
      setNotice(`Triggered ${action.toUpperCase()} job on yomiru-daemon.`);
      setTimeout(() => void refreshLive(), 2500);
    } catch (err) {
      setNotice(err instanceof Error ? err.message : `Failed to trigger ${action}`);
    }
  };

  const filteredChannels = useMemo(() => {
    const q = channelQuery.trim().toLowerCase();
    return channels.filter((c) => {
      const cat = (c.Category ?? "ANIME").toUpperCase();
      if (categoryFilter !== "ALL" && cat !== categoryFilter) return false;
      if (!q) return true;
      return (
        c.Name.toLowerCase().includes(q) ||
        c.Handle.toLowerCase().includes(q) ||
        c.ChannelID.toLowerCase().includes(q) ||
        c.RegionGroup.toLowerCase().includes(q)
      );
    });
  }, [channels, channelQuery, categoryFilter]);

  const filteredVideos = useMemo(() => {
    return videos.filter((v) => isWatchableInCountry(v, countryFilter));
  }, [videos, countryFilter]);

  const activeCount = snapshot?.active_channels ?? channels.length;
  const activeVideoChannels = useMemo(
    () => channels.filter((c) => (c.VideoCount ?? 0) > 0).length,
    [channels],
  );
  const quotaDefault = snapshot?.quota_today?.default_units ?? 0;
  const quotaSearch = snapshot?.quota_today?.search_calls ?? 0;

  return (
    <main className="mx-auto max-w-7xl px-4 py-6 sm:px-6">
      <header className="flex flex-col gap-4 border-b border-[#1e2130] pb-6 md:flex-row md:items-center md:justify-between">
        <div>
          <div className="flex flex-wrap items-center gap-2">
            <h1 className="text-2xl font-black tracking-tight">Yomiru Telemetry Hub</h1>
            <span
              className={`px-2 py-0.5 text-xs font-bold ${
                mode === "LIVE"
                  ? "bg-emerald-500/20 text-emerald-300"
                  : mode === "CONNECTING"
                    ? "bg-sky-500/20 text-sky-300"
                    : "bg-amber-500/20 text-amber-300"
              }`}
            >
              {mode === "LIVE"
                ? viaTailscale
                  ? "LIVE • TAILSCALE"
                  : "LIVE"
                : mode === "CONNECTING"
                  ? "CONNECTING..."
                  : "FALLBACK"}
            </span>
          </div>
          <p className="mt-1 text-xs text-[#9aa0b4]">
            Official Free YouTube Anime Registry • 60+ Global Region Discovery • Auto-refresh 60s
            {lastUpdated ? ` • Updated ${lastUpdated}` : ""}
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <button
            onClick={() => void refreshLive()}
            disabled={loading}
            className="cut-card inline-flex items-center gap-1.5 bg-white px-4 py-2 text-xs font-bold text-black hover:bg-neutral-200 disabled:opacity-60"
          >
            <RefreshCw className={`h-3.5 w-3.5 ${loading ? "animate-spin" : ""}`} />
            Refresh
          </button>
          <button
            onClick={() => void runAction("sync")}
            className="border border-[#2a2f45] bg-[#0b0c13] px-3 py-2 text-xs font-semibold hover:border-white"
          >
            Run Sync
          </button>
          <button
            onClick={() => void runAction("discover")}
            className="inline-flex items-center gap-1.5 border border-[#2a2f45] bg-[#0b0c13] px-3 py-2 text-xs font-semibold hover:border-white"
          >
            <Compass className="h-3.5 w-3.5" />
            Auto-Discover
          </button>
        </div>
      </header>

      {notice && (
        <div className="mt-4 border border-[#2a2f45] bg-[#0b0c13] px-4 py-2.5 text-xs text-[#d6dbeb]">
          {notice}
        </div>
      )}

      {/* KPI Row */}
      <section className="mt-6 grid grid-cols-2 gap-3 lg:grid-cols-4">
        <KpiCard
          label="Verified Channels"
          value={String(activeCount)}
          sub={`${activeVideoChannels} with videos`}
        />
        <KpiCard
          label="Playable Videos"
          value={String(snapshot?.playable_videos ?? 0)}
          sub={`${snapshot?.matched_playlists ?? 0} matched playlists`}
        />
        <KpiCard label="Expiring ≤ 72h" value={String(snapshot?.expiring_soon ?? 0)} sub="Limited-time queue" />
        <KpiCard label="Quota Today" value={`${quotaDefault} u`} sub={`${quotaSearch} search calls`} />
      </section>

      {/* Tabs */}
      <section className="mt-6 flex flex-wrap gap-2">
        <TabButton active={tab === "videos"} onClick={() => setTab("videos")} icon={<Film className="h-3.5 w-3.5" />} label={`Anime Videos (${videosTotal || snapshot?.playable_videos || 0})`} />
        <TabButton active={tab === "channels"} onClick={() => setTab("channels")} icon={<Tv className="h-3.5 w-3.5" />} label={`Channels (${filteredChannels.length})`} />
        <TabButton active={tab === "events"} onClick={() => setTab("events")} icon={<Activity className="h-3.5 w-3.5" />} label={`Logs (${events.length})`} />
      </section>

      {/* Videos Tab */}
      {tab === "videos" && (
        <section className="mt-4">
          <div className="mb-3 flex flex-wrap items-center gap-2">
            <div className="relative flex-1 min-w-[200px]">
              <Search className="pointer-events-none absolute left-3 top-2.5 h-3.5 w-3.5 text-[#9aa0b4]" />
              <input
                value={videoQuery}
                onChange={(e) => setVideoQuery(e.target.value)}
                placeholder="Search anime title or episode..."
                className="w-full border border-[#1e2130] bg-[#0b0c13] py-2 pl-9 pr-3 text-xs outline-none focus:border-white"
              />
            </div>
            <select
              value={videoChannelFilter}
              onChange={(e) => setVideoChannelFilter(e.target.value)}
              className="border border-[#1e2130] bg-[#0b0c13] px-3 py-2 text-xs outline-none"
            >
              <option value="ALL">Channel: ALL</option>
              {channels.map((ch) => (
                <option key={ch.ChannelID} value={ch.ChannelID}>
                  {ch.Name} ({ch.VideoCount ?? 0})
                </option>
              ))}
            </select>
            <select
              value={statusFilter}
              onChange={(e) => setStatusFilter(e.target.value)}
              className="border border-[#1e2130] bg-[#0b0c13] px-3 py-2 text-xs outline-none"
            >
              {STATUSES.map((s) => (
                <option key={s} value={s}>{s}</option>
              ))}
            </select>
            <select
              value={countryFilter}
              onChange={(e) => setCountryFilter(e.target.value)}
              className="border border-[#1e2130] bg-[#0b0c13] px-3 py-2 text-xs outline-none"
            >
              {COUNTRIES.map((c) => (
                <option key={c} value={c}>Country: {c}</option>
              ))}
            </select>
          </div>

          <div className="mb-2 text-xs text-[#9aa0b4]">
            Showing <span className="font-bold text-white">{filteredVideos.length}</span> of{" "}
            <span className="font-bold text-white">{videosTotal}</span> videos
            {videos.length < videosTotal ? " (click Load More below)" : ""}
          </div>

          {filteredVideos.length === 0 ? (
            <div className="border border-[#1e2130] bg-[#0b0c13] p-8 text-center text-xs text-[#9aa0b4]">
              {loading ? "Loading live anime episodes..." : "No ingested videos match your current filters."}
            </div>
          ) : (
            <div className="overflow-x-auto border border-[#1e2130] bg-[#0b0c13]">
              <table className="w-full text-left text-xs">
                <thead className="border-b border-[#1e2130] text-[#9aa0b4]">
                  <tr>
                    <th className="px-4 py-3 font-semibold">Anime / Episode</th>
                    <th className="px-4 py-3 font-semibold">Channel</th>
                    <th className="px-4 py-3 font-semibold">Status</th>
                    <th className="px-4 py-3 font-semibold">Embed</th>
                    <th className="px-4 py-3 font-semibold">Links</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-[#161926]">
                  {filteredVideos.map((v) => (
                    <tr key={v.video_id} className="hover:bg-[#121420]">
                      <td className="px-4 py-3">
                        <div className="font-bold">{v.series_title}</div>
                        <div className="text-[#9aa0b4]">
                          {v.is_movie ? "Movie" : `EP ${v.episode_number ?? "?"}`} • {v.title}
                        </div>
                      </td>
                      <td className="px-4 py-3">{v.channel_name}</td>
                      <td className="px-4 py-3">{v.availability_status}</td>
                      <td className="px-4 py-3">{v.is_embeddable ? "YES" : "YT ONLY"}</td>
                      <td className="px-4 py-3 space-x-3 whitespace-nowrap">
                        <a href={`https://www.youtube.com/watch?v=${v.video_id}`} target="_blank" rel="noreferrer" className="text-sky-300 hover:underline">YouTube</a>
                        <a href={`https://anilist.co/anime/${v.anilist_id}`} target="_blank" rel="noreferrer" className="text-emerald-300 hover:underline">AniList</a>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}

          {videos.length < videosTotal && (
            <div className="mt-4 flex justify-center">
              <button
                onClick={() => void loadMoreVideos()}
                disabled={loadingMore}
                className="cut-card bg-white px-6 py-2.5 text-xs font-bold text-black hover:bg-neutral-200 disabled:opacity-60"
              >
                {loadingMore ? "Loading..." : `Load More (${videosTotal - videos.length} remaining)`}
              </button>
            </div>
          )}
        </section>
      )}

      {/* Channels Tab */}
      {tab === "channels" && (
        <section className="mt-4">
          <div className="mb-3 flex flex-wrap items-center gap-2">
            <div className="relative flex-1 min-w-[200px]">
              <Search className="pointer-events-none absolute left-3 top-2.5 h-3.5 w-3.5 text-[#9aa0b4]" />
              <input
                value={channelQuery}
                onChange={(e) => setChannelQuery(e.target.value)}
                placeholder="Search channel name, handle, UC ID, region..."
                className="w-full border border-[#1e2130] bg-[#0b0c13] py-2 pl-9 pr-3 text-xs outline-none focus:border-white"
              />
            </div>
            {CATEGORIES.map((cat) => (
              <button
                key={cat}
                onClick={() => setCategoryFilter(cat)}
                className={`px-3 py-1.5 text-xs font-semibold border ${
                  categoryFilter === cat
                    ? "border-white bg-white text-black"
                    : "border-[#1e2130] bg-[#0b0c13] text-[#9aa0b4] hover:text-white"
                }`}
              >
                {cat}
              </button>
            ))}
          </div>

          <div className="overflow-x-auto border border-[#1e2130] bg-[#0b0c13]">
            <table className="w-full text-left text-xs">
              <thead className="border-b border-[#1e2130] text-[#9aa0b4]">
                <tr>
                  <th className="px-4 py-3 font-semibold">Channel</th>
                  <th className="px-4 py-3 font-semibold">Category</th>
                  <th className="px-4 py-3 font-semibold">Region</th>
                  <th className="px-4 py-3 font-semibold">Videos</th>
                  <th className="px-4 py-3 font-semibold">Matched / PL</th>
                  <th className="px-4 py-3 font-semibold">Channel ID</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-[#161926]">
                {filteredChannels.map((ch) => (
                  <tr key={ch.ChannelID} className="hover:bg-[#121420]">
                    <td className="px-4 py-3">
                      <div className="font-bold text-white">{ch.Name}</div>
                      <div className="text-[#9aa0b4]">{ch.Handle}</div>
                    </td>
                    <td className="px-4 py-3">
                      <span className="border border-[#2a2f45] px-2 py-0.5 font-semibold">
                        {ch.Category ?? "ANIME"}
                      </span>
                    </td>
                    <td className="px-4 py-3 text-[#d6dbeb]">{ch.RegionGroup}</td>
                    <td className="px-4 py-3 font-mono font-bold text-white">
                      {ch.VideoCount ?? 0}
                    </td>
                    <td className="px-4 py-3 font-mono text-[#9aa0b4]">
                      {ch.MatchedPlaylistCount ?? 0} / {ch.TotalPlaylistCount ?? 0}
                    </td>
                    <td className="px-4 py-3 font-mono">
                      <a
                        href={`https://www.youtube.com/channel/${ch.ChannelID}`}
                        target="_blank"
                        rel="noreferrer"
                        className="inline-flex items-center gap-1 text-sky-300 hover:underline"
                      >
                        {ch.ChannelID}
                        <ExternalLink className="h-3 w-3" />
                      </a>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </section>
      )}

      {/* Logs Tab */}
      {tab === "events" && (
        <section className="mt-4 overflow-x-auto border border-[#1e2130] bg-[#0b0c13]">
          {events.length === 0 ? (
            <div className="p-8 text-center text-xs text-[#9aa0b4]">
              {loading ? "Loading logs..." : "No ingestion events recorded yet."}
            </div>
          ) : (
            <table className="w-full text-left text-xs">
              <thead className="border-b border-[#1e2130] text-[#9aa0b4]">
                <tr>
                  <th className="px-4 py-3 font-semibold">Time</th>
                  <th className="px-4 py-3 font-semibold">Subsystem</th>
                  <th className="px-4 py-3 font-semibold">Action</th>
                  <th className="px-4 py-3 font-semibold">Message</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-[#161926]">
                {events.map((ev) => (
                  <tr key={ev.id} className="hover:bg-[#121420]">
                    <td className="px-4 py-2.5 whitespace-nowrap font-mono text-[#9aa0b4]">
                      {new Date(ev.created_at).toLocaleString()}
                    </td>
                    <td className="px-4 py-2.5 font-semibold">{ev.subsystem}</td>
                    <td className="px-4 py-2.5 font-mono text-sky-300">{ev.action}</td>
                    <td className="px-4 py-2.5">{ev.message}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </section>
      )}
    </main>
  );
}

function KpiCard({ label, value, sub }: { label: string; value: string; sub: string }) {
  return (
    <div className="cut-card border border-[#1e2130] bg-[#0b0c13] p-4">
      <div className="text-xs font-semibold text-[#9aa0b4]">{label}</div>
      <div className="mt-1 text-2xl font-black">{value}</div>
      <div className="mt-0.5 text-xs text-[#9aa0b4]">{sub}</div>
    </div>
  );
}

function TabButton({
  active,
  onClick,
  icon,
  label,
}: {
  active: boolean;
  onClick: () => void;
  icon: React.ReactNode;
  label: string;
}) {
  return (
    <button
      onClick={onClick}
      className={`inline-flex items-center gap-1.5 border px-3 py-2 text-xs font-bold ${
        active
          ? "border-white bg-white text-black"
          : "border-[#1e2130] bg-[#0b0c13] text-[#9aa0b4] hover:text-white"
      }`}
    >
      {icon}
      {label}
    </button>
  );
}
