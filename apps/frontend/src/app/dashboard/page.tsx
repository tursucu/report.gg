"use client";

import { gql, useQuery, useMutation } from "@apollo/client";
import { useRouter } from "next/navigation";
import { useEffect } from "react";
import Link from "next/link";
import { Shield } from "lucide-react"; // Icon for Riot

// Query to fetch User + Riot Accounts
const ME_QUERY = gql`
  query Me {
    me {
      id
      email
      riotAccounts {
        puuid
        gameName
        tagLine
        region
        profileIconId
        summonerLevel
      }
    }
  }
`;

// Mutation to Link Account (Mock)
const LINK_RIOT_MUTATION = gql`
  mutation LinkRiotAccount($code: String!) {
    linkRiotAccount(code: $code) {
      id
      riotAccounts {
        gameName
        tagLine
      }
    }
  }
`;

export default function DashboardPage() {
    const router = useRouter();
    const { data, loading, error, refetch } = useQuery(ME_QUERY);
    const [linkAccount, { loading: linking }] = useMutation(LINK_RIOT_MUTATION);

    // Auth Guard
    useEffect(() => {
        const token = localStorage.getItem("token");
        if (!token) {
            router.push("/login");
        }
    }, [router]);

    // Handle errors (e.g. invalid token)
    if (error) {
        return <div className="p-10 text-center">Error: {error.message}. <Link href="/login" className="underline">Login again</Link></div>;
    }

    const handleConnectRiot = async () => {
        // Real RSO Redirect
        const clientId = "your_client_id_here"; // Note: User needs to populate this in frontend too or env
        const redirectUri = encodeURIComponent("http://localhost:3000/oauth/callback/riot");
        const scope = "openid"; // Access to account data

        // Since we don't have env vars in client exposed yet, we will rely on user filling this or fetching config.
        // For now, I'll alert the user to configure.
        window.location.href = `https://auth.riotgames.com/authorize?client_id=${clientId}&redirect_uri=${redirectUri}&response_type=code&scope=${scope}`;
    }

    if (loading) return <div className="flex h-screen items-center justify-center">Loading...</div>;

    const user = data?.me;

    return (
        <div className="min-h-screen bg-subtle">
            {/* Navbar */}
            <nav className="bg-background border-b border-border px-8 py-4 flex justify-between items-center">
                <div className="font-bold tracking-tighter text-xl">REPORT.GG <span className="text-muted font-normal text-sm ml-2">Dashboard</span></div>
                <div className="flex gap-4 items-center">
                    <div className="text-sm font-medium">{user?.email}</div>
                    <button onClick={() => { localStorage.removeItem("token"); router.push("/login"); }} className="text-sm text-red-500 hover:underline">
                        Logout
                    </button>
                </div>
            </nav>

            <main className="max-w-4xl mx-auto py-12 px-6">
                <h1 className="text-3xl font-bold mb-8">Your Accounts</h1>

                {/* Account List */}
                <div className="grid gap-6">
                    {user?.riotAccounts?.length === 0 ? (
                        <div className="bg-background border border-border rounded-xl p-8 text-center">
                            <div className="text-muted mb-4">No Riot Accounts linked yet.</div>
                            <button
                                onClick={handleConnectRiot}
                                disabled={linking}
                                className="px-6 py-3 bg-[#D32936] text-white font-bold rounded-lg hover:opacity-90 transition-opacity flex items-center gap-2 mx-auto"
                            >
                                <Shield className="w-5 h-5" />
                                {linking ? "Connecting..." : "Connect Riot Account"}
                            </button>
                            <p className="mt-4 text-xs text-muted">
                                (Simulates connecting via RSO)
                            </p>
                        </div>
                    ) : (
                        <div className="space-y-4">
                            {user?.riotAccounts?.map((acc: any) => (
                                <div key={acc.puuid} className="bg-background border border-border rounded-xl p-6 flex items-center gap-4">
                                    <div className="w-16 h-16 bg-zinc-100 rounded-full overflow-hidden relative">
                                        {/* Just a placeholder or use ddragon logic later */}
                                        <img
                                            src={`https://ddragon.leagueoflegends.com/cdn/14.24.1/img/profileicon/${acc.profileIconId}.png`}
                                            alt="Icon"
                                            className="w-full h-full object-cover"
                                        />
                                    </div>
                                    <div>
                                        <div className="font-bold text-lg">{acc.gameName} <span className="text-muted text-sm">#{acc.tagLine}</span></div>
                                        <div className="text-sm text-muted">{acc.region} • Level {acc.summonerLevel}</div>
                                    </div>
                                    <div className="ml-auto">
                                        <Link href={`/summoner/${acc.region}/${acc.gameName}-${acc.tagLine}`} className="px-4 py-2 border border-border rounded-lg text-sm hover:bg-subtle">
                                            View Profile
                                        </Link>
                                    </div>
                                </div>
                            ))}

                            <div className="mt-6">
                                <button
                                    onClick={handleConnectRiot}
                                    disabled={linking}
                                    className="px-4 py-2 text-sm text-muted hover:text-foreground border border-dashed border-border rounded-lg w-full hover:bg-subtle transition-colors"
                                >
                                    + Link another account
                                </button>
                            </div>
                        </div>
                    )}
                </div>
            </main>
        </div>
    );
}
