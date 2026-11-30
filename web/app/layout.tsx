import type { Metadata, Viewport } from "next";
import { Inter, JetBrains_Mono } from "next/font/google";
import Link from "next/link";
import { Suspense } from "react";
import { MobileNav } from "@/components/MobileNav";
import { CompareTray } from "@/components/CompareTray";
import { AffiliateClickTracker } from "@/components/AffiliateClickTracker";
import { HeaderSearch } from "@/components/HeaderSearch";
import "./globals.css";

const SITE_URL = process.env.SITE_URL || "https://flashlightratings.com";

const inter = Inter({
  subsets: ["latin"],
  variable: "--font-sans",
  display: "swap"
});

const jetbrains = JetBrains_Mono({
  subsets: ["latin"],
  variable: "--font-mono",
  display: "swap"
});

export const viewport: Viewport = {
  themeColor: "#0d1117",
  width: "device-width",
  initialScale: 1
};

export const metadata: Metadata = {
  metadataBase: new URL(SITE_URL),
  title: {
    default: "Best Flashlights 2026 — Data-Driven Rankings & Reviews | FlashlightRatings",
    template: "%s | FlashlightRatings"
  },
  description:
    "Compare 100+ flashlights ranked by algorithm across tactical, EDC, camping & more. Real specs, independent scoring, and live Amazon pricing. Find the perfect flashlight in minutes.",
  keywords: [
    "best flashlights 2026",
    "flashlight rankings",
    "flashlight reviews",
    "tactical flashlight",
    "EDC flashlight",
    "flashlight comparison",
    "brightest flashlight",
    "best tactical flashlight",
    "best EDC flashlight",
    "flashlight buying guide",
    "SureFire",
    "Streamlight",
    "Fenix",
    "Olight"
  ],
  alternates: {
    canonical: SITE_URL
  },
  openGraph: {
    type: "website",
    locale: "en_US",
    siteName: "FlashlightRatings",
    url: SITE_URL,
    title: "Best Flashlights 2026 — Data-Driven Rankings & Reviews",
    description:
      "Compare 100+ flashlights ranked by algorithm across tactical, EDC, camping & more. Real specs, independent scoring, and live Amazon pricing.",
    images: [{ url: `${SITE_URL}/og-default.jpg`, width: 1200, height: 630, alt: "FlashlightRatings — Data-Driven Flashlight Rankings & Reviews", type: "image/jpeg" }]
  },
  twitter: {
    card: "summary_large_image",
    title: "Best Flashlights 2026 — FlashlightRatings",
    description: "Data-driven flashlight rankings & reviews. Compare specs, scores, and prices.",
    images: [{ url: `${SITE_URL}/og-default.jpg`, type: "image/jpeg" }]
  },
  robots: {
    index: true,
    follow: true,
    "max-image-preview": "large",
    "max-snippet": -1,
    "max-video-preview": -1
  },
  // Only emit the verification meta when the token is actually set, so we
  // don't ship an empty <meta name="google-site-verification" content="">.
  ...(process.env.GOOGLE_SITE_VERIFICATION
    ? { verification: { google: process.env.GOOGLE_SITE_VERIFICATION } }
    : {})
};

export default function RootLayout({
  children
}: Readonly<{ children: React.ReactNode }>) {
  return (
    <html lang="en" className={`${inter.variable} ${jetbrains.variable}`}>
      <head>
        <script async src="https://www.googletagmanager.com/gtag/js?id=G-6CEJBH6NQL" />
        <script
          dangerouslySetInnerHTML={{
            __html: `window.dataLayer=window.dataLayer||[];function gtag(){dataLayer.push(arguments);}gtag('js',new Date());gtag('config','G-6CEJBH6NQL');`
          }}
        />
        <script
          type="application/ld+json"
          dangerouslySetInnerHTML={{
            __html: JSON.stringify({
              "@context": "https://schema.org",
              "@type": "WebSite",
              name: "FlashlightRatings",
              url: SITE_URL,
              description: "Data-driven flashlight rankings, reviews, and buying guides.",
              potentialAction: {
                "@type": "SearchAction",
                target: `${SITE_URL}/flashlights?q={search_term_string}`,
                "query-input": "required name=search_term_string"
              }
            })
          }}
        />
        <script
          type="application/ld+json"
          dangerouslySetInnerHTML={{
            __html: JSON.stringify({
              "@context": "https://schema.org",
              "@type": "Organization",
              name: "FlashlightRatings",
              url: SITE_URL,
              logo: `${SITE_URL}/icon.svg`
            })
          }}
        />
      </head>
      <body>
        <header className="site-header">
          <div className="container">
            <Link href="/" className="brand">
              <span className="brand-icon">◉</span>
              FLASHLIGHT RATINGS
            </Link>
            <Suspense fallback={<div className="header-search header-search-fallback" aria-hidden />}>
              <HeaderSearch />
            </Suspense>
            <nav className="nav" id="main-nav">
              <Link href="/flashlights">Flashlights</Link>
              <Link href="/reviews">Reviews</Link>
              <Link href="/brands">Brands</Link>
              <Link href="/compare">Compare</Link>
              <Link href="/find-yours">Find Yours</Link>
              <Link href="/guides">Guides</Link>
            </nav>
            <MobileNav />
          </div>
        </header>

        <main className="main container">{children}</main>

        <AffiliateClickTracker />
        <CompareTray />

        <footer className="site-footer">
          <div className="container">
            <div className="footer-grid">
              <div>
                <p className="footer-brand">◉ FLASHLIGHT RATINGS</p>
                <p className="muted" style={{ fontSize: "0.88rem", maxWidth: 340 }}>
                  Data-driven flashlight rankings powered by verified specs,
                  algorithmic scoring, and real-time Amazon pricing.
                </p>
              </div>
              <div className="footer-section">
                <h4>Explore</h4>
                <Link href="/flashlights">All Flashlights</Link>
                <Link href="/reviews">Breakdowns</Link>
                <Link href="/brands">Brands</Link>
                <Link href="/compare">Compare & Rankings</Link>
                <Link href="/find-yours">Find Yours</Link>
              </div>
              <div className="footer-section">
                <h4>Categories</h4>
                <Link href="/best-flashlights/tactical">Tactical</Link>
                <Link href="/best-flashlights/edc">EDC</Link>
                <Link href="/best-flashlights/camping">Camping</Link>
                <Link href="/best-flashlights/value">Best Value</Link>
              </div>
              <div className="footer-section">
                <h4>Resources</h4>
                <Link href="/guides">Buying Guides</Link>
                <Link href="/guides/how-we-score">How We Score</Link>
                <Link href="/guides/battery-guide">Battery Guide</Link>
              </div>
            </div>
            <div className="footer-bottom">
              <p>
                As an Amazon Associate we earn from qualifying purchases. Prices
                and availability are subject to change.
              </p>
              <p>&copy; {new Date().getFullYear()} FlashlightRatings</p>
            </div>
          </div>
        </footer>
      </body>
    </html>
  );
}
