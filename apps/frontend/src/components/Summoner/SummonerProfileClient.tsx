"use client";

import { useState, useEffect } from "react";
import { useRouter } from "next/navigation";
import { getMatchesAction, updateSummonerAction } from "@/lib/server-api";
import SmartTooltip from "../ui/SmartTooltip";


interface SummonerProfileClientProps {
    initialData: any;
    region: string;
    gameName: string;
    tagLine: string;
}

export default function SummonerProfileClient({ initialData, region, gameName, tagLine }: SummonerProfileClientProps) {
    const router = useRouter();
    const [matches, setMatches] = useState<any[]>(initialData?.matches || []);
    const [offset, setOffset] = useState(20); // Initial 20 loaded
    const [isLoadingMore, setIsLoadingMore] = useState(false);
    const [hasMore, setHasMore] = useState(true);
    const [isUpdating, setIsUpdating] = useState(false);
    const [lastUpdated, setLastUpdated] = useState<string | null>(initialData?.lastUpdated || null);

    const timeAgo = (dateString: string | null) => {
        if (!dateString) return "Bilinmiyor";
        const date = new Date(dateString);
        const now = new Date();
        const seconds = Math.floor((now.getTime() - date.getTime()) / 1000);

        if (seconds < 60) return "az önce";
        const minutes = Math.floor(seconds / 60);
        if (minutes < 60) return `${minutes} dakika önce`;
        const hours = Math.floor(minutes / 60);
        if (hours < 24) return `${hours} saat önce`;
        const days = Math.floor(hours / 24);
        return `${days} gün önce`;
    };

    if (!initialData) {
        return (
            <div className="flex flex-col items-center justify-center min-h-screen">
                <p className="text-zinc-500">No data available.</p>
            </div>
        );
    }

    const loadMoreMatches = async () => {
        if (isLoadingMore || !hasMore) return;
        setIsLoadingMore(true);

        try {
            const newMatches = await getMatchesAction(region, initialData.puuid, offset, 20);
            if (newMatches && newMatches.length > 0) {
                setMatches((prev) => [...prev, ...newMatches]);
                setOffset((prev) => prev + 20);
                if (newMatches.length < 20) setHasMore(false);
            } else {
                setHasMore(false);
            }
        } catch (error) {
            console.error("Failed to load more matches:", error);
        } finally {
            setIsLoadingMore(false);
        }
    };

    const handleUpdate = async () => {
        if (isUpdating) return;
        setIsUpdating(true);
        try {
            const updatedSummoner = await updateSummonerAction(region, gameName, tagLine);
            if (updatedSummoner) {
                // Update local state
                // Ideally we should update the whole context or refresh page
                // But for now let's just prepend new matches?
                // Or just reload the page to get fresh data from server
                if (updatedSummoner && updatedSummoner.lastUpdated) {
                    setLastUpdated(updatedSummoner.lastUpdated);
                }
                router.refresh();
                // And maybe update matches state manually to instant feedback?
                // The router.refresh() might take a moment.
                // Let's rely on router.refresh() for simplicity as it re-runs server components.
            }
        } catch (error) {
            console.error("Update failed:", error);
        } finally {
            setIsUpdating(false);
        }
    };

    const profileIconUrl = `https://ddragon.leagueoflegends.com/cdn/14.24.1/img/profileicon/${initialData.profileIconId}.png`;

    return (
        <div className="w-full">
            {/* Profile Header Section */}
            <div className="bg-white border-b border-zinc-900/10">
                <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
                    <div className="flex flex-col items-center md:flex-row md:items-start gap-4 md:gap-6 py-6 md:py-8 relative text-center md:text-left">
                        {/* Profile Icon */}
                        <div className="relative shrink-0">
                            <div className="relative">
                                <img
                                    src={profileIconUrl}
                                    alt="Profile Icon"
                                    className="w-24 h-24 sm:w-32 sm:h-32 rounded-2xl border-2 sm:border-4 border-white shadow-xl"
                                />
                                <div className="absolute -bottom-3 left-1/2 -translate-x-1/2 bg-black text-white text-sm font-bold px-4 py-1 rounded-full shadow-lg">
                                    {initialData.summonerLevel}
                                </div>
                            </div>
                        </div>

                        {/* Summoner Info */}
                        <div className="flex-1 w-full md:w-auto flex flex-col items-center md:items-start">
                            <h1 className="text-xl sm:text-3xl font-black tracking-tight flex items-center justify-center md:justify-start flex-wrap gap-1">
                                {gameName}
                                <span className="text-zinc-400 font-medium whitespace-nowrap">#{tagLine}</span>
                            </h1>
                            <p className="text-sm text-zinc-600 mt-1">
                                {region} • Ranked Solo/Duo
                            </p>
                            <button
                                onClick={handleUpdate}
                                disabled={isUpdating}
                                className="mt-4 px-6 py-2 bg-zinc-900 text-white text-sm font-bold rounded-lg hover:bg-zinc-800 transition-colors disabled:opacity-50 disabled:cursor-not-allowed">
                                {isUpdating ? 'Güncelleniyor...' : 'Güncelle'}
                            </button>
                            {lastUpdated && (
                                <div className="mt-2">
                                    <SmartTooltip content={new Date(lastUpdated).toLocaleString('tr-TR')}>
                                        <div className="text-xs text-zinc-500 cursor-pointer border-b border-dashed border-zinc-400 inline-block">
                                            Son güncelleme: {timeAgo(lastUpdated)}
                                        </div>
                                    </SmartTooltip>
                                </div>
                            )}
                        </div>
                    </div>
                </div>
            </div>

            {/* Content Area - Match History */}
            <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
                <div className="flex flex-col gap-4">
                    <h2 className="text-xl font-bold text-zinc-900">Maç Geçmişi</h2>

                    <div className="space-y-3">
                        {matches.map((match: any) => (
                            <div
                                key={match.matchId}
                                className={`flex items-center gap-4 p-4 rounded-lg border ${match.win ? 'bg-blue-50 border-blue-100' : 'bg-red-50 border-red-100'}`}
                            >
                                {/* Champion Icon */}
                                <div className="relative w-12 h-12 shrink-0">
                                    <img
                                        src={`https://ddragon.leagueoflegends.com/cdn/14.24.1/img/champion/${match.championName}.png`}
                                        alt={match.championName}
                                        className="w-full h-full rounded-full border border-zinc-200"
                                        onError={(e) => { (e.target as HTMLImageElement).src = "https://ddragon.leagueoflegends.com/cdn/14.24.1/img/profileicon/29.png" }}
                                    />
                                    <div className={`absolute -bottom-1 -right-1 w-5 h-5 flex items-center justify-center text-[10px] font-bold text-white rounded-full ${match.win ? 'bg-blue-500' : 'bg-red-500'}`}>
                                        {match.win ? 'W' : 'L'}
                                    </div>
                                </div>

                                {/* Info */}
                                <div className="flex-1 min-w-0">
                                    <div className="flex items-center justify-between">
                                        <div>
                                            <p className="font-bold text-zinc-900">{match.championName}</p>
                                            <p className="text-xs text-zinc-500">{match.gameMode}</p>
                                        </div>
                                        <div className="text-right">
                                            <p className="font-mono font-bold text-zinc-900">
                                                {match.kills}/{match.deaths}/{match.assists}
                                            </p>
                                            <p className="text-xs text-zinc-500">
                                                {new Date(match.gameCreation).toLocaleDateString('tr-TR')}
                                            </p>
                                        </div>
                                    </div>
                                </div>
                            </div>
                        ))}
                    </div>

                    {/* Load More Button */}
                    {hasMore && (
                        <button
                            onClick={loadMoreMatches}
                            disabled={isLoadingMore}
                            className="w-full py-4 mt-4 bg-white border border-zinc-200 rounded-xl text-zinc-600 font-medium hover:bg-zinc-50 hover:text-zinc-900 transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
                        >
                            {isLoadingMore ? 'Yükleniyor...' : (
                                <span className="flex items-center justify-center gap-2">
                                    Daha Fazla Göster
                                    <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                                        <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M19 9l-7 7-7-7" />
                                    </svg>
                                </span>
                            )}
                        </button>
                    )}
                </div>
            </div>
        </div>
    );
}
