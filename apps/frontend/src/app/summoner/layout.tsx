import { Header } from "@/components/Header";

export default function SummonerLayout({
    children,
}: {
    children: React.ReactNode;
}) {
    return (
        <div className="min-h-screen bg-zinc-50 flex flex-col">
            <Header />
            <main className="flex-1 pt-16 flex flex-col">
                {children}
            </main>
        </div>
    );
}
