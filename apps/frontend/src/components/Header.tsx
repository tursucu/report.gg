"use client";

import { useState } from "react";
import Link from "next/link";
import { Menu, X } from "lucide-react";
import { ReportGGLogo } from "@/components/ReportGGLogo";
import { SearchHero } from "@/components/SearchHero";

export function Header({ initialRegion = "TR1" }: { initialRegion?: string }) {
    const [mobileMenuOpen, setMobileMenuOpen] = useState(false);

    return (
        <>
            <header className="fixed top-0 left-0 right-0 z-50 h-16 bg-white border-b border-zinc-200 flex items-center justify-center px-4 sm:px-6">
                {/* Desktop: Logo - Absolute Left */}
                <Link href="/" className="hidden md:block absolute left-4 sm:left-6 transition-opacity hover:opacity-80">
                    <ReportGGLogo className="w-32 h-auto text-zinc-900" />
                </Link>

                {/* Mobile: Logo - Centered */}
                <Link href="/" className="md:hidden transition-opacity hover:opacity-80">
                    <ReportGGLogo className="w-28 h-auto text-zinc-900" />
                </Link>

                {/* Desktop: Centered Search */}
                <div className="hidden md:block w-full max-w-md">
                    <SearchHero variant="header" initialRegion={initialRegion} />
                </div>

                {/* Mobile: Menu Icon */}
                <button
                    onClick={() => setMobileMenuOpen(true)}
                    className="md:hidden absolute right-4 p-2 text-zinc-700 hover:bg-zinc-100 rounded-lg transition-colors"
                    aria-label="Open menu"
                >
                    <Menu className="w-6 h-6" />
                </button>
            </header>

            {/* Mobile Slide-in Drawer */}
            {mobileMenuOpen && (
                <>
                    {/* Backdrop */}
                    <div
                        className="fixed inset-0 bg-black/50 z-50 md:hidden"
                        onClick={() => setMobileMenuOpen(false)}
                    />

                    {/* Drawer */}
                    <div className="fixed top-0 right-0 bottom-0 w-80 max-w-[85vw] bg-white z-50 md:hidden shadow-2xl flex flex-col transition-transform duration-300 ease-out">
                        {/* Drawer Header */}
                        <div className="h-16 border-b border-zinc-200 flex items-center justify-between px-4">
                            <Link
                                href="/"
                                onClick={() => setMobileMenuOpen(false)}
                                className="transition-opacity hover:opacity-80"
                            >
                                <ReportGGLogo className="w-28 h-auto text-zinc-900" />
                            </Link>
                            <button
                                onClick={() => setMobileMenuOpen(false)}
                                className="p-2 text-zinc-700 hover:bg-zinc-100 rounded-lg transition-colors"
                                aria-label="Close menu"
                            >
                                <X className="w-6 h-6" />
                            </button>
                        </div>

                        {/* Drawer Content */}
                        <div className="p-4 space-y-4">
                            <div className="text-sm font-bold text-zinc-400 uppercase tracking-wide mb-2">
                                Arama
                            </div>
                            <SearchHero variant="header" initialRegion={initialRegion} />
                        </div>
                    </div>
                </>
            )}
        </>
    );
}
