

import { ReportGGLogo } from "@/components/ReportGGLogo";
import { SearchHero } from "@/components/SearchHero";
import { cookies } from "next/headers";

export default async function Home() {
  const cookieStore = await cookies();
  const selectedRegion = cookieStore.get("selectedRegion")?.value || "TR1";

  return (
    <div className="flex flex-col min-h-screen">
      {/* <Header /> - Temporarily disabled */}

      <main className="flex-1 flex flex-col items-center justify-center text-center px-4 relative overflow-hidden pb-32">
        {/* Abstract Background */}
        <div className="absolute top-1/2 left-1/2 -translate-x-1/2 -translate-y-1/2 w-[300px] h-[300px] sm:w-[600px] sm:h-[600px] bg-zinc-100 rounded-full blur-3xl -z-10"></div>

        {/* Hero Content */}
        <ReportGGLogo className="w-64 sm:w-[500px] h-auto mb-8 sm:mb-10 text-zinc-900" />
        <p className="text-base sm:text-lg text-muted mb-8 sm:mb-10 max-w-xl text-balance">
          Enter a Riot ID to analyze match history, mastery, and performance stats.
        </p>


        {/* New Search Component */}
        <SearchHero initialRegion={selectedRegion} />

      </main>

      <footer className="py-4 sm:py-6 text-center text-[10px] sm:text-xs text-muted absolute bottom-0 w-full">
        Report.gg isn't endorsed by Riot Games using assets owned by Riot Games.
      </footer>
    </div>
  );
}
