import Link from "next/link";

export default function HomePage() {
  return (
    <main className="mx-auto flex min-h-screen max-w-4xl flex-col items-center justify-center px-6 text-center">
      <span className="mb-4 border border-[#2a2f45] bg-[#0b0c13] px-3 py-1 text-xs font-semibold uppercase tracking-widest text-[#9aa0b4]">
        Yomiru Ops Hub
      </span>
      <h1 className="text-4xl font-black tracking-tight sm:text-5xl">
        Watch Free Official Anime
      </h1>
      <p className="mt-4 max-w-xl text-sm text-[#9aa0b4] sm:text-base">
        Monitor verified YouTube licensor channels across 60+ global regions, inspect ingested episodes and expiry dates, and trigger the $0 discovery daemon.
      </p>
      <Link
        href="/telemetry"
        className="cut-card mt-8 inline-flex items-center bg-white px-7 py-3 text-sm font-bold text-black transition hover:bg-neutral-200"
      >
        Open Telemetry Dashboard
      </Link>
    </main>
  );
}
