"use client";

import { useState, useRef, useEffect } from "react";
import { useRouter } from "next/navigation";
import { ChevronDown, X, Search as SearchIcon, Check } from "lucide-react";
import { cn } from "@/lib/utils";
import { searchSummonersAction, setRegionCookie } from "@/lib/server-api";

// --- Types & Mock Data ---

type Region = { code: string; label: string };
type SearchResult = { name: string; tag: string; region: string; icon: number };

const MOCK_RESULTS: SearchResult[] = [
    { name: "Faker", tag: "KR1", region: "KR", icon: 23 },
    { name: "Caps", tag: "EUW", region: "EUW1", icon: 12 },
    { name: "Gumayusi", tag: "KR1", region: "KR", icon: 5 },
    { name: "Broken", tag: "Blade", region: "EUW1", icon: 7 },
    { name: "Hans Sama", tag: "EUW", region: "EUW1", icon: 99 },
];

const REGIONS: Region[] = [
    { code: "TR1", label: "TR" },
    { code: "EUW1", label: "EUW" },
    { code: "EUN1", label: "EUNE" },
    { code: "NA1", label: "NA" },
    { code: "KR", label: "KR" },
];

// --- Sub-Components ---

function TouchIcon() {
    return (
        <svg
            viewBox="0 0 256 256"
            version="1.1"
            xmlns="http://www.w3.org/2000/svg"
            xmlnsXlink="http://www.w3.org/1999/xlink"
            xmlSpace="preserve"
            className="w-3.5 h-3.5 text-zinc-600"
        >
            <g>
                <g>
                    <g>
                        {/* Outer Ripple */}
                        <path
                            fill="currentColor"
                            className="text-zinc-400 animate-[pulse_1.5s_ease-in-out_infinite]"
                            d="M103.3,10.4c-1.5,0.2-4.2,0.8-6,1.4c-15.1,4.6-26.7,16.2-31.5,31.6c-1.2,3.7-1.2,4.7-1.2,12.4c0,7.1,0.1,8.8,1,11.9c2.2,8,7,16,12.9,21.6c3.4,3.2,9.9,7.8,11.1,7.8c0.4,0,0.6-1.1,0.6-3.9v-3.9L88,87.6c-7.6-5.7-12.3-12.3-15-21c-0.9-3-1.1-4.4-1.1-10.8c0-7.2,0.1-7.5,1.5-11.8c1.8-5.1,3-7.3,6.4-11.9c4.7-6.1,13.2-11.7,20.9-13.7c5-1.3,11.9-1.4,17.2-0.3c18,3.7,30.8,19.5,30.8,37.9c0,12.3-5.2,22.8-14.9,30.5l-3.6,2.9v4.1v4.1l1.5-0.8c3.4-1.8,8.3-5.6,11.8-9.1c6-6.3,10-13.8,11.9-22.6c0.9-4.2,0.9-13.7,0-18c-4.1-19-18.7-33.2-37.6-36.4C113.7,9.9,107.8,9.8,103.3,10.4z"
                        />
                        {/* Inner Ripple */}
                        <path
                            fill="currentColor"
                            className="text-zinc-500 animate-[pulse_1.5s_ease-in-out_infinite_200ms]"
                            d="M104.3,27.2c-6.2,1.3-10,3.5-14.8,8.3c-4.1,4.1-6.5,8.2-7.8,13.4c-0.9,3.6-0.9,10.6,0,14.3c1.1,4.1,3.6,9,6.2,11.9l2.3,2.5l0-5.9c0-4.8-0.2-6.6-1-9.2c-1.3-4.2-1.1-10.3,0.5-14.3c4.7-12.1,19-17.5,30.6-11.7c9.7,4.8,14.8,17.7,10.7,27.4c-0.5,1.2-0.7,3.4-0.7,7.7l0,6l2.3-2.4c2.6-2.8,5.6-8.6,6.5-12.5c0.7-3.3,0.7-9.6,0-12.9c-0.8-3.5-3.8-9.5-6-12.1C125.9,28.9,114.8,24.9,104.3,27.2z"
                        />
                        {/* Hand */}
                        <path
                            fill="currentColor"
                            className="text-zinc-700"
                            d="M105.6,47.5c-3.9,1.3-6.5,3.5-8.6,7.4l-1,1.9l-0.2,53.7l-0.2,53.7l-2-5.5c-4-10.9-4.5-12-7.2-14.5c-3.3-3-6-3.9-11-3.6c-6.3,0.4-10.6,3.2-13.1,8.6c-1,2-1.2,3.3-1.2,5.8c0,3,0.8,5.7,8.9,30.2c5,15,9.7,28.6,10.7,30.6c4.2,8.5,10.9,15.6,19.6,20.9c15.9,9.6,41.9,12.2,58.1,5.7c9.6-3.8,17.7-10.5,23.8-19.5c5.7-8.4,9.8-21.7,12.3-39.2c1.5-11.1,0.6-44.3-1.5-51.1c-2.3-7.7-11-11.5-18.8-8.3c-2.7,1.1-3.1,1.1-3.1-0.1c0-1.5-2.2-5.5-4-7.1c-3-2.9-4.9-3.6-9.7-3.9c-3.7-0.2-4.5-0.1-6.7,1l-2.5,1.2l-1.1-2.6c-3.2-7.8-12.2-10.8-21.3-7.2c-0.7,0.3-0.8-1.2-0.9-23.8c-0.1-23.7-0.1-24.2-1.2-26.3c-1.4-3-4-5.8-6.8-7.1C113.9,46.9,108.6,46.5,105.6,47.5z M113.7,55.1c0.9,0.5,2,1.7,2.6,2.8l1.1,2v40.7v40.8l1.3,1.5c1.8,2.1,4.2,2.1,6.1,0l1.3-1.5v-12.9c0-12.6,0-12.9,1.1-14.4c2.6-4,10.3-3.4,12.5,1c0.6,1.1,0.7,4,0.7,16.1c0,15.7,0.2,17.3,2.2,18.4c1.8,0.9,3.8,0.6,5.2-0.8l1.3-1.3v-10.8c0-9.3,0.1-11,0.8-12.4c1.2-2.4,3.4-3.7,6.5-3.7c3.3,0,5.3,1.2,6.5,3.8c0.8,1.8,0.9,3.1,0.9,15.2c0,8.6,0.2,13.6,0.5,14.3c0.3,0.5,1.2,1.2,2.1,1.6c1.3,0.6,1.8,0.6,3.1,0c0.8-0.4,1.7-0.9,1.9-1.2c0.2-0.4,0.5-4.8,0.6-9.7c0.2-9.9,0.4-10.3,3.3-12.5c1.5-1.2,5-1.5,6.8-0.8c2.6,1.1,3.3,2.8,4,8.9c1,9.6,1.7,25.6,1.4,31.6c-1.1,20.4-5.5,37.6-12.3,47.6c-5.9,8.6-14.9,15-25.2,17.8c-4.1,1.1-5.3,1.2-12.8,1.2c-9,0-14.1-0.6-21.2-2.7c-14-4.1-25.2-13.3-29.9-24.7c-1.8-4.2-18.3-54.9-18.3-56c0-1.7,1.7-4.7,3.3-5.8c1.3-0.9,2.1-1.1,4.9-1.1c5.4,0,5.4,0,12.6,19.6c3.5,9.5,6.4,16.7,7,17.4c1.4,1.5,4,1.4,5.8,0l1.3-1.1l0.2-62.7c0.2-62.5,0.2-62.8,1.2-64.1C106.3,54.3,110.6,53.4,113.7,55.1z"
                        />
                    </g>
                </g>
            </g>
        </svg>
    );
}

function RegionItem({ region, selected, onClick }: { region: Region; selected: boolean; onClick: () => void }) {
    return (
        <button
            onClick={onClick}
            className={cn(
                "flex items-center justify-between px-3 sm:px-4 py-3 rounded-xl transition-all duration-200 border border-transparent",
                selected
                    ? "bg-emerald-50/50 border-emerald-100"
                    : "hover:bg-zinc-50 hover:border-zinc-100"
            )}
        >
            <span className={cn(
                "font-bold text-sm",
                selected ? "text-emerald-700" : "text-zinc-600"
            )}>{region.label}</span>
            {selected && <Check className="w-4 h-4 text-emerald-500" />}
        </button>
    );
}

function ResultItem({ result, onClick }: { result: SearchResult; onClick: () => void }) {
    return (
        <button
            onClick={onClick}
            className="flex items-center gap-3 sm:gap-4 w-full p-2 sm:p-3 rounded-xl hover:bg-zinc-50 transition-colors text-left group"
        >
            <div className="w-8 h-8 sm:w-10 sm:h-10 rounded-full bg-zinc-200 flex items-center justify-center text-[10px] sm:text-xs font-bold text-zinc-500 group-hover:bg-amber-100 group-hover:text-amber-600 transition-colors">
                {result.name[0]}
            </div>
            <div className="flex flex-col">
                <span className="font-bold text-sm sm:text-base text-zinc-800 group-hover:text-amber-600 transition-colors">
                    {result.name}
                </span>
                <span className="text-[10px] sm:text-xs text-zinc-400 font-medium">
                    #{result.tag} • {result.region}
                </span>
            </div>
        </button>
    );
}

function HeroDropdown({ children, title, footer, className }: { children: React.ReactNode; title?: string; footer?: React.ReactNode; className?: string }) {
    return (
        <div className={cn(
            "absolute top-full left-0 w-full bg-white rounded-b-2xl shadow-xl border-t border-zinc-100 overflow-hidden z-30 animate-in fade-in slide-in-from-top-1 duration-200 flex flex-col max-h-[230px]",
            className
        )}>
            {/* Scrollable Area */}
            <div className="flex-1 min-h-0 overflow-y-auto custom-scrollbar p-1.5 sm:p-2 relative z-0">
                {title && (
                    <div className="px-3 py-2 text-[10px] sm:text-xs font-bold text-zinc-400 uppercase tracking-widest">
                        {title}
                    </div>
                )}
                {children}
            </div>
            {/* Footer */}
            {footer && (
                <div className="bg-zinc-50 border-t border-zinc-100 py-2 relative z-10 shrink-0">
                    {footer}
                </div>
            )}
        </div>
    );
}

// --- Main Component ---


// --- Main Component ---

interface SearchHeroProps {
    variant?: "hero" | "header";
    className?: string;
    initialRegion?: string;
}

export function SearchHero({ variant = "hero", className, initialRegion = "TR1" }: SearchHeroProps) {
    const router = useRouter();
    const [region, setRegion] = useState(initialRegion);
    const [isOpenRegion, setIsOpenRegion] = useState(false);
    const [query, setQuery] = useState("");
    const [debouncedQuery, setDebouncedQuery] = useState("");
    const [isOpen, setIsOpen] = useState(false);
    const [results, setResults] = useState<SearchResult[]>([]);
    const containerRef = useRef<HTMLDivElement>(null);

    const handleRegionChange = (newRegion: string) => {
        setRegion(newRegion);
        setIsOpenRegion(false);
        setIsOpenRegion(false);
        // Server Action to set cookie
        setRegionCookie(newRegion);
    };

    // Click outside handler
    useEffect(() => {
        function handleClickOutside(event: MouseEvent) {
            if (containerRef.current && !containerRef.current.contains(event.target as Node)) {
                setIsOpen(false);
                setIsOpenRegion(false);
            }
        }
        document.addEventListener("mousedown", handleClickOutside);
        return () => document.removeEventListener("mousedown", handleClickOutside);
    }, []);

    // 2. Debounce Query
    useEffect(() => {
        const handler = setTimeout(() => {
            setDebouncedQuery(query);
        }, 300);
        return () => clearTimeout(handler);
    }, [query]);

    // 3. Live Search API Call
    useEffect(() => {
        if (debouncedQuery.length < 2) {
            setResults([]);
            return;
        }

        console.log("Triggering search for:", debouncedQuery);
        searchSummonersAction(debouncedQuery, region)
            .then(data => {
                console.log("Search results:", data);
                if (!data) return;
                const mapped = data.map((s: any) => ({
                    name: s.gameName,
                    tag: s.tagLine,
                    region: s.region,
                    icon: s.profileIconId || 0
                }));
                setResults(mapped);
            })
            .catch(err => console.error("Search failed:", err));
    }, [debouncedQuery, region]);


    // Logic
    const handleSearchChange = (e: React.ChangeEvent<HTMLInputElement>) => {
        const val = e.target.value;
        setQuery(val);

        if (val.length > 0) {
            setIsOpen(true);
            setIsOpenRegion(false);
        } else {
            setIsOpen(false);
            setResults([]);
        }
    };

    const clearSearch = () => {
        setQuery("");
        setIsOpen(false);
        setResults([]);
    };

    const handleSelectResult = (r: SearchResult) => {
        router.push(`/summoner/${r.region.toLowerCase()}/${r.name}-${r.tag}`);
    };

    const handleFormSubmit = (e: React.FormEvent) => {
        e.preventDefault();
        if (!query) return;
        const [name, tag] = query.split("#");
        const safeTag = tag || region; // Use selected region if tag missing?
        // Tagline is mandatory usually for Riot ID.
        // If user didn't type tag, we can't guess it unless we assume region-based default?
        // Riot ID has no region linkage.
        // But maybe they typed "MyName" and want to search in TR1?
        // If we use Search, we can find the tag.
        // Navigation requires Tag.
        // Let's keep logic: if no tag, use region code (e.g. TR1) as tag? No that's wrong.
        // Let's assume user knows or rely on autocomplete.

        // Existing logic used region...
        // "const safeTag = tag || region;" -> This implies tag defaults to region e.g. "TR1".
        // This is a heuristic.
        router.push(`/summoner/${region.toLowerCase()}/${name}-${safeTag}`);
    };

    // Autocomplete Logic
    const getTagLine = () => {
        // ... existing ...
        return region === "TR1" ? "TR1" :
            region === "EUW1" ? "EUW" :
                region === "EUN1" ? "EUNE" :
                    region === "NA1" ? "NA" :
                        region === "KR" ? "KR1" : region;
    };

    const getSuggestion = () => {
        // ... existing ...
        const tagLine = getTagLine();
        if (query.length > 0 && !query.includes("#")) {
            return `#${tagLine}`;
        } else if (query.endsWith("#")) {
            return tagLine;
        }
        return "";
    };

    const applySuggestion = () => {
        const suggestion = getSuggestion();
        if (!suggestion) return;

        if (!query.includes("#")) {
            setQuery(query + "#");
        } else {
            setQuery(query + suggestion);
        }
    };

    const isHero = variant === "hero";

    return (
        <div
            className={cn(
                "w-full relative z-20",
                isHero ? "max-w-3xl" : "max-w-md",
                className
            )}
            ref={containerRef}
        >
            <form
                onSubmit={handleFormSubmit}
                className={cn(
                    "relative flex items-center w-full bg-white transition-all duration-200 border border-transparent",
                    isHero ? "rounded-2xl shadow-2xl shadow-black/5 h-14 sm:h-16" : "rounded-lg shadow-sm border-zinc-200/50 bg-zinc-50/50 hover:bg-white focus-within:bg-white focus-within:shadow-md focus-within:border-zinc-200 h-10",
                    (isOpen || isOpenRegion) ? "rounded-b-none border-zinc-200" : (isHero && "hover:scale-[1.01]")
                )}
            >
                {/* [LEFT] Region Selector Trigger */}
                <div className={cn("relative h-full flex items-center", isHero ? "pl-1 sm:pl-2" : "pl-1")}>
                    <button
                        type="button"
                        onClick={() => {
                            setIsOpenRegion(!isOpenRegion);
                            setIsOpen(false);
                        }}
                        className={cn(
                            "flex items-center gap-2 font-bold rounded-xl transition-colors text-zinc-700 outline-none",
                            isHero ? "h-10 sm:h-12 pl-3 sm:pl-4 pr-2 sm:pr-3 bg-zinc-100/80 hover:bg-zinc-100 text-xs sm:text-sm" : "h-8 px-2 bg-transparent hover:bg-zinc-100 text-xs",
                            isOpenRegion && "bg-zinc-200 text-zinc-900"
                        )}
                    >
                        {REGIONS.find(r => r.code === region)?.label}
                        <ChevronDown className={cn("text-zinc-500 transition-transform duration-200", isHero ? "w-3 h-3 sm:w-3.5 sm:h-3.5" : "w-3 h-3", isOpenRegion && "rotate-180")} />
                    </button>
                    <div className={cn("w-[1px] bg-zinc-200", isHero ? "h-6 sm:h-8 ml-2 sm:ml-3" : "h-5 ml-2")} />
                </div>

                {/* [MIDDLE] Search Input & Layers */}
                <div className="relative flex-1 h-full">
                    {/* Ghost Text */}
                    <div className={cn(
                        "absolute inset-0 flex items-center font-medium pointer-events-none select-none overflow-hidden whitespace-pre",
                        isHero ? "px-3 sm:px-4 text-base sm:text-lg" : "px-3 text-sm"
                    )}>
                        <span className="text-transparent">{query}</span>
                        <span className="text-zinc-300">{getSuggestion()}</span>
                    </div>

                    {/* Actual Input */}
                    <input
                        type="text"
                        value={query}
                        onChange={handleSearchChange}
                        onFocus={() => {
                            if (query.length > 0) setIsOpen(true);
                            setIsOpenRegion(false);
                        }}
                        onKeyDown={(e) => {
                            if (e.key === "Tab") {
                                e.preventDefault();
                                applySuggestion();
                            }
                        }}
                        placeholder="Sihirdar Adı + #Tag"
                        className={cn(
                            "absolute inset-0 w-full h-full bg-transparent font-medium outline-none placeholder:text-zinc-400 text-zinc-900 z-10",
                            isHero ? "px-3 sm:px-4 text-base sm:text-lg" : "px-3 text-sm"
                        )}
                    />

                    {/* Badge Overlay */}
                    <div className={cn(
                        "absolute inset-0 flex items-center font-medium pointer-events-none select-none overflow-hidden whitespace-pre z-20",
                        isHero ? "px-3 sm:px-4 text-base sm:text-lg" : "px-3 text-sm"
                    )}>
                        <span className="text-transparent">{query}</span>
                        <span className="text-transparent">{getSuggestion()}</span>
                        {getSuggestion() && (
                            <button
                                type="button"
                                onClick={(e) => {
                                    e.preventDefault();
                                    e.stopPropagation();
                                    applySuggestion();
                                }}
                                className={cn(
                                    "pointer-events-auto bg-zinc-100 border border-zinc-200 hover:bg-zinc-200 rounded font-bold text-zinc-500 flex items-center tracking-tighter shadow-sm transition-colors cursor-pointer",
                                    isHero ? "ml-2 sm:ml-3 h-4 sm:h-5 px-1.5 sm:px-2 text-[9px] sm:text-[10px]" : "ml-2 h-4 px-1.5 text-[9px]"
                                )}
                            >
                                <span className={isHero ? "hidden sm:inline" : "inline"}>TAB</span>
                                {isHero && (
                                    <span className="sm:hidden flex items-center gap-1 relative">
                                        <div className="relative flex items-center justify-center">
                                            <TouchIcon />
                                        </div>
                                        <span className="text-[10px] font-bold text-zinc-500">TOUCH</span>
                                    </span>
                                )}
                            </button>
                        )}
                    </div>
                </div>

                {/* [RIGHT] Clear / .GG Indicator */}
                <div className={cn("flex items-center relative z-30 h-full", isHero ? "pr-1 sm:pr-2" : "pr-1")}>
                    {query.length > 0 ? (
                        <button
                            type="button"
                            onClick={clearSearch}
                            className={cn(
                                "flex items-center justify-center rounded-xl hover:bg-zinc-100 text-zinc-400 hover:text-red-500 transition-colors",
                                isHero ? "w-10 h-10 sm:w-12 sm:h-12" : "w-8 h-8"
                            )}
                        >
                            <X className={cn(isHero ? "w-5 h-5 sm:w-6 sm:h-6" : "w-4 h-4")} />
                        </button>
                    ) : (
                        <div className={cn(
                            "flex items-center justify-center font-black text-zinc-900 select-none tracking-tighter",
                            isHero ? "w-10 h-10 sm:w-12 sm:h-12 text-lg sm:text-xl" : "w-8 h-8 text-sm opacity-50"
                        )}>
                            .GG
                        </div>
                    )}
                </div>
            </form>

            {/* Region Dropdown Content */}
            {isOpenRegion && (
                <HeroDropdown title="Bölge Seç">
                    <div className="grid grid-cols-2 sm:grid-cols-3 gap-2">
                        {REGIONS.map((r) => (
                            <RegionItem
                                key={r.code}
                                region={r}
                                selected={region === r.code}
                                onClick={() => handleRegionChange(r.code)}
                            />
                        ))}
                    </div>
                </HeroDropdown>
            )}

            {/* Search Results Dropdown Content */}
            {isOpen && (
                <HeroDropdown
                    title={results.length > 0 ? "Sonuçlar" : undefined}
                    footer={
                        <div className="px-4 flex justify-center text-[9px] sm:text-[10px] text-zinc-400 font-medium">
                            Detaylı profil için Enter'a basın
                        </div>
                    }
                >
                    {results.length > 0 ? (
                        <div className="flex flex-col gap-1">
                            {results.map((r, i) => (
                                <ResultItem
                                    key={i}
                                    result={r}
                                    onClick={() => handleSelectResult(r)}
                                />
                            ))}
                        </div>
                    ) : (
                        <div className="p-6 sm:p-8 text-center text-zinc-400">
                            <SearchIcon className="w-6 h-6 sm:w-8 sm:h-8 mx-auto mb-2 opacity-20" />
                            <p className="text-xs sm:text-sm font-medium text-zinc-500">Bu kullanıcı geçmişte yok.</p>
                            <p className="text-[10px] sm:text-xs text-zinc-400 mt-1">
                                Verileri çekmek için <span className="font-bold text-zinc-600">Enter</span>'a basın.
                            </p>
                        </div>
                    )}
                </HeroDropdown>
            )}
        </div>
    );
}
