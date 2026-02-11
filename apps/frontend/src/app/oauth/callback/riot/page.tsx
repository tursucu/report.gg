"use client";

import { Suspense, useEffect } from "react";
import { useRouter, useSearchParams } from "next/navigation";
import { gql, useMutation } from "@apollo/client";

const LINK_RIOT_MUTATION = gql`
  mutation LinkRiotAccount($code: String!) {
    linkRiotAccount(code: $code) {
      id
      email
    }
  }
`;

function RiotCallbackContent() {
    const router = useRouter();
    const searchParams = useSearchParams();
    const [linkAccount, { loading, error }] = useMutation(LINK_RIOT_MUTATION);

    useEffect(() => {
        const code = searchParams.get("code");
        const link = async () => {
            if (code) {
                try {
                    await linkAccount({ variables: { code } });
                    router.push("/dashboard"); // Success
                } catch (err) {
                    console.error(err);
                    // Stay on page to show error
                }
            }
        };
        link();
    }, [searchParams, linkAccount, router]);

    return (
        <div className="flex h-screen items-center justify-center flex-col gap-4">
            {loading && <div className="text-xl font-bold animate-pulse">Linking Riot Account...</div>}
            {error && (
                <div className="text-red-500 text-center">
                    <h2 className="text-xl font-bold">Connection Failed</h2>
                    <p>{error.message}</p>
                    <button onClick={() => router.push("/dashboard")} className="mt-4 px-4 py-2 bg-zinc-900 text-white rounded">
                        Return to Dashboard
                    </button>
                </div>
            )}
        </div>
    );
}

export default function RiotCallbackPage() {
    return (
        <Suspense fallback={<div>Loading callback...</div>}>
            <RiotCallbackContent />
        </Suspense>
    );
}
