"use client";

import { useQuery, gql } from "@apollo/client";
import { useParams } from "next/navigation"; // Correct hook for App Router params
import Link from "next/link";
import { useMemo, useState } from "react";

// Combined Query
const PROFILE_QUERY = gql`
  query GetProfileData($region: String!, $name: String!, $tag: String!) {
    getSummoner(region: $region, name: $name, tag: $tag) {
      summoner {
        puuid
        gameName
        tagLine
        profileIconId
        summonerLevel
        region
      }
      status
    }
  }
`;

const MATCHES_AND_ANALYSIS_QUERY = gql`
  query GetMatchesAndAnalysis($region: String!, $puuid: String!) {
    getMatchHistory(region: $region, puuid: $puuid) {
      matches {
        matchId
        gameMode
        gameCreation
        gameDuration
        victory
        champion {
          name
          imageUrl
        }
        kda {
          kills
          deaths
          assists
          ratio
        }
        cs
        visionScore
        
        # New Fields
        items { imageUrl }
        spells { imageUrl }
        
        participants {
            puuid
            gameName
            tagLine
            champion { imageUrl }
            teamId
            win
            kda { kills deaths assists }
            cs
            totalDamageDealtToChampions
            items { imageUrl }
            spells { imageUrl }
        }
      }
    }
    getAnalysis(region: $region, puuid: $puuid) {
      overallScore
      radarChart {
        combat
        vision
        farming
        objectives
        survival
      }
      categories {
        name
        score
        grade
        tips
      }
    }
  }
`;

export default function ProfilePage() {
    const params = useParams();
    // params.riotId is like "GameName-TagLine"
    // We need to support cases where GameName might have hyphens? 
    // Standard convention for URLs usually assumes last hyphen separates tag, but let's be safe.
    // Actually, Riot ID format is strict: Name #Tag. 
    // Let's assume the URL is constructed as Name-Tag (last part is tag).

    // Better handling: Split by last hyphen
    const rawRiotId = decodeURIComponent(params.riotId as string);
    const lastHyphenIndex = rawRiotId.lastIndexOf("-");

    const gameName = lastHyphenIndex !== -1 ? rawRiotId.substring(0, lastHyphenIndex) : rawRiotId;
    const tagLine = lastHyphenIndex !== -1 ? rawRiotId.substring(lastHyphenIndex + 1) : "";
    const region = params.region as string;

    // 1. Fetch Summoner First to get PUUID
    const { data: summonerData, loading: summonerLoading, error: summonerError } = useQuery(PROFILE_QUERY, {
        variables: { region, name: gameName, tag: tagLine },
        skip: !gameName || !tagLine,
    });

    const summoner = summonerData?.getSummoner?.summoner;
    const puuid = summoner?.puuid;

    // 2. Fetch Matches & Analysis once we have PUUID
    const { data: detailsData, loading: detailsLoading } = useQuery(MATCHES_AND_ANALYSIS_QUERY, {
        variables: { region, puuid: puuid || "" },
        skip: !puuid,
    });

    if (summonerLoading) return <LoadingScreen message="Finding Summoner..." />;
    if (summonerError) return <ErrorScreen message={summonerError.message} />;
    if (!summonerData?.getSummoner) return <ErrorScreen message="Summoner not found." />;

    const analysis = detailsData?.getAnalysis;
    const matches = detailsData?.getMatchHistory?.matches;

    return (
        <main className="min-h-screen bg-black text-zinc-100 p-4 md:p-8 font-sans">
            <div className="max-w-6xl mx-auto grid grid-cols-1 lg:grid-cols-12 gap-8">

                {/* LEFT COLUMN: Profile & Analysis (4 cols) */}
                <div className="lg:col-span-4 space-y-6">
                    {/* Profile Card */}
                    <div className="bg-zinc-900 border border-zinc-800 rounded-xl p-6 flex flex-col items-center text-center">
                        <div className="relative">
                            <img
                                src={`https://ddragon.leagueoflegends.com/cdn/14.1.1/img/profileicon/${summoner.profileIconId}.png`}
                                alt="Icon"
                                className="w-24 h-24 rounded-full border-4 border-zinc-800"
                            />
                            <div className="absolute -bottom-2 -right-2 bg-zinc-800 text-xs px-2 py-1 rounded-full border border-black">
                                {summoner.summonerLevel}
                            </div>
                        </div>
                        <h1 className="text-2xl font-bold mt-4 tracking-tight">{summoner.gameName} <span className="text-zinc-500 text-lg">#{summoner.tagLine}</span></h1>
                        <div className="mt-2 text-sm text-zinc-400 uppercase tracking-widest bg-zinc-800/50 px-3 py-1 rounded">{summoner.region}</div>
                    </div>

                    {/* Analysis Card */}
                    <div className="bg-zinc-900 border border-zinc-800 rounded-xl p-6">
                        <h2 className="text-lg font-semibold mb-4 border-b border-zinc-800 pb-2">RGG Performance</h2>
                        {detailsLoading ? (
                            <div className="text-zinc-500 text-center py-8">Analyzing match data...</div>
                        ) : analysis ? (
                            <>
                                <div className="flex justify-center mb-6">
                                    <div className="relative w-32 h-32 flex items-center justify-center">
                                        <svg viewBox="0 0 36 36" className="w-full h-full text-zinc-800">
                                            <path className="stroke-current" strokeWidth="3" fill="none" d="M18 2.0845 a 15.9155 15.9155 0 0 1 0 31.831 a 15.9155 15.9155 0 0 1 0 -31.831" />
                                            <path className="stroke-white drop-shadow-[0_0_10px_rgba(255,255,255,0.5)]" strokeDasharray={`${analysis.overallScore}, 100`} strokeWidth="3" fill="none" d="M18 2.0845 a 15.9155 15.9155 0 0 1 0 31.831" />
                                        </svg>
                                        <div className="absolute inset-0 flex flex-col items-center justify-center">
                                            <span className="text-3xl font-bold">{analysis.overallScore.toFixed(0)}</span>
                                            <span className="text-[10px] text-zinc-500 uppercase tracking-wide">Score</span>
                                        </div>
                                    </div>
                                </div>

                                <div className="space-y-3">
                                    {analysis.categories.map((cat: any) => (
                                        <div key={cat.name} className="flex items-center justify-between text-sm">
                                            <span className="text-zinc-400">{cat.name}</span>
                                            <div className="flex items-center gap-3">
                                                <div className="h-1.5 w-24 bg-zinc-800 rounded-full overflow-hidden">
                                                    <div className="h-full bg-white transition-all duration-500" style={{ width: `${cat.score}%` }}></div>
                                                </div>
                                                <span className={`font-bold w-4 text-center ${getGradeColor(cat.grade)}`}>{cat.grade}</span>
                                            </div>
                                        </div>
                                    ))}
                                </div>
                            </>
                        ) : (
                            <div className="text-zinc-500">No analysis available.</div>
                        )}
                    </div>
                </div>

                {/* RIGHT COLUMN: Match History (8 cols) */}
                <div className="lg:col-span-8">
                    <h2 className="text-xl font-semibold mb-6 flex items-center justify-between">
                        Match History
                        <span className="text-xs font-normal text-zinc-500 bg-zinc-900 px-2 py-1 rounded border border-zinc-800">Last 20 Games</span>
                    </h2>

                    <div className="space-y-3">
                        {detailsLoading ? (
                            Array(5).fill(0).map((_, i) => <MatchSkeleton key={i} />)
                        ) : matches?.map((match: any) => (
                            <MatchCard key={match.matchId} match={match} />
                        ))}
                    </div>
                </div>
            </div>
        </main>
    );
}

function MatchCard({ match }: { match: any }) {
    const [expanded, setExpanded] = useState(false);
    const isWin = match.victory;
    const durationMin = Math.floor(match.gameDuration / 60);
    const durationSec = match.gameDuration % 60;

    return (
        <div className={`group border-l-4 rounded-r-lg transition-all overflow-hidden ${isWin ? "bg-zinc-900/50 border-emerald-500" : "bg-zinc-900/30 border-red-500"
            }`}>
            {/* Summary Row */}
            <div
                className="p-4 flex flex-wrap md:flex-nowrap items-center gap-4 cursor-pointer hover:bg-zinc-800/30"
                onClick={() => setExpanded(!expanded)}
            >
                {/* Game Info */}
                <div className="w-24 text-xs text-zinc-500">
                    <div className={`font-bold mb-1 ${isWin ? "text-emerald-400" : "text-red-400"}`}>{isWin ? "Victory" : "Defeat"}</div>
                    <div>{match.gameMode}</div>
                    <div>{durationMin}m {durationSec}s</div>
                    <div className="mt-1 text-[10px]">{new Date(match.gameCreation).toLocaleDateString()}</div>
                </div>

                {/* Champion & Spells */}
                <div className="flex items-center gap-2">
                    <img
                        src={match.champion.imageUrl}
                        alt={match.champion.name}
                        className="w-12 h-12 rounded-lg"
                    />
                    <div className="flex flex-col gap-1">
                        {match.spells.map((s: any, i: number) => (
                            <img key={i} src={s.imageUrl} className="w-5 h-5 rounded border border-zinc-800" />
                        ))}
                    </div>
                </div>

                {/* KDA */}
                <div className="w-24">
                    <div className="text-lg font-bold text-white tracking-tight">
                        {match.kda.kills} <span className="text-zinc-600">/</span> <span className="text-red-400">{match.kda.deaths}</span> <span className="text-zinc-600">/</span> {match.kda.assists}
                    </div>
                    <div className="text-xs text-zinc-500">
                        {match.kda.ratio.toFixed(2)} KDA
                    </div>
                </div>

                {/* Stats */}
                <div className="text-xs text-zinc-400 w-20 space-y-1">
                    <div><span className="text-white font-medium">{match.cs}</span> CS</div>
                    <div><span className="text-white font-medium">{match.visionScore}</span> Vis</div>
                </div>

                {/* Items */}
                <div className="flex flex-1 gap-1 flex-wrap">
                    {match.items.map((item: any, i: number) => (
                        <img
                            key={i}
                            src={item.imageUrl}
                            className="w-7 h-7 rounded bg-zinc-800 border border-zinc-700"
                            title={`Item ${i}`}
                        />
                    ))}
                    {Array(7 - match.items.length).fill(0).map((_, i) => (
                        <div key={`empty-${i}`} className="w-7 h-7 rounded bg-zinc-800/50 border border-zinc-800" />
                    ))}
                </div>

                {/* Expand Toggle */}
                <div className="text-zinc-500">
                    <svg className={`w-5 h-5 transition-transform ${expanded ? "rotate-180" : ""}`} fill="none" viewBox="0 0 24 24" stroke="currentColor">
                        <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M19 9l-7 7-7-7" />
                    </svg>
                </div>
            </div>

            {/* Detailed View */}
            {expanded && (
                <div className="border-t border-zinc-800 bg-zinc-950/50 p-4 animate-in slide-in-from-top-2 duration-200">
                    <div className="grid grid-cols-1 md:grid-cols-2 gap-8">
                        <TeamTable teamId={100} match={match} />
                        <TeamTable teamId={200} match={match} />
                    </div>
                </div>
            )}
        </div>
    );
}

function TeamTable({ teamId, match }: { teamId: number, match: any }) {
    const players = match.participants.filter((p: any) => p.teamId === teamId);
    const isWin = players[0]?.win;

    return (
        <div>
            <h4 className={`text-xs font-bold mb-2 uppercase tracking-wider ${isWin ? "text-emerald-400" : "text-red-400"}`}>
                {isWin ? "Winning Team" : "Losing Team"}
            </h4>
            <div className="space-y-1">
                {players.map((p: any) => (
                    <div key={p.puuid} className="flex items-center text-xs p-1 rounded hover:bg-zinc-800/30 transition-colors">
                        <div className="relative mr-2">
                            <img src={p.champion.imageUrl} className="w-6 h-6 rounded" />
                        </div>
                        <div className="w-24 truncate font-medium text-zinc-300">
                            {p.gameName}
                        </div>
                        <div className="w-16 text-center text-white">
                            {p.kda.kills}/{p.kda.deaths}/{p.kda.assists}
                        </div>
                        <div className="flex gap-0.5">
                            {p.items.slice(0, 6).map((item: any, i: number) => (
                                <img key={i} src={item.imageUrl} className="w-5 h-5 rounded bg-zinc-800" />
                            ))}
                        </div>
                        <div className="ml-auto text-zinc-500 w-10 text-right">
                            {p.cs} CS
                        </div>
                    </div>
                ))}
            </div>
        </div>
    );
}

function LoadingScreen({ message }: { message: string }) {
    return (
        <div className="min-h-screen bg-black text-white flex flex-col items-center justify-center space-y-4">
            <div className="w-6 h-6 border-2 border-white/20 border-t-white rounded-full animate-spin"></div>
            <p className="text-zinc-500 animate-pulse">{message}</p>
        </div>
    );
}

function ErrorScreen({ message }: { message: string }) {
    return (
        <div className="min-h-screen bg-black text-white flex items-center justify-center">
            <div className="text-center">
                <h1 className="text-4xl font-bold mb-2">404</h1>
                <p className="text-zinc-500">{message}</p>
                <Link href="/" className="mt-8 inline-block px-6 py-2 bg-white text-black rounded hover:bg-zinc-200 transition-colors">Go Home</Link>
            </div>
        </div>
    );
}

function MatchSkeleton() {
    return (
        <div className="h-20 bg-zinc-900/50 rounded animate-pulse border-l-4 border-zinc-800"></div>
    )
}

function getGradeColor(grade: string) {
    if (grade.startsWith('S')) return 'text-yellow-400';
    if (grade.startsWith('A')) return 'text-emerald-400';
    if (grade.startsWith('B')) return 'text-blue-400';
    return 'text-zinc-500';
}
