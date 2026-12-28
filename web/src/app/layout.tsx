import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "Yomiru — Ops & Telemetry",
  description: "Management dashboard for official free YouTube anime channels, ingested episodes, and $0 pipeline telemetry.",
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="en">
      <body className="min-h-screen antialiased">{children}</body>
    </html>
  );
}
