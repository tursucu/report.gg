"use client";

import React from "react";
import {
    TrendingUp,
    Coins,
    Swords,
    Skull,
    Eye,
    Target
} from "lucide-react";

interface PerformanceOverviewProps {
    data: {
        score: number;
        goldDifferenceAt15: number;
        goldShare: number;
        damageShare: number;
        soloDeaths: number;
        soloKills: number;
        visionScore: number;
        mainRole: string;
        totalMatchesAnalyzed: number;
    };
}

const StatCard = ({ label, value, subtext, icon: Icon, color }: any) => (
    <div className="bg-[#1e1b4b] p-4 rounded-xl flex items-center justify-between">
        <div>
            <div className="text-gray-400 text-sm mb-1">{label}</div>
            <div className="text-white text-xl font-bold">{value}</div>
            {subtext && <div className="text-xs text-gray-500">{subtext}</div>}
        </div>
        <div className={`p-2 rounded-lg bg-opacity-20 ${color}`}>
            <Icon size={20} className={color.replace("bg-opacity-20", "text-current")} /> {/* Hacky color fix */}
        </div>
    </div>
);

export const PerformanceOverview = ({ data }: PerformanceOverviewProps) => {
    return (
        <div className="w-full max-w-4xl mx-auto">
            <h2 className="text-white text-2xl font-bold mb-6 flex items-center gap-2">
                <TrendingUp className="text-green-400" />
                Performance Overview
                <span className="text-sm font-normal text-gray-500 bg-[#1e1b4b] px-2 py-1 rounded-full">
                    {data.totalMatchesAnalyzed} Matches (2026)
                </span>
            </h2>

            <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
                <StatCard
                    label="GD @ 15"
                    value={`${data.goldDifferenceAt15 > 0 ? "+" : ""}${data.goldDifferenceAt15.toFixed(0)}`}
                    subtext="Gold Diff at 15m"
                    icon={Coins}
                    color="bg-yellow-500 text-yellow-500"
                />
                <StatCard
                    label="Gold Share"
                    value={`${data.goldShare.toFixed(1)}%`}
                    icon={Coins}
                    color="bg-yellow-500 text-yellow-500"
                />
                <StatCard
                    label="Damage Share"
                    value={`${data.damageShare.toFixed(1)}%`}
                    icon={Swords}
                    color="bg-red-500 text-red-500"
                />
                <StatCard
                    label="Vision Score"
                    value={data.visionScore.toFixed(1)}
                    icon={Eye}
                    color="bg-purple-500 text-purple-500"
                />
                <StatCard
                    label="Solo Kills"
                    value={data.soloKills.toFixed(1)}
                    icon={Target}
                    color="bg-green-500 text-green-500"
                />
                <StatCard
                    label="Solo Deaths"
                    value={data.soloDeaths.toFixed(1)}
                    icon={Skull}
                    color="bg-gray-500 text-gray-500"
                />
            </div>

            <div className="mt-6 p-4 bg-gradient-to-r from-indigo-900 to-purple-900 rounded-xl border border-indigo-500/30 flex justify-between items-center">
                <div>
                    <div className="text-indigo-200">Main Role</div>
                    <div className="text-2xl font-bold text-white">{data.mainRole}</div>
                </div>
                <div className="text-right">
                    <div className="text-indigo-200">RGG Score</div>
                    <div className="text-4xl font-bold text-white">{data.score.toFixed(1)}</div>
                </div>
            </div>
        </div>
    );
};
