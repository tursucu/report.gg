"use client";

import { useQuery, gql } from "@apollo/client";

const ADMIN_STATS_QUERY = gql`
  query GetAdminStats {
    adminStats {
      totalSummoners
      foundSummoners
      notFoundSummoners
    }
    recentSearches(limit: 10) {
      gameName
      tagLine
      lastUpdated
      status
    }
  }
`;

export default function AdminPage() {
    const { loading, error, data } = useQuery(ADMIN_STATS_QUERY, {
        pollInterval: 5000,
    });

    if (loading) return <div className="min-h-screen flex items-center justify-center text-zinc-500">Loading stats...</div>;
    if (error) return <div className="min-h-screen flex items-center justify-center text-red-500">Error: {error.message}</div>;

    const { totalSummoners, foundSummoners, notFoundSummoners } = data.adminStats;
    const recentSearches = data.recentSearches;

    return (
        <main className="min-h-screen bg-black text-white p-8 md:p-12 font-sans tracking-tight">
            <div className="max-w-4xl mx-auto">
                <header className="mb-12 border-b border-zinc-800 pb-6">
                    <h1 className="text-3xl font-semibold tracking-tight">System Status</h1>
                    <p className="text-zinc-400 mt-2">Real-time overview of Report.gg crawler metrics.</p>
                </header>

                {/* Stats Grid */}
                <div className="grid grid-cols-1 md:grid-cols-3 gap-4 mb-12">
                    <StatCard label="Total Profiles" value={totalSummoners} />
                    <StatCard label="Indexed (Found)" value={foundSummoners} />
                    <StatCard label="Missing (404)" value={notFoundSummoners} />
                </div>

                {/* Recent Searches List */}
                <section>
                    <h2 className="text-xl font-medium mb-6">Recent Activity</h2>
                    <div className="bg-zinc-900 rounded-lg border border-zinc-800 overflow-hidden">
                        {recentSearches.map((summoner: any, idx: number) => (
                            <div
                                key={idx}
                                className="flex items-center justify-between p-4 border-b border-zinc-800 last:border-0 hover:bg-zinc-800/50 transition-colors"
                            >
                                <div>
                                    <div className="font-medium text-white">
                                        {summoner.gameName}
                                        <span className="text-zinc-500 ml-1">#{summoner.tagLine}</span>
                                    </div>
                                    <div className="text-xs text-zinc-500 mt-0.5">
                                        {new Date(summoner.lastUpdated).toLocaleString()}
                                    </div>
                                </div>
                                {/* Status Badge */}
                                <span className={`text-xs px-2 py-1 rounded-full font-medium ${summoner.status === 'FOUND'
                                        ? 'bg-white text-black'
                                        : 'bg-zinc-800 text-zinc-400 border border-zinc-700'
                                    }`}>
                                    {summoner.status || 'UNKNOWN'}
                                </span>
                            </div>
                        ))}
                        {recentSearches.length === 0 && (
                            <div className="p-8 text-center text-zinc-500">No recent searches found.</div>
                        )}
                    </div>
                </section>
            </div>
        </main>
    );
}

function StatCard({ label, value }: { label: string, value: number }) {
    return (
        <div className="bg-zinc-900 p-6 rounded-lg border border-zinc-800">
            <div className="text-sm text-zinc-400 font-medium mb-1">{label}</div>
            <div className="text-4xl font-semibold tracking-tight text-white">{value.toLocaleString()}</div>
        </div>
    );
}
