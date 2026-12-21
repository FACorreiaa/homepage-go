package model

import "strings"

type ProjectItem struct {
	Slug         string
	Title        string
	RoleTag      string
	Description  string
	Outcome      string
	Tags         []string
	Category     string
	DisplayGroup string
	GithubLink   string
	LiveLink     string
	// AppStoreLink is the iOS distribution URL: App Store or a public TestFlight join.
	AppStoreLink string
	// MacAppStoreLink is the Mac App Store URL. A universal purchase shares
	// the iOS listing; add &platform=mac to open on the Mac screenshots.
	MacAppStoreLink string
	HasLiveLink     bool
	// Featured puts a project in the first gallery on /projects and home.
	// Use it for hosted work you have already shipped, not only public URLs.
	Featured  bool
	Icon      string
	LogoAsset string
	Status    string

	// Tagline is the one-line pitch under the title on a featured card
	// ("Private financial command center, web + iPhone"). Keep it under
	// ~60 characters; the long form lives in ProjectDetailData.Tagline.
	Tagline string
	// Highlights are the three short bullets a featured card shows under the
	// description. One line each, no trailing period; the card renders at
	// most three and omits the block entirely when the slice is empty.
	Highlights []string

	// Proof slots: templates render these only when populated.
	Metrics         []ProjectMetric
	Testimonial     Testimonial
	ScreenshotAsset string
	ScreenshotAlt   string

	// Gallery is the case-study strip on a project's detail page: a row of
	// shots under one label and one caption. Like the other proof slots it
	// stays empty until real images exist, and the whole section is absent
	// when it is — never an empty frame standing in for one.
	Gallery        []GalleryShot
	GalleryLabel   string // right-aligned kicker, e.g. "App Store screenshots"
	GalleryCaption string

	// Demo is the product walkthrough video on the detail page. Like the
	// gallery it renders only when set.
	Demo ProjectDemo

	// Connector is the product's remote MCP server. When MCPURL is set, the
	// detail page shows "Connect your AI assistant" and cards show an MCP chip.
	Connector ProjectConnector
}

// ProjectConnector is a live remote MCP server (streamable HTTP, bearer key)
// that an AI assistant such as Muse can add as a custom connector.
type ProjectConnector struct {
	Name     string // connector name the assistant shows, e.g. "Aaru"
	MCPURL   string // the real endpoint; do not normalise it, each app differs
	GuideURL string // the product's own public setup page
}

// Enabled reports whether the product has a connector to advertise.
func (c ProjectConnector) Enabled() bool { return c.MCPURL != "" }

// MuseMessage is the setup message the products' settings screens hand out,
// word for word. It never carries a key: the user pastes the key only into
// the assistant's secure credential prompt.
func (c ProjectConnector) MuseMessage() string {
	return "Create a custom connector named " + c.Name +
		". It is a remote MCP server using streamable HTTP at " + c.MCPURL +
		`. It needs the header "Authorization: Bearer <key>". ` +
		"Ask me for the key through your secure credential prompt, not in this chat. " +
		"Then list its tools to check that it works."
}

// ProjectDemo is a 16:9 walkthrough video. Video and Poster are asset names
// relative to /assets (e.g. "static/promo/norviq-demo.mp4") so templates can
// pass them through assets.URL and get a content-hashed, immutable URL.
type ProjectDemo struct {
	Video   string
	Poster  string
	Caption string
}

type GalleryShot struct {
	Src string // path under /assets, e.g. "/assets/static/projects/norviq-1.webp"
	Alt string
}

type ProjectMetric struct {
	Value string // e.g. "38ms"
	Label string // e.g. "p95 API latency"
}

type Testimonial struct {
	Quote  string
	Author string
	Role   string // e.g. "Founder, Fandemic"
}

type TrustItem struct {
	Icon  string
	Value string
	Label string
}

type DetailFeature struct {
	Title string
	Body  string
}

type DetailLink struct {
	Label string
	URL   string
}

type ProjectDetailData struct {
	Project     ProjectItem
	Tagline     string
	LongDesc    []string
	Features    []DetailFeature
	TechStack   []string
	SocialLinks []DetailLink
	BackendNote string
	BannerAsset string
}

type LuminaStep struct {
	Num   string
	Title string
	Body  string
}

// IOSLinkLabel is the public name for AppStoreLink.
func (p ProjectItem) IOSLinkLabel() string {
	if p.AppStoreLink == "" {
		return ""
	}
	if strings.Contains(p.AppStoreLink, "testflight.apple.com") {
		return "TestFlight"
	}
	return "App Store"
}
