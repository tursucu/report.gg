"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";

const REGIONS = [
  { id: "euw1", name: "EU West" },
  { id: "eun1", name: "EU Nordic & East" },
  { id: "na1", name: "North America" },
  { id: "tr1", name: "Turkey" },
  { id: "kr", name: "Korea" },
];

export default function Home() {
  const router = useRouter();
  const [region, setRegion] = useState("euw1");
  const [query, setQuery] = useState("");
  const [isSearching, setIsSearching] = useState(false);

  const handleSearch = (e: React.FormEvent) => {
    e.preventDefault();
    if (!query.includes("#")) {
      alert("Please include your tag line (e.g. Name#Tag)");
      return;
    }

    setIsSearching(true);
    // Parse Name#Tag -> Name-Tag for URL
    // URL Encoding is handled by browser/nextjs usually, but let's be explicit if needed
    // Actually, our Profile Page expects "Name-Tag" format in URL params.
    const [name, tag] = query.split("#");
    const riotId = `${name}-${tag}`;

    router.push(`/summoner/${region}/${riotId}`);
  };

  return (
    <main className="min-h-screen bg-black text-white flex flex-col items-center justify-center p-4 relative overflow-hidden">
      {/* Background Decor (Minimal) */}
      <div className="absolute top-0 left-0 w-full h-96 bg-gradient-to-b from-zinc-900 via-black to-black opacity-50 -z-10" />

      <div className="w-full max-w-lg z-10">
        <h1 className="text-5xl font-bold tracking-tighter text-center mb-2">report.gg</h1>
        <p className="text-zinc-500 text-center mb-12">Professional League of Legends Analytics</p>

        <form onSubmit={handleSearch} className="bg-zinc-900/50 p-2 rounded-2xl border border-zinc-800 flex items-center shadow-2xl backdrop-blur-sm">
          {/* Region Select */}
          <div className="relative border-r border-zinc-800 pr-2">
            <select
              value={region}
              onChange={(e) => setRegion(e.target.value)}
              className="bg-transparent text-sm font-medium text-white appearance-none pl-4 pr-8 py-3 outline-none cursor-pointer focus:text-zinc-300 transition-colors"
            >
              {REGIONS.map(r => <option key={r.id} value={r.id} className="bg-zinc-900">{r.name}</option>)}
            </select>
            {/* Custom Chevron */}
            <div className="absolute right-3 top-1/2 -translate-y-1/2 pointer-events-none">
              <svg className="w-3 h-3 text-zinc-500" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path strokeLinecap="round" strokeLinejoin="round" strokeWidth="2" d="M19 9l-7 7-7-7" /></svg>
            </div>
          </div>

          {/* Search Input */}
          <input
            type="text"
            placeholder="GameName #Tag"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            className="flex-1 bg-transparent px-4 py-3 placeholder-zinc-600 outline-none text-white font-medium"
          />

          {/* Search Button */}
          <button
            type="submit"
            disabled={isSearching}
            className="bg-white text-black p-3 rounded-xl hover:bg-zinc-200 transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
          >
            {isSearching ? (
              <svg className="w-5 h-5 animate-spin" fill="none" viewBox="0 0 24 24"><circle className="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" strokeWidth="4"></circle><path className="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path></svg>
            ) : (
              <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path strokeLinecap="round" strokeLinejoin="round" strokeWidth="2" d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z" /></svg>
            )}
          </button>
        </form>

        <div className="mt-8 flex justify-center gap-4 text-xs text-zinc-600 font-medium">
          <span>RECENT:</span>
          <a href="/summoner/euw1/Agûrin-EUW" className="hover:text-white transition-colors">Agûrin #EUW</a>
          <span className="text-zinc-800">|</span>
          <a href="/summoner/tr1/Caps-1234" className="hover:text-white transition-colors">Caps #TR1</a>
        </div>
      </div>

      <footer className="absolute bottom-6 text-zinc-800 text-xs">
        &copy; 2026 Report.gg &bull; Making Analysis Simple
      </footer>
    </main>
  );
}
