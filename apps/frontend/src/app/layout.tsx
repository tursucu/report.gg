import type { Metadata } from "next";
import { Inter } from "next/font/google";
import "./globals.css";
import { RGGApolloProvider } from "@/lib/apollo-provider";

const inter = Inter({
  variable: "--font-inter",
  subsets: ["latin"],
});


export const metadata: Metadata = {
  title: {
    default: "Report.gg - LoL Stats, Summoner Lookups & Match History",
    template: "%s | Report.gg",
  },
  description: "Next-gen League of Legends analyzer. Fast summoner search, detailed match history, MMR check, and champion mastery stats. Live game reporting for all regions (TR, EUW, NA, KR).",
  keywords: [
    "LoL Stats", "Summoner Lookup", "Match History", "League of Legends", "MMR Checker",
    "LoL İstatistik", "Sihirdar Sorgulama", "Maç Geçmişi", "Canlı Maç",
    "롤 전적", "전적검색", "Champion Mastery", "Live Game"
  ],
  openGraph: {
    type: "website",
    locale: "en_US",
    url: "https://report.gg",
    siteName: "Report.gg",
    title: "Report.gg - LoL Stats, Summoner Lookups & Match History",
    description: "Next-gen League of Legends analyzer. Check detailed stats, mastery, and live game info.",
    images: [
      {
        url: "/og-image.jpg", // We need to create/add this later ideally
        width: 1200,
        height: 630,
        alt: "Report.gg Dashboard",
      },
    ],
  },
  twitter: {
    card: "summary_large_image",
    title: "Report.gg - LoL Stats",
    description: "Fastest LoL stats analyzer for global regions.",
    site: "@reportgg",
    creator: "@reportgg",
  },
  robots: {
    index: true,
    follow: true,
  },
};

const jsonLd = {
  "@context": "https://schema.org",
  "@type": "WebSite",
  "name": "Report.gg",
  "url": "https://report.gg",
  "potentialAction": {
    "@type": "SearchAction",
    "target": {
      "@type": "EntryPoint",
      "urlTemplate": "https://report.gg/summoner/tr1/{search_term_string}"
    },
    "query-input": "required name=search_term_string"
  }
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="en">
      <body
        className={`${inter.variable} antialiased bg-background text-foreground min-h-screen overflow-x-hidden`}
      >
        <script
          type="application/ld+json"
          dangerouslySetInnerHTML={{ __html: JSON.stringify(jsonLd) }}
        />
        <RGGApolloProvider>
          {children}
        </RGGApolloProvider>
      </body>
    </html>
  );
}
