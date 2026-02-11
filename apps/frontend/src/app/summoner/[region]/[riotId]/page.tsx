// Real API (temporarily disabled - uncomment to use real backend)
import { getSummonerServer } from "@/lib/server-api";

// Mock Data (for development)
import { getMockSummonerData } from "@/lib/mock-data";
import SummonerProfileClient from "@/components/Summoner/SummonerProfileClient";
import Link from "next/link";
import { ArrowLeft } from "lucide-react";

export default async function SummonerPage({ params }: { params: Promise<{ region: string; riotId: string }> }) {
    // 1. Safe Params Parsing (Await params for Next.js 15+)
    const resolvedParams = await params;
    const region = (resolvedParams.region as string).toUpperCase();
    const riotIdRaw = decodeURIComponent(resolvedParams.riotId as string);

    // 2. Split ID
    const lastHyphenIndex = riotIdRaw.lastIndexOf("-");
    const gameName = lastHyphenIndex !== -1 ? riotIdRaw.substring(0, lastHyphenIndex) : riotIdRaw;
    const tagLine = lastHyphenIndex !== -1 ? riotIdRaw.substring(lastHyphenIndex + 1) : region;

    // 3. Fetch Data
    // REAL API (uncomment to use):
    const initialData = await getSummonerServer(region, gameName, tagLine);

    // MOCK DATA (comment out to use real API):
    // const initialData = getMockSummonerData(region, gameName, tagLine);

    // 4. Handle 404 (SEO Friendly)
    // Note: Mock data always returns data, so this won't trigger unless using real API
    if (!initialData) {
        return (
            <div className="flex flex-col items-center justify-center min-h-screen text-center px-4 bg-zinc-50">
                <h1 className="text-2xl font-bold tracking-tight mb-2">Summoner Not Found</h1>
                <p className="text-muted mb-6">Could not find {gameName}#{tagLine} in {region}.</p>
                <div className="text-sm text-gray-500 mb-6 max-w-md mx-auto">
                    Note: If this is a new account, try searching again to trigger a fetch.
                    Check spelling and region.
                </div>
                <Link
                    href="/"
                    className="px-6 py-3 bg-black text-white rounded-xl font-bold hover:bg-zinc-800 transition-colors inline-flex items-center gap-2"
                >
                    <ArrowLeft size={16} /> Back to Search
                </Link>
            </div>
        );
    }

    // 5. Render Client Component
    return (
        <SummonerProfileClient
            initialData={initialData}
            region={region}
            gameName={gameName}
            tagLine={tagLine}
        />
    );
}
