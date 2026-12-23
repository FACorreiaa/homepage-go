package handler

import (
	"net/http"

	"myapp/internal/model"
	"myapp/ui/pages"
)

var trustItems = []model.TrustItem{
	{Icon: "GL", Value: "4+", Label: "Countries"},
	{Icon: "PR", Value: "15+", Label: "Projects Delivered"},
	{Icon: "YR", Value: "10+", Label: "Years Experience"},
	{Icon: "TK", Value: "10+", Label: "Technologies"},
}

// Proof slots (Metrics, Testimonial, ScreenshotAsset) are intentionally empty
// until real data exists — never fabricate numbers, quotes, or screenshots.
// Populate like:
//
//	Metrics: []model.ProjectMetric{{Value: "38ms", Label: "p95 API latency"}},
//
// Featured is the hosted-work gallery. Flip Featured to true when a product
// should sit in that first section (live public products first).
var allProjects = []model.ProjectItem{
	{
		Slug:         "norviq",
		Title:        "Norviq",
		RoleTag:      "Independent",
		Description:  "A private financial command center for holdings, research, targets, and spending — available on the web and as a native iPhone app.",
		Outcome:      "I own and maintain the full stack in production: SwiftUI, Go, PostgreSQL, and Redis on Hetzner, secured with MFA, passkeys, and Face ID.",
		Tags:         []string{"Go", "SwiftUI", "Web", "PostgreSQL", "Redis", "Hetzner VPS"},
		Category:     "Full Stack / Web & iOS",
		DisplayGroup: "Web & iOS products",
		GithubLink:   "Private",
		LiveLink:     "https://norviq.org",
		AppStoreLink: "https://apps.apple.com/pt/app/norviq/id6765849578?l=en-GB",
		HasLiveLink:  true,
		Featured:     true,
		Icon:         "NV",
		LogoAsset:    "/assets/static/projects/norviq-icon-v2.webp",
		Status:       "Live · App Store",
		Tagline:      "Private financial command center, web + iPhone",
		Highlights: []string{
			"Holdings, watchlists, allocation with live pricing",
			"Thesis, risks, and base/bear/bull target scenarios",
			"Passkeys, MFA, Face ID; export and in-app deletion",
		},
		Demo: model.ProjectDemo{
			Video:   "static/promo/norviq-demo.mp4",
			Poster:  "static/promo/norviq-demo-poster.webp",
			Caption: "Value a stock, catch its earnings, see winners against losers, and budget with a partner — on iPhone and the web.",
		},
		Connector: model.ProjectConnector{
			Name:     "Norviq",
			MCPURL:   "https://mcp.norviq.org/mcp",
			GuideURL: "https://norviq.org/mcp",
		},
		GalleryLabel:   "iPhone screenshots",
		GalleryCaption: "The daily read: what moved, why, and what to do about it — next to the spending that funds it.",
		Gallery: []model.GalleryShot{
			{Src: "/assets/static/projects/norviq/home.webp", Alt: "Norviq home: today's portfolio move with the reasons behind it"},
			{Src: "/assets/static/projects/norviq/portfolio.webp", Alt: "Portfolio holdings with live prices and day change"},
			{Src: "/assets/static/projects/norviq/bear_bull.webp", Alt: "Base, bear, and bull target scenarios for a position"},
			{Src: "/assets/static/projects/norviq/technical_analysis.webp", Alt: "Technical analysis and fundamentals for a single stock"},
			{Src: "/assets/static/projects/norviq/expenses.webp", Alt: "Expenses and budget pillars for the month"},
			{Src: "/assets/static/projects/norviq/reports.webp", Alt: "Monthly report comparing spending, saving, and investing"},
		},
	},
	{
		Slug:         "rumosol",
		Title:        "Rumosol",
		RoleTag:      "Independent",
		Description:  "One coach with one memory: goals, training, meals, sleep, and check-ins, available on the web, in Telegram, and inside any tool that speaks MCP.",
		Outcome:      "Live at rumosol.com. Advice is fitted to the life it has been logging, not to the last ten messages.",
		Tags:         []string{"Go", "templ", "PostgreSQL", "MCP", "Telegram"},
		Category:     "Full Stack / AI Coach",
		DisplayGroup: "Web products",
		GithubLink:   "Private",
		LiveLink:     "https://rumosol.com",
		HasLiveLink:  true,
		Featured:     true,
		Icon:         "RS",
		LogoAsset:    "/assets/static/projects/rumosol-icon.webp",
		Status:       "Live",
		Tagline:      "AI operating system for personal growth",
		Highlights: []string{
			"Persistent memory across goals, training, meals, and sleep",
			"Same coach on web, Telegram, and MCP",
			"BYOK for OpenAI, Anthropic, Gemini, and xAI",
		},
		Connector: model.ProjectConnector{
			Name: "Rumosol",
			// Still the pre-rename host: it is the endpoint the product itself hands out.
			MCPURL:   "https://kheprios.com/mcp",
			GuideURL: "https://rumosol.com/connect",
		},
		GalleryLabel:   "Product screens",
		GalleryCaption: "One memory across coaching, training, and goals.",
		Gallery: []model.GalleryShot{
			{Src: "/assets/static/projects/rumosol/landing.webp", Alt: "Rumosol landing: one coach with one memory across web, Telegram, and MCP"},
			{Src: "/assets/static/projects/rumosol/training.webp", Alt: "Rumosol training demo: a plan read as anatomy, not a list of names"},
			{Src: "/assets/static/projects/rumosol/features.webp", Alt: "Rumosol features: persistent memory, context-aware coaching, and tools"},
			{Src: "/assets/static/projects/rumosol/everywhere.webp", Alt: "Rumosol across surfaces: web, Telegram, and MCP sharing one thread"},
		},
	},
	{
		Slug:         "lugarly",
		Title:        "Lugarly",
		RoleTag:      "Independent",
		Description:  "Describe a city and a mood. Lugarly streams back an itinerary of real places you can edit, save, compare, and open again when you are standing there.",
		Outcome:      "Live at lugarly.com. The plan persists outside the chat, with weather, hours, and a two-city compare for weekend decisions.",
		Tags:         []string{"Go", "Connect RPC", "SolidStart", "PostgreSQL", "PostGIS"},
		Category:     "Full Stack / Travel",
		DisplayGroup: "Web products",
		GithubLink:   "Private",
		LiveLink:     "https://lugarly.com",
		HasLiveLink:  true,
		Featured:     true,
		Icon:         "LG",
		LogoAsset:    "/assets/static/projects/lugarly-icon.webp",
		Status:       "Live",
		Tagline:      "A travel planner that produces a trip you can keep",
		Highlights: []string{
			"Streamed itineraries of real places, mapped and editable",
			"Two-city compare with weather, logistics, and feasibility",
			"Remote MCP so Claude can build trips you actually keep",
		},
		Connector: model.ProjectConnector{
			Name: "Lugarly",
			// Still the pre-rename host: it is the endpoint the product itself hands out.
			MCPURL:   "https://api.lociai.fyi/mcp",
			GuideURL: "https://lugarly.com/mcp",
		},
		GalleryLabel:   "Product screens",
		GalleryCaption: "A vibe in, a route of real places out.",
		Gallery: []model.GalleryShot{
			{Src: "/assets/static/projects/lugarly/landing.webp", Alt: "Lugarly landing: plan a trip in one sentence, then walk it stop by stop"},
			{Src: "/assets/static/projects/lugarly/compare.webp", Alt: "Lugarly compare: two candidate cities side by side"},
			{Src: "/assets/static/projects/lugarly/features.webp", Alt: "Lugarly features: itineraries, maps, and trip kit export"},
			{Src: "/assets/static/projects/lugarly/mcp.webp", Alt: "Lugarly MCP: a travel planner your AI assistant can actually use"},
		},
	},
	{
		Slug:         "luminavault",
		Title:        "LuminaVault",
		RoleTag:      "Independent",
		Description:  "A private second brain on the web and iPhone for people who want to own their memory: organized Spaces plus Hermes, an AI agent that reasons only over what you've saved.",
		Outcome:      "Live at app.luminavault.fyi and on TestFlight — capture becomes structured, searchable memory, and every AI answer is grounded in your own vault, self-hostable end to end.",
		Tags:         []string{"SwiftUI", "Web", "Hermes Agent", "Spaces", "AI Memory"},
		Category:     "Web & iOS / AI Memory",
		DisplayGroup: "Web & iOS products",
		GithubLink:   "Private",
		LiveLink:     "https://app.luminavault.fyi",
		AppStoreLink: "https://testflight.apple.com/join/s1qKaww4",
		HasLiveLink:  true,
		Featured:     true,
		Icon:         "LV",
		LogoAsset:    "/assets/static/projects/luminavault-icon-v2.webp",
		Status:       "Live · TestFlight",
		Tagline:      "Self-hosted second brain, web + iPhone",
		Highlights: []string{
			"Screenshots, photos, Maps, HealthKit saved as Markdown",
			"kb-compile builds a pgvector-searchable knowledge base",
			"Docker self-host, per-tenant vault, BYO LLM key",
		},
		Demo: model.ProjectDemo{
			Video:   "static/promo/luminavault-demo.mp4",
			Poster:  "static/promo/luminavault-demo-poster.webp",
			Caption: "Capture anything in one tap, ask across what you saved, and watch it link up into a map of how you think.",
		},
		Connector: model.ProjectConnector{
			Name:     "LuminaVault",
			MCPURL:   "https://api.luminavault.fyi/v1/mcp",
			GuideURL: "https://app.luminavault.fyi/connect",
		},
	},
	{
		Slug:            "aaru",
		Title:           "Aaru Media Manager",
		RoleTag:         "Independent",
		Description:     "A private-first library for the movies, shows, anime and books you care about. Track what you want, what you are in the middle of and what you have finished, and bring the history you already keep on Trakt, IMDb, Letterboxd or Goodreads.",
		Outcome:         "Live at aaruapp.com and on the App Store for iPhone and Mac. Web and Apple apps share one Go API; the library is private by default, and imports keep working when an upstream catalog goes down.",
		Tags:            []string{"SwiftUI", "Go", "PostgreSQL", "TanStack Start", "Cloudflare Workers"},
		Category:        "Web & iOS / Media Library",
		DisplayGroup:    "Web & iOS products",
		GithubLink:      "Private",
		LiveLink:        "https://aaruapp.com",
		AppStoreLink:    "https://apps.apple.com/pt/app/aaru-media-manager/id6821299076?l=en-GB",
		MacAppStoreLink: "https://apps.apple.com/pt/app/aaru-media-manager/id6821299076?l=en-GB&platform=mac",
		HasLiveLink:     true,
		Featured:        true,
		Icon:            "AA",
		LogoAsset:       "/assets/static/projects/aaru-icon-v2.webp",
		Status:          "Live · App Store (iPhone + Mac)",
		Tagline:         "One private shelf for everything you watch and read",
		Highlights: []string{
			"Films, shows, anime and books with episode-level progress",
			"One-way imports from Trakt, IMDb, Letterboxd and Goodreads",
			"Private by default: no feed, no followers, your library alone",
		},
		Demo: model.ProjectDemo{
			Video:   "static/promo/aaru-demo.mp4",
			Poster:  "static/promo/aaru-demo-poster.webp",
			Caption: "Bring your history in, see what matched before anything is added, and undo the whole import if you change your mind.",
		},
		Connector: model.ProjectConnector{
			Name:     "Aaru",
			MCPURL:   "https://api.aaruapp.com/v1/mcp",
			GuideURL: "https://aaruapp.com/mcp",
		},
	},
	{
		Slug:         "scanitnow",
		Title:        "ScanItNow",
		RoleTag:      "Independent",
		Description:  "Scan each product as you shop and watch a running total against the limit you set for the trip. Prices are remembered per store, and everything works offline in the aisle.",
		Outcome:      "Built local-first in SwiftUI and SwiftData: no account, no tracking, and a total that never waits for signal.",
		Tags:         []string{"SwiftUI", "SwiftData", "VisionKit", "Swift Charts", "StoreKit 2"},
		Category:     "iOS App",
		DisplayGroup: "iOS products",
		GithubLink:   "Private",
		HasLiveLink:  false,
		Featured:     true,
		Icon:         "SN",
		LogoAsset:    "/assets/static/projects/scanitnow-icon-v2.webp",
		Status:       "Coming to the App Store",
		Tagline:      "Know your shopping total before the till",
		Highlights: []string{
			"Barcode scanning with a live total and limit bar",
			"Remembers each product's price per store",
			"Works fully offline, no account needed",
		},
		GalleryLabel:   "iPhone app",
		GalleryCaption: "A live total while you shop, and where the money went afterwards.",
		Gallery: []model.GalleryShot{
			{Src: "/assets/static/projects/scanitnow/store-01.webp", Alt: "ScanItNow trip at Lidl: 21 items, €48,82 against a €60,00 limit, €11,18 left"},
			{Src: "/assets/static/projects/scanitnow/store-02.webp", Alt: "ScanItNow insights: spend this month and week, average trip, trips under the limit, spend by store and category"},
			{Src: "/assets/static/projects/scanitnow/store-03.webp", Alt: "Prices that went up at Lidl, the regular basket's change over 90 days, and where things bought often cost less"},
			{Src: "/assets/static/projects/scanitnow/store-04.webp", Alt: "Adding a scanned product with the price remembered from the last visit to the same store"},
			{Src: "/assets/static/projects/scanitnow/store-05.webp", Alt: "ScanItNow start screen with the ScanBot mascot: ready to shop, offline and with no account"},
		},
	},
	{
		Slug:         "postitheka",
		Title:        "Postitheka",
		RoleTag:      "Independent",
		Description:  "Write a post once, with text, photos or video, choose where it goes, and Postitheka publishes it to each destination, with the outcome shown per platform.",
		Outcome:      "Live at postitheka.facorreia.com, with an iPhone app in TestFlight testing. Discord publishes today; the other platforms are built and wait on each platform's developer access.",
		Tags:         []string{"Go", "River", "PostgreSQL", "React", "SwiftUI", "Cloudflare R2"},
		Category:     "Web & iOS / Cross-posting",
		DisplayGroup: "Web & iOS products",
		GithubLink:   "Private",
		LiveLink:     "https://postitheka.facorreia.com",
		HasLiveLink:  true,
		Icon:         "PT",
		LogoAsset:    "/assets/static/projects/postitheka-icon.webp",
		Status:       "Live · Web",
		Tagline:      "Write once, post to many platforms",
		Highlights: []string{
			"Every destination's limits checked before the post is accepted",
			"Each platform succeeds, retries or fails on its own",
			"Official APIs only; never posts the same thing twice",
		},
		Connector: model.ProjectConnector{
			Name:     "Postitheka",
			MCPURL:   "https://postitheka.facorreia.com/v1/mcp",
			GuideURL: "https://postitheka.facorreia.com/connect/",
		},
	},
	{
		Slug:         "aegis-terra",
		Title:        "Aegis Terra",
		RoleTag:      "Independent",
		Description:  "A live map of what is happening on Earth right now: earthquakes, wildfires, floods, storms, volcanoes and official weather warnings, gathered from agencies such as USGS, NOAA, GDACS, NASA and MeteoAlarm into one view.",
		Outcome:      "Live at aegis.facorreia.com. The iPhone and Mac app is in development, and one Go backend feeds both.",
		Tags:         []string{"Go", "PostGIS", "River", "React", "MapLibre", "SwiftUI"},
		Category:     "Web + iOS + macOS / Hazard map",
		DisplayGroup: "Web & iOS products",
		GithubLink:   "Private",
		LiveLink:     "https://aegis.facorreia.com",
		HasLiveLink:  true,
		Featured:     true,
		Icon:         "AT",
		LogoAsset:    "/assets/static/projects/aegis-terra-icon.webp",
		Status:       "Live · Web",
		Tagline:      "What is happening on Earth right now, and where",
		Highlights: []string{
			"Earthquakes to volcanoes, many sources in one live map",
			"The source's own severity shown next to the derived one",
			"Every record says where it came from and how fresh it is",
		},
	},
	{
		// "Tattoo Platform" is the working name; the product name and domain
		// are not decided yet. Change Title here when they are.
		Slug:         "tattoo-platform",
		Title:        "Tattoo Platform",
		RoleTag:      "Independent",
		Description:  "Studio software for tattoo artists: one place for clients, VIP tiers, campaigns and guest artists, where today the work is split across Instagram, WhatsApp and a calendar. Each studio is its own space, kept apart by the database itself.",
		Outcome:      "The foundation, the client CRM, VIP ranking, campaigns and guest artists are built and tested. AI intake, the agenda, the portfolio and a design shop come next, ahead of a pilot with a studio in Portugal.",
		Tags:         []string{"Go", "PostgreSQL RLS", "River", "React", "TanStack Router", "OpenAPI"},
		Category:     "Web / Multi-tenant SaaS",
		DisplayGroup: "Web products",
		GithubLink:   "Private",
		HasLiveLink:  false,
		Featured:     true,
		Icon:         "TP",
		Status:       "In development",
		Tagline:      "Clients, VIP tiers and campaigns for tattoo studios",
		Highlights: []string{
			"VIP score from real visits, with Bronze to Black tiers",
			"Campaigns by email or a WhatsApp send queue, consent first",
			"Each studio isolated by Postgres row-level security",
		},
	},
	{
		Slug:         "the-last-light",
		Title:        "The Last Light",
		RoleTag:      "Independent",
		Description:  "A chapter-based action RPG and platformer, set in a dying world where three civilizations fight over why the light is failing. Built in Godot for iPhone, Mac, Windows and Steam.",
		Outcome:      "All four chapters can be played from start to finish. The art is being painted now, chapter by chapter, and sound comes next.",
		Tags:         []string{"Godot 4", "GDScript", "Game design", "iOS", "macOS", "Windows"},
		Category:     "Game / Action RPG",
		DisplayGroup: "Games",
		GithubLink:   "Private",
		HasLiveLink:  false,
		Featured:     true,
		Icon:         "LL",
		LogoAsset:    "/assets/static/projects/the-last-light-icon.webp",
		Status:       "In development",
		Tagline:      "A 2D action RPG about a world losing its light",
		Highlights: []string{
			"Four chapters, seven playable leads",
			"Deterministic simulation at a fixed 60 steps a second",
			"Replays checked frame by frame against the first version",
		},
	},
	{
		Slug:         "goknox",
		Title:        "goknox",
		RoleTag:      "Independent",
		Description:  "A command-line tool that writes a whole Go web app laid out like Laravel, then gets out of the way. The generated code is plain Go that imports Echo, pgx, River and templ directly, with no framework underneath and nothing to upgrade later.",
		Outcome:      "All four planned phases are done: two UIs, optional server-side rendering and PWA, and a deploy guide that works for any host. CI generates four apps on every push and tests, serves and builds each one.",
		Tags:         []string{"Go", "Echo", "pgx", "River", "templ", "React", "Inertia"},
		Category:     "Developer tool / Go CLI",
		DisplayGroup: "Developer tools",
		GithubLink:   "https://github.com/FACorreiaa/go-knox",
		HasLiveLink:  false,
		Icon:         "GK",
		Status:       "Open source",
		Tagline:      "Writes a whole Go web app, then gets out of the way",
		Highlights: []string{
			"Laravel's layout in plain Go you own",
			"templ with htmx, or React through Inertia",
			"Auth, jobs, workflows, live updates and tests included",
		},
	},
	{Slug: "go-utils", Title: "go-utils", RoleTag: "Independent", Description: "A small library of generic Go helpers: retry backoff, ISO 8601 durations, pointers, slices, strings and validation.", Outcome: "Shared by this site and by the Rumosol and Lugarly backends, so each helper is written and tested once.", Tags: []string{"Go", "Generics", "Library"}, Category: "Developer tool / Go library", DisplayGroup: "Developer tools", GithubLink: "https://github.com/FACorreiaa/go-utils", HasLiveLink: false, Icon: "GU", Status: "Public library"},
	{
		Slug:         "seshat",
		Title:        "Seshat",
		RoleTag:      "Independent",
		Description:  "Short Swift and SwiftUI lessons, each with an exercise you write, run and have checked in the browser. No Xcode and nothing to install.",
		Outcome:      "The lessons, the exercise checker and accounts are built. It is not deployed yet.",
		Tags:         []string{"Go", "templ", "htmx", "Swift", "WebAssembly", "PostgreSQL"},
		Category:     "Web / Learning",
		DisplayGroup: "Web products",
		GithubLink:   "Private",
		HasLiveLink:  false,
		Icon:         "SH",
		Status:       "Built, not deployed",
		Tagline:      "Learn Swift by writing it in the browser",
	},
	{
		Slug:         "skyvisor",
		Title:        "Skyvisor",
		RoleTag:      "Independent",
		Description:  "A flight tracker with a live map, airport boards, saved flights and alerts, where one Go API serves the web app, the mobile clients and AI assistants.",
		Outcome:      "Built but never launched. Development is paused, and its live flights idea now lives in Aegis Terra.",
		Tags:         []string{"Go", "templ", "htmx", "MapLibre", "SwiftUI", "MCP"},
		Category:     "Web & iOS / Aviation",
		DisplayGroup: "Web & iOS products",
		GithubLink:   "Private",
		HasLiveLink:  false,
		Icon:         "SV",
		Status:       "Paused",
		Tagline:      "Flights, airports and alerts on one live map",
	},
	{Slug: "hermesvault-backend", Title: "HermesVault Backend", RoleTag: "Independent", Description: "The API behind LuminaVault: a Go service that stores each person's vault, searches it by meaning with pgvector, and works with the Hermes agent, whose kb-compile job turns raw Markdown into a linked wiki.", Outcome: "Runs in production on Kubernetes. It began in Swift and was moved to Go one module at a time, with no change for the apps that use it.", Tags: []string{"Go", "Echo", "PostgreSQL", "pgvector", "Docker"}, Category: "Backend API", DisplayGroup: "Backend systems", GithubLink: "Private", HasLiveLink: false, Icon: "HB", LogoAsset: "/assets/static/projects/hermesvault-icon.webp", Status: "Live, internal", Tagline: "The Go API behind LuminaVault", Highlights: []string{"kb-compile job: raw Markdown into a linked wiki", "pgvector semantic search, per-tenant vaults, JWT auth", "Moved from Swift to Go module by module, while live"}},
	{Slug: "feeds", Title: "feeds", RoleTag: "Independent", Description: "The news feed service my products share. It polls each RSS, Atom or JSON Feed source once on behalf of all of them, and serves headlines, sources and links, never article text.", Outcome: "Runs in production behind Norviq, LuminaVault, Rumosol and Lugarly, with no API keys and no outside vendor.", Tags: []string{"Go", "RSS", "JSON Feed", "Kubernetes"}, Category: "Backend service", DisplayGroup: "Private infrastructure", GithubLink: "https://github.com/FACorreiaa/FCFeeds", HasLiveLink: false, Icon: "FD", Status: "Live, internal"},
	{Slug: "hermes", Title: "Hermes", RoleTag: "Independent", Description: "A private gateway and automation hub hosted on a VPS, acting as a central coordinator for AI models, webhooks, and personal services.", Outcome: "Personal infra gateway for model routing, webhooks, and small automations.", Tags: []string{"Docker", "VPS", "Gateway", "Swift", "API"}, Category: "Backend API", DisplayGroup: "Private infrastructure", GithubLink: "Private", HasLiveLink: false, Icon: "HM", Status: "Private infra"},
	{Slug: "hermesvault-client", Title: "HermesVault Client", RoleTag: "Independent", Description: "Native iOS app with Vision-based OCR, native capture of photos, notes, and HealthKit data.", Outcome: "Capture client for photos, notes, OCR, and personal data ingestion.", Tags: []string{"SwiftUI", "SwiftData", "Vision OCR", "AVFoundation"}, Category: "iOS App", DisplayGroup: "iOS products", GithubLink: "Private", HasLiveLink: false, Icon: "HC", Status: "In development"},
	{Slug: "hermes-integrations", Title: "Hermes Integrations", RoleTag: "Independent", Description: "Messaging integrations for Hermes: Discord, Slack, and Telegram bots for remote commands and instant knowledge capture.", Outcome: "Chat-based capture and command surfaces for personal services.", Tags: []string{"Swift", "Discord API", "Slack API", "Telegram Bot API", "Webhooks"}, Category: "Integrations / Services", DisplayGroup: "Private infrastructure", GithubLink: "Private", HasLiveLink: false, Icon: "HI", Status: "Private infra", ScreenshotAsset: "/assets/static/projects/hermes-integrations-logs.webp", ScreenshotAlt: "Hermes agent log stream showing cron scheduler jobs delivering to Telegram and plugin discovery registering 54 providers"},
	{Slug: "fandemic", Title: "Fandemic", RoleTag: "Client Work", Description: "Client delivery for a real-time community platform: I built the Go backend — auth, membership, and live group chat over WebSockets — plus client-side product work.", Outcome: "Shipped with an OpenAPI spec so client teams integrated quickly; JWT-secured sessions and PostgreSQL persistence delivered on schedule.", Tags: []string{"Go", "REST API", "WebSocket", "JWT", "PostgreSQL"}, Category: "Backend / Client Work", DisplayGroup: "Client delivery", GithubLink: "Private", HasLiveLink: false, Featured: true, Icon: "FN", LogoAsset: "/assets/static/projects/fandemic-icon.webp", Status: "Delivered", Tagline: "Go backend for a real-time community platform", Highlights: []string{"Group chat over WebSockets with presence", "JWT auth, scoped permissions, hardened endpoints", "OpenAPI spec for fast client integration"}},
	{Slug: "pamozi-crm", Title: "Pamozi CRM", RoleTag: "Client Work", Description: "Platform for managing data, users and stock for an NGO providing used glasses to communities in need.", Outcome: "Operational CRM for inventory, users, and field data.", Tags: []string{"Go", "Server Side Rendering", "Templ", "HTMX", "PostgreSQL"}, Category: "Backend API", DisplayGroup: "Client delivery", GithubLink: "https://github.com/FACorreiaa/glasses-management-platform", LiveLink: "https://pamozi.de", HasLiveLink: true, Icon: "PC", Status: "Live"},
	{Slug: "ios-ecommerce", Title: "iOS E-Commerce App", RoleTag: "Client Work", Description: "Native iOS e-commerce application with Apple Pay integration and smooth animations.", Outcome: "Native storefront flow with payments and polished mobile interactions.", Tags: []string{"Swift", "SwiftUI", "CoreData", "Combine"}, Category: "iOS App", DisplayGroup: "Client delivery", GithubLink: "https://github.com/FACorreiaa", HasLiveLink: false, Icon: "IE", Status: "Delivered"},
	{Slug: "android-fitness-tracker", Title: "Android Fitness Tracker", RoleTag: "Client Work", Description: "Native Android fitness tracking app integrating health APIs, built with Kotlin and Jetpack Compose.", Outcome: "Mobile fitness tracker with native health integrations.", Tags: []string{"Kotlin", "Jetpack Compose", "Android SDK"}, Category: "Android App", DisplayGroup: "Client delivery", GithubLink: "https://github.com/FACorreiaa", HasLiveLink: false, Icon: "AF", Status: "Delivered"},
	{Slug: "web-dashboard-mvp", Title: "Web Dashboard MVP", RoleTag: "Client Work", Description: "Responsive, high-performance web dashboard with real-time analytics for enterprise business needs.", Outcome: "Fast analytics MVP for internal business workflows.", Tags: []string{"React", "TypeScript", "Tailwind CSS"}, Category: "Web App", DisplayGroup: "Client delivery", GithubLink: "https://github.com/FACorreiaa", LiveLink: "https://facorreia.com", HasLiveLink: true, Icon: "WD", Status: "Live"},
	{Slug: "financial-services-platform", Title: "Financial Services Platform", RoleTag: "Client Work", Description: "Modular web services for finance sector with Go, Postgres, MSSQL, and GraphQL.", Outcome: "Service modules for financial data processing and delivery.", Tags: []string{"Go", "GraphQL", "Postgres", "MSSQL"}, Category: "Backend", DisplayGroup: "Client delivery", GithubLink: "https://github.com/FACorreiaa", HasLiveLink: false, Icon: "FS", Status: "Delivered"},
	{Slug: "network-tracking-app", Title: "Network Tracking App", RoleTag: "Client Work", Description: "Web version of mobile network tracking application using React and Rust with real-time telemetry.", Outcome: "Telemetry-heavy web interface connected to mobile network data.", Tags: []string{"React", "Rust", "gRPC", "OTLP"}, Category: "Full Stack", DisplayGroup: "Client delivery", GithubLink: "https://github.com/FACorreiaa", HasLiveLink: false, Icon: "NT", Status: "Delivered"},
	{Slug: "social-learning-platform", Title: "Social Learning Platform", RoleTag: "Client Work", Description: "Cross-platform mobile and web app with React Native and TypeScript, full backoffice configuration.", Outcome: "Cross-platform learning product with configurable backoffice workflows.", Tags: []string{"React Native", "TypeScript", "Go"}, Category: "Mobile", DisplayGroup: "Client delivery", GithubLink: "https://github.com/FACorreiaa", HasLiveLink: false, Icon: "SL", Status: "Delivered"},
}

func projectBySlug(slug string) (model.ProjectItem, bool) {
	for _, p := range allProjects {
		if p.Slug == slug {
			return p, true
		}
	}
	return model.ProjectItem{}, false
}

func detailFor(p model.ProjectItem) model.ProjectDetailData {
	switch p.Slug {
	case "norviq":
		return model.ProjectDetailData{
			Project:  p,
			Tagline:  "A private financial command center for portfolios, research, targets, and spending — synced across web and iPhone.",
			LongDesc: []string{"Norviq gives active investors one calm workspace for holdings, watchlists, due diligence, target scenarios, expenses, and reports.", "It is available in the browser and as a native SwiftUI app, with secure account access, passkeys, MFA, Face ID, exports, and account deletion built in."},
			Features: []model.DetailFeature{
				{Title: "Portfolio clarity", Body: "Track holdings, watchlists, performance, and allocation with current pricing."},
				{Title: "Research and targets", Body: "Capture thesis, risks, and catalysts, then model base, bear, and bull scenarios."},
				{Title: "Private by design", Body: "Passkeys, MFA, Face ID, private notes, data export, and in-app account deletion."},
			},
			TechStack: []string{"SwiftUI", "Swift Charts", "Go", "PostgreSQL", "Redis", "Docker", "RevenueCat"},
			SocialLinks: []model.DetailLink{
				{Label: "Instagram", URL: "https://instagram.com/norviqplan"},
				{Label: "X (Twitter)", URL: "https://x.com/NorviqPlanner"},
				{Label: "Discord", URL: "https://discord.gg/3QVkas3rH"},
			},
			BackendNote: "Powered by api.norviq.org",
		}
	case "scanitnow":
		return model.ProjectDetailData{
			Project: p,
			Tagline: "A shopping companion for iPhone: scan as you go and know your total before the till.",
			LongDesc: []string{
				"ScanItNow turns every product you scan into a running total, measured against a limit you set for the trip. The bar turns amber as you get close and red when you go over, so the surprise happens in the aisle, not at the checkout.",
				"It is built local-first: trips, prices and stores live only on the phone, it works with no signal, and it needs no account. Product names and photos come from Open Food Facts, and a price you confirmed once fills itself in the next time you shop there.",
			},
			Features: []model.DetailFeature{
				{Title: "Live total and limit", Body: "Every scan updates the total and the limit bar, with a haptic as you cross 80% and 100%."},
				{Title: "Prices that remember", Body: "A product bought at this store before is two taps: scan, add. Price history shows what got dearer."},
				{Title: "Spending insights", Body: "Spend by store and category, prices that went up, and where the things you buy often cost less."},
			},
			TechStack:   []string{"SwiftUI", "SwiftData", "VisionKit", "Swift Charts", "StoreKit 2", "Open Food Facts", "fastlane", "GitHub Actions"},
			BannerAsset: "/assets/static/projects/scanitnow/banner.avif",
		}
	case "rumosol":
		return model.ProjectDetailData{
			Project: p,
			Tagline: "An AI operating system for personal growth: one coach, one memory, still useful in month eight.",
			LongDesc: []string{
				"Most assistants reset every session. Rumosol keeps a long-running picture of your goals, training, meals, sleep, documents, and check-ins, then coaches from that record instead of the last ten messages.",
				"The same memory is on the web, in Telegram, and inside any client that speaks MCP. Bring your own OpenAI, Anthropic, Gemini, or xAI key, or let the app fall back to a working floor.",
			},
			Features: []model.DetailFeature{
				{Title: "Persistent memory", Body: "Goals, sessions, check-ins, and offhand remarks stay. An injury mentioned in March still shapes the plan in September."},
				{Title: "Context-aware coaching", Body: "Before it answers, Rumosol assembles active goals, this week's training, documents, calendar, and how you have been sleeping."},
				{Title: "Everywhere you already are", Body: "Web and Telegram share one thread. Through MCP, Rumosol can file a check-in or pull a summary from the agent you already use."},
			},
			TechStack:   []string{"Go", "templ", "HTMX", "Alpine", "PostgreSQL", "MCP", "Telegram", "Docker"},
			BackendNote: "Live at rumosol.com.",
			BannerAsset: "/assets/static/projects/rumosol/banner.webp",
		}
	case "lugarly":
		return model.ProjectDetailData{
			Project: p,
			Tagline: "A travel planner that produces a trip you can keep, not a chat log you lose.",
			LongDesc: []string{
				"Tell Lugarly a city and a mood. It streams back an itinerary of real places with weather, opening context, and a confidence signal on each stop. You edit it, save it, export it, and open it again when you are standing there.",
				"The two-city compare is for weekend decisions. The remote MCP server is for the assistant you already run: Claude can search, save, and build trips against the same product, not a throwaway prompt.",
			},
			Features: []model.DetailFeature{
				{Title: "Itineraries that persist", Body: "A real timeline you reorder and annotate, not a wall of text that dies with the conversation."},
				{Title: "Two-city compare", Body: "Origin, two or three candidates, and a time window. Side-by-side places, weather, logistics, and whether doing both is feasible."},
				{Title: "MCP from day one", Body: "A hosted, authenticated remote MCP server so your existing AI client can build and save real itineraries."},
			},
			TechStack:   []string{"Go", "Connect RPC", "SolidStart", "PostgreSQL", "PostGIS", "pgvector", "Mapbox", "Stripe"},
			BackendNote: "Live at lugarly.com. API on api.lugarly.com.",
			BannerAsset: "/assets/static/projects/lugarly/banner.webp",
		}
	case "luminavault":
		return model.ProjectDetailData{
			Project: p,
			Tagline: "Your second brain, self-hosted. Private, AI-powered memory layer you actually own.",
			LongDesc: []string{
				"LuminaVault is a self-improving memory layer for researchers and analysts who want a living second brain they truly own — on the web and on iPhone.",
				"One tap with kb-compile turns raw inputs into a smart, searchable wiki.",
			},
			Features: []model.DetailFeature{
				{Title: "Effortless capture", Body: "Screenshots, photos, Apple Maps, and HealthKit saved as clean Markdown."},
				{Title: "kb-compile engine", Body: "Turns raw notes into a queryable knowledge base with pgvector semantic search."},
				{Title: "100% yours", Body: "Self-hosted via Docker. Per-tenant vault, JWT auth, BYO LLM key."},
			},
			TechStack:   []string{"SwiftUI", "SwiftData", "Vision OCR", "Go", "Echo", "PostgreSQL", "pgvector", "Docker"},
			BackendNote: "Live at app.luminavault.fyi. iOS on TestFlight.",
			BannerAsset: "/assets/static/projects/luminavault-banner.webp",
		}
	case "aaru":
		return model.ProjectDetailData{
			Project: p,
			Tagline: "One private shelf for the movies, shows, anime and books you care about, on the web and on iPhone.",
			LongDesc: []string{
				"Aaru keeps track of what you plan to watch or read, what you are in the middle of, and what you have finished, with episode-level progress for shows and anime and reading progress for books.",
				"Bring the history you already keep: one-way imports from Trakt, IMDb, Letterboxd and Goodreads. The library is private by default: no feed, no followers, no public profile.",
			},
			Features: []model.DetailFeature{
				{Title: "Everything in one library", Body: "Films, shows, anime, manga and books, each with the status and progress that fits it."},
				{Title: "Imports that stay one-way", Body: "Trakt, IMDb, Letterboxd and Goodreads come in once; after that, Aaru is the source of truth."},
				{Title: "Private by default", Body: "A new account has no visible surface. Anything social is opt-in and friends-only."},
			},
			TechStack:   []string{"SwiftUI", "Go", "PostgreSQL", "SolidJS", "TanStack Start", "Cloudflare Workers"},
			BackendNote: "Live at aaruapp.com and on the App Store for iPhone and Mac.",
		}
	case "postitheka":
		return model.ProjectDetailData{
			Project: p,
			Tagline: "A cross-poster: write once, choose the destinations, and see what happened on each one.",
			LongDesc: []string{
				"Postitheka takes one post, with text, photos or video, and publishes it to every platform you picked. Each destination's rules are checked before anything is stored: if any of them would reject the post, you get every issue at once and nothing is queued.",
				"Once queued, each platform succeeds, retries or fails on its own, and a post is never sent twice: a job that cannot tell whether its last attempt landed stops and asks you to check. Platforms with no posting API, like WhatsApp, are handed to their own app from the iPhone share sheet.",
			},
			Features: []model.DetailFeature{
				{Title: "All or nothing at the door", Body: "Every destination's limits, from the platform's own docs, are checked before the post is accepted."},
				{Title: "Independent after", Body: "One job per platform. Rate limits wait as long as the platform asks; failures can be sent again from Sent."},
				{Title: "Official APIs only", Body: "No scraping and no automating a platform's app. Discord publishes today; the others follow as each platform grants access."},
			},
			TechStack:   []string{"Go", "River", "PostgreSQL", "sqlc", "React", "Vite", "SwiftUI", "Cloudflare R2"},
			BackendNote: "Live on the web; the iPhone app is in TestFlight testing.",
		}
	case "aegis-terra":
		return model.ProjectDetailData{
			Project: p,
			Tagline: "A global natural-hazard map: what is happening on Earth right now, how serious it is, and where.",
			LongDesc: []string{
				"Aegis Terra gathers earthquakes, wildfires, floods, storms, volcanoes and official weather warnings from USGS, EMSC, NOAA, the Japan Meteorological Agency, GDACS, NASA and MeteoAlarm, and puts them on one map that updates live.",
				"Every record shows which source it came from, that source's own severity next to the one Aegis Terra derives, and how fresh it is. It is an information tool, and it does not replace national emergency services.",
			},
			Features: []model.DetailFeature{
				{Title: "One map, many sources", Body: "Each feed is polled on its own schedule and normalized into one event model, with every event assigned to the countries it touches."},
				{Title: "Severity you can check", Body: "The source's own rating is always shown beside the derived one, so nothing is hidden behind a single score."},
				{Title: "Live, not refreshed", Body: "Changes reach the app over server-sent events, and every event says how long ago it was updated."},
				{Title: "Go back in time", Body: "Replay steps the map back through up to 90 days to show how a situation developed."},
				{Title: "Your places, on your device", Body: "Save a country or draw a region, and the web app alerts you to changes there while it is open. No account, and the list stays in your browser."},
				{Title: "Ask about the map", Body: "Ask a question in plain words and get an answer drawn from the same records, with links to the events it used."},
			},
			TechStack:   []string{"Go", "Echo", "River", "PostgreSQL", "PostGIS", "sqlc", "OpenAPI", "React", "TypeScript", "MapLibre", "SwiftUI", "MapKit", "Cloudflare Pages", "Kubernetes"},
			BackendNote: "Live on the web since December 2026; the iPhone and Mac app comes next.",
		}
	case "tattoo-platform":
		return model.ProjectDetailData{
			Project: p,
			Tagline: "Studio software for tattoo artists: know your best clients, reward them, and reach them, in one place.",
			LongDesc: []string{
				"A tattoo artist's business runs across Instagram for the portfolio and DMs, WhatsApp for messages, a calendar for appointments, and nothing at all for client loyalty. Tattoo Platform brings that into one console, built with a studio in Portugal, in Portuguese first, with English and Spanish from day one.",
				"Built so far: the client CRM, a VIP score worked out from what clients actually do, tiers with discounts, campaigns by email or WhatsApp, consent with proof and one-click unsubscribe, and guest artists who see only their own clients and only for the dates of their spot. Next: an AI intake chat with a placement sketch, the agenda with Google Calendar, the portfolio with Instagram cross-posting, and a shop for designs.",
			},
			Features: []model.DetailFeature{
				{Title: "VIP clients, with the reasons", Body: "Every session, spend, kept booking and referral goes into an append-only ledger. The score shows why a client ranks where they do, and tiers from Bronze to Black carry their own discount."},
				{Title: "Campaigns that respect consent", Body: "Pick a tier, write one message, and every client gets their own copy: by email, sent by a background job, or by a WhatsApp queue of prefilled messages the artist sends one tap at a time. No consent, no message."},
				{Title: "Guest artists, fenced in", Body: "A guest artist sees only the clients assigned to them, and by default only from two weeks before their spot until a week after it. The database enforces the window, not the interface."},
				{Title: "One studio never sees another", Body: "Every studio table runs under forced Postgres row-level security, and the app connects as a role that cannot bypass it. An isolation suite checks every table on every change."},
				{Title: "Three languages, one origin", Body: "Portuguese (Portugal), English and Spanish from the first screen, sign-in by email link, and the web app and API served from one origin with a bundle-size budget enforced in CI."},
				{Title: "Coming next", Body: "An AI intake chat that collects the idea, size and placement while the artist is busy, with a sketch on a body outline; the agenda; the portfolio; and a design shop where an exclusive design retires once it sells."},
			},
			TechStack:   []string{"Go", "Echo", "OpenAPI", "sqlc", "PostgreSQL", "Row-level security", "River", "React", "TanStack Router", "Paraglide", "React Aria", "Kubernetes"},
			BackendNote: "In development, ahead of a pilot with one studio.",
		}
	case "the-last-light":
		return model.ProjectDetailData{
			Project: p,
			Tagline: "A chapter-based action RPG and platformer about a world that is slowly losing its light.",
			LongDesc: []string{
				"Real magic and advanced machines exist side by side, the sun is weakening, and nobody knows why. Three civilizations each have their own answer, and each has built a weapon to defend it. You play through that conflict chapter by chapter, with seven different leads.",
				"The game began in Swift and SpriteKit and now continues in Godot, for iPhone, Mac, Windows and Steam. All four chapters can be finished today. The rooms, heroes and enemies are being painted one chapter at a time, and sound follows.",
			},
			Features: []model.DetailFeature{
				{Title: "Four chapters, seven leads", Body: "Each lead has their own way of fighting and their own lines in the story."},
				{Title: "The same result every time", Body: "The game logic runs at a fixed 60 steps a second and is separate from the drawing, so a recorded run always plays back the same way."},
				{Title: "Checked against the original", Body: "Recorded runs from the Swift version replay in the Godot version, and the two are compared frame by frame."},
			},
			TechStack:   []string{"Godot 4", "GDScript", "Swift", "SpriteKit"},
			BackendNote: "In development; not released yet.",
		}
	case "seshat":
		return model.ProjectDetailData{
			Project: p,
			Tagline: "Learn Swift and SwiftUI in short lessons, writing and running real code in the browser.",
			LongDesc: []string{
				"Each lesson explains one idea, then gives you an exercise to solve on the same page. The lessons run from variables and optionals to actors and task groups.",
				"The server compiles your Swift to WebAssembly and sends the program back to run inside your browser's own sandbox. The server never runs a learner's code.",
			},
			Features: []model.DetailFeature{
				{Title: "Swift that runs in the browser", Body: "Real Swift, compiled on the server and run on your machine. There is no toolchain to install."},
				{Title: "Checked answers", Body: "Every submission is compiled and tested against the exercise, so you know whether it works."},
				{Title: "From your own editor", Body: "The lessons and the checker are also available over MCP, so you can work through the course from an AI coding tool."},
			},
			TechStack:   []string{"Go", "templ", "htmx", "Alpine", "Tailwind", "PostgreSQL", "Swift", "WebAssembly"},
			BackendNote: "Built and tested; not deployed yet.",
		}
	case "skyvisor":
		return model.ProjectDetailData{
			Project: p,
			Tagline: "A flight tracker: live map, airport boards, saved flights and alerts.",
			LongDesc: []string{
				"Skyvisor puts aircraft positions, airport arrivals and departures, and the flights you follow in one place. One Go API holds the product rules, and the web app, the mobile clients and an MCP server all use it.",
				"It was built but never launched. Development is paused: live flights moved to Aegis Terra, where they sit on the same map as natural hazards.",
			},
			Features: []model.DetailFeature{
				{Title: "Live flight map", Body: "Aircraft on a full-screen map, with the status and progress of the flight you pick."},
				{Title: "Airport boards", Body: "Arrivals and departures for an airport, with delays."},
				{Title: "One API, every client", Body: "Web, mobile and AI assistants read the same data under the same rules."},
			},
			TechStack:   []string{"Go", "templ", "htmx", "Alpine", "MapLibre", "PostgreSQL", "SwiftUI", "OpenAPI", "MCP"},
			BackendNote: "Development is paused.",
		}
	case "fandemic":
		return model.ProjectDetailData{
			Project:  p,
			Tagline:  "Backend and client work for Fandemic, a real-time community platform.",
			LongDesc: []string{"I built and delivered the backend for Fandemic: a Go REST API handling authentication, membership, and real-time group chat, plus client-side work across the product.", "The service is documented with OpenAPI and backed by PostgreSQL, with JWT-secured sessions and WebSocket channels for live messaging."},
			Features: []model.DetailFeature{
				{Title: "Real-time chat", Body: "Group messaging over WebSockets with presence and delivery handling."},
				{Title: "Secure by default", Body: "JWT authentication, scoped permissions, and hardened API endpoints."},
				{Title: "Documented API", Body: "OpenAPI spec so client teams could integrate quickly and reliably."},
			},
			TechStack:   []string{"Go", "REST API", "WebSocket", "JWT", "PostgreSQL", "OpenAPI"},
			BackendNote: "Backend delivered as client work.",
		}
	case "hermes-integrations":
		return model.ProjectDetailData{
			Project:  p,
			Tagline:  "Chat-native command surfaces for a private AI agent: Discord, Slack, and Telegram wired straight into Hermes.",
			LongDesc: []string{"Hermes Integrations turns messaging apps into remote controls for the Hermes agent platform: scheduled jobs report into Telegram, commands run from chat, and captured knowledge lands in the vault without opening a laptop.", "The runtime is observable end to end. A live log stream tracks the cron scheduler, delivery adapters, polling health with automatic conflict retries, and a plugin registry that discovers over 50 providers across web search, browsing, and media generation."},
			Features: []model.DetailFeature{
				{Title: "Cron to chat delivery", Body: "Scheduled agent jobs deliver results to Telegram through a live adapter, with silent runs skipped automatically."},
				{Title: "Self-healing polling", Body: "Telegram polling conflicts are detected, retried with backoff, and restarted with health checks before resuming delivery."},
				{Title: "Plugin provider registry", Body: "Startup discovery registers 54 plugins spanning web search, browser automation, and image and video generation providers."},
			},
			TechStack:   []string{"Swift", "Telegram Bot API", "Discord API", "Slack API", "Webhooks", "Cron", "Docker"},
			BackendNote: "Runs as private infrastructure on a VPS.",
			BannerAsset: "/assets/static/projects/hermes-integrations-logs.webp",
		}
	case "goknox":
		return model.ProjectDetailData{
			Project: p,
			Tagline: "A small CLI that writes a complete Go web app laid out like Laravel, then gets out of the way.",
			LongDesc: []string{
				"Run goknox new shop and you get routes, handlers, models, migrations, jobs, mail, accounts and tests, written in plain Go. The app imports Echo, pgx, River, DBOS and templ directly. There is no goknox package inside it, so there is nothing to upgrade and nothing hidden.",
				"You choose the UI when you generate: server-rendered templ with htmx and Alpine, or React 19 pages through Inertia, with optional server-side rendering and an installable PWA.",
			},
			Features: []model.DetailFeature{
				{Title: "Nothing registers itself", Body: "Every route, job, command, seeder and migration sits in a plain list, so anything in the app can be traced to the line that added it."},
				{Title: "The parts apps need", Body: "Accounts with email verification and password reset, River jobs and a schedule, DBOS workflows that survive restarts, and live updates over server-sent events."},
				{Title: "Tested as it ships", Body: "On every push, CI generates four apps, runs each app's tests against Postgres, serves it and builds its Docker image."},
				{Title: "Any host", Body: "Each app's deploy guide lists what a host must provide, then shows one way to run it: compose and Caddy on one machine behind Cloudflare."},
			},
			TechStack: []string{"Go", "Echo", "pgx", "goose", "River", "DBOS", "templ", "htmx", "Alpine", "React", "Inertia", "Tailwind", "Vite+"},
		}
	default:
		return model.ProjectDetailData{Project: p, Tagline: p.Category, LongDesc: []string{p.Description}, TechStack: p.Tags}
	}
}

func ProjectsList(w http.ResponseWriter, r *http.Request) {
	if err := pages.Projects(trustItems, allProjects).Render(r.Context(), w); err != nil {
		http.Error(w, "Failed to render page", http.StatusInternalServerError)
	}
}

// renamedProjects maps a product's former slug to its current one, so links
// and search results from before the December 2026 renames still arrive.
var renamedProjects = map[string]string{
	"khepri": "rumosol",
	"loci":   "lugarly",
}

func ProjectDetail(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	if current, ok := renamedProjects[slug]; ok {
		http.Redirect(w, r, "/projects/"+current, http.StatusMovedPermanently)
		return
	}
	p, ok := projectBySlug(slug)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if p.Slug == "norviq" {
		if err := pages.ProjectNorviq(p).Render(r.Context(), w); err != nil {
			http.Error(w, "Failed to render page", http.StatusInternalServerError)
		}
		return
	}
	if p.Slug == "luminavault" {
		if err := pages.ProjectLuminavault(p).Render(r.Context(), w); err != nil {
			http.Error(w, "Failed to render page", http.StatusInternalServerError)
		}
		return
	}
	if err := pages.ProjectDetail(detailFor(p)).Render(r.Context(), w); err != nil {
		http.Error(w, "Failed to render page", http.StatusInternalServerError)
	}
}
