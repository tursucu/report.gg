"use client";

import React from "react";
import {
    Radar,
    RadarChart,
    PolarGrid,
    PolarAngleAxis,
    PolarRadiusAxis,
    ResponsiveContainer,
} from "recharts";
import {
    Swords,
    Coins,
    Eye,
    Shield,
    Target,
    Activity,
    Shuffle,
    Flame,
} from "lucide-react";

interface GPIProps {
    data: {
        versatility: number;
        consistency: number;
        aggression: number;
        vision: number;
        fighting: number;
        farming: number;
        survivability: number;
        objectives: number;
    };
}

export const GPIChart = ({ data }: GPIProps) => {
    const chartData = [
        { subject: "Fighting", A: data.fighting, fullMark: 100, icon: Swords },
        { subject: "Farming", A: data.farming, fullMark: 100, icon: Coins },
        { subject: "Vision", A: data.vision, fullMark: 100, icon: Eye },
        { subject: "Aggression", A: data.aggression, fullMark: 100, icon: Flame },
        { subject: "Survivability", A: data.survivability, fullMark: 100, icon: Shield },
        { subject: "Objectives", A: data.objectives, fullMark: 100, icon: Target },
        { subject: "Consistency", A: data.consistency, fullMark: 100, icon: Activity },
        { subject: "Versatility", A: data.versatility, fullMark: 100, icon: Shuffle },
    ];

    // Custom Tick Component to render Icons
    const CustomTick = ({ payload, x, y, cx, cy, ...rest }: any) => {
        const entry = chartData.find((d) => d.subject === payload.value);
        const Icon = entry ? entry.icon : null;

        return (
            <g transform={`translate(${x - 12},${y - 12})`}>
                {Icon && <Icon size={24} className="text-gray-400" />}
            </g>
        );
    };

    return (
        <div className="bg-[#1e1b4b] p-6 rounded-3xl w-full max-w-md h-[400px] flex flex-col items-center">
            <div className="flex justify-between w-full mb-4">
                <div className="flex items-center gap-2">
                    <div className="p-1 bg-white/10 rounded-md">
                        <Activity className="text-white w-5 h-5" />
                    </div>
                    <span className="text-white font-bold text-lg">GPI</span>
                </div>
                <div className="text-gray-400">ℹ️</div>
            </div>

            <ResponsiveContainer width="100%" height="100%">
                <RadarChart cx="50%" cy="50%" outerRadius="70%" data={chartData}>
                    <PolarGrid stroke="#3730a3" />
                    <PolarAngleAxis
                        dataKey="subject"
                        tick={<CustomTick />}
                    />
                    <PolarRadiusAxis angle={30} domain={[0, 100]} tick={false} axisLine={false} />
                    <Radar
                        name="GPI"
                        dataKey="A"
                        stroke="#fbbf24" // Yellow/Amber stroke
                        strokeWidth={3}
                        fill="#fbbf24"
                        fillOpacity={0.1}
                    />
                </RadarChart>
            </ResponsiveContainer>
        </div>
    );
};
