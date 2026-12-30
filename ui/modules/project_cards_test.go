package modules

import (
	"context"
	"strings"
	"testing"

	"myapp/internal/model"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func renderCard(t *testing.T, p model.ProjectItem) string {
	t.Helper()
	var sb strings.Builder
	require.NoError(t, ProjectFeatureCard(p, 0).Render(context.Background(), &sb))
	return sb.String()
}

func renderSection(t *testing.T, projects []model.ProjectItem, cta bool) string {
	t.Helper()
	var sb strings.Builder
	require.NoError(t, FeaturedProjectsSection(projects, "Featured projects", cta).Render(context.Background(), &sb))
	return sb.String()
}

// A card with nothing to highlight must not render an empty kicker — the block
// is all-or-nothing, like the gallery.
func TestFeatureCardOmitsEmptyHighlights(t *testing.T) {
	body := renderCard(t, model.ProjectItem{Slug: "x", Title: "X", Description: "d"})
	assert.Contains(t, body, ">d</p>", "the description stands in when there are no highlights")
	assert.NotContains(t, body, "project-highlights")
}

func TestFeatureCardCapsHighlightsAtThree(t *testing.T) {
	body := renderCard(t, model.ProjectItem{
		Slug: "x", Title: "X", Description: "d",
		Highlights: []string{"one", "two", "three", "four"},
	})
	assert.Contains(t, body, "project-highlights")
	assert.Equal(t, 3, strings.Count(body, "<li"), "card shows at most three highlights")
	assert.NotContains(t, body, "four")
}

// The whole point of the redesign: the logo is a 72px mark inline with the
// title, not a hero centred in an art stage.
func TestFeatureCardRendersCompactLogo(t *testing.T) {
	body := renderCard(t, model.ProjectItem{
		Slug: "x", Title: "X", Description: "d", Tagline: "short pitch",
		LogoAsset: "/assets/static/projects/x.webp", Status: "In development", RoleTag: "Independent",
		Tags: []string{"Go", "SwiftUI", "Postgres", "Redis"},
	})
	assert.Contains(t, body, `width="64"`)
	assert.NotContains(t, body, "project-art-stage")
	assert.Contains(t, body, "short pitch")
	assert.Contains(t, body, "In development")
	assert.Contains(t, body, `href="/projects/x"`)
	// Three stack chips, not four.
	assert.Contains(t, body, "Go, SwiftUI, Postgres")
	assert.NotContains(t, body, "Redis")
}

func TestFeatureCardFallsBackToInitials(t *testing.T) {
	body := renderCard(t, model.ProjectItem{Slug: "x", Title: "X", Description: "d", Icon: "HB"})
	assert.Contains(t, body, ">HB<")
	assert.NotContains(t, body, "<img")
}

func TestFeaturedSectionAllProjectsLink(t *testing.T) {
	projects := []model.ProjectItem{{Slug: "a", Title: "A"}, {Slug: "b", Title: "B"}}
	assert.NotContains(t, renderSection(t, projects, false), `href="/projects"`)
	assert.Contains(t, renderSection(t, projects, true), `href="/projects"`)
}

func TestFeaturedSectionHasNoFlagship(t *testing.T) {
	projects := []model.ProjectItem{{Slug: "a", Title: "A"}, {Slug: "b", Title: "B"}, {Slug: "c", Title: "C"}}
	body := renderSection(t, projects, false)
	assert.NotContains(t, body, "flagship")
	assert.Equal(t, 3, strings.Count(body, `class="project-feature-card `))
}

func TestFeatureCardLabelsTestFlightLink(t *testing.T) {
	body := renderCard(t, model.ProjectItem{
		Slug: "x", Title: "X", Description: "d",
		AppStoreLink: "https://testflight.apple.com/join/s1qKaww4",
	})
	assert.Contains(t, body, `href="https://testflight.apple.com/join/s1qKaww4"`)
	assert.Contains(t, body, "TestFlight")
	assert.NotContains(t, body, "App Store")
}

func TestFeatureCardLabelsAppStoreLink(t *testing.T) {
	body := renderCard(t, model.ProjectItem{
		Slug: "x", Title: "X", Description: "d",
		AppStoreLink: "https://apps.apple.com/pt/app/norviq/id6765849578?l=en-GB",
	})
	assert.Contains(t, body, "App Store")
	assert.NotContains(t, body, "TestFlight")
}

func TestFeatureCardLabelsMacAppStoreLink(t *testing.T) {
	body := renderCard(t, model.ProjectItem{
		Slug: "x", Title: "X", Description: "d",
		AppStoreLink:    "https://apps.apple.com/pt/app/aaru-media-manager/id6821299076?l=en-GB",
		MacAppStoreLink: "https://apps.apple.com/pt/app/aaru-media-manager/id6821299076?l=en-GB&platform=mac",
	})
	assert.Contains(t, body, "Mac App Store")
	assert.Contains(t, body, "platform=mac")
}

func TestFeatureCardShowsMCPOnlyWithConnector(t *testing.T) {
	withMCP := renderCard(t, model.ProjectItem{Slug: "lugarly", Title: "Lugarly", Connector: model.ProjectConnector{Name: "Lugarly", MCPURL: "https://api.lociai.fyi/mcp"}})
	assert.Contains(t, withMCP, `title="Connects to AI assistants over MCP"`)

	without := renderCard(t, model.ProjectItem{Slug: "scanitnow", Title: "ScanItNow"})
	assert.NotContains(t, without, `title="Connects to AI assistants over MCP"`)
}

// A live product already says so with its link, so its card carries no status;
// anything else is the exception a visitor has to notice.
func TestFeatureCardShowsStatusOnlyWhenNotLive(t *testing.T) {
	live := renderCard(t, model.ProjectItem{Slug: "x", Title: "X", Description: "d", Status: "Live", HasLiveLink: true, LiveLink: "https://x.example"})
	assert.NotContains(t, live, "project-status")
	assert.Contains(t, live, "x.example")

	coming := renderCard(t, model.ProjectItem{Slug: "x", Title: "X", Description: "d", Status: "Coming to the App Store"})
	assert.Contains(t, coming, "Coming to the App Store")
}

// The whole card is one link to the case study, so there must be exactly one.
func TestFeatureCardHasOneCaseStudyLink(t *testing.T) {
	body := renderCard(t, model.ProjectItem{Slug: "x", Title: "X", Description: "d", HasLiveLink: true, LiveLink: "https://x.example"})
	assert.Equal(t, 1, strings.Count(body, `href="/projects/x"`))
	assert.Contains(t, body, "project-card-link")
}

// Only the home page sets a shot; everywhere else the card must not leave an
// empty frame where one would go.
func TestFeatureCardShotIsOptional(t *testing.T) {
	assert.NotContains(t, renderCard(t, model.ProjectItem{Slug: "x", Title: "X", Description: "d"}), "project-card-shot")

	body := renderCard(t, model.ProjectItem{
		Slug: "x", Title: "X", Description: "d",
		CardShot: model.GalleryShot{Src: "/assets/static/home/x.webp", Alt: "X on the web"},
	})
	assert.Contains(t, body, `src="/assets/static/home/x.webp"`)
	assert.Contains(t, body, `alt="X on the web"`)
}

// /projects puts a project in a tier by what a visitor can open, not by what
// its status says: "Live" with no link is not something to use today.
func TestTiersOf(t *testing.T) {
	tiers := TiersOf([]model.ProjectItem{
		{Slug: "web", Featured: true, HasLiveLink: true, LiveLink: "https://x.example", Status: "Live"},
		{Slug: "ios", Featured: true, AppStoreLink: "https://apps.apple.com/app/x"},
		{Slug: "soon", Featured: true, Status: "Coming to the App Store"},
		{Slug: "says-live", Featured: true, Status: "Live", LiveLink: "https://x.example"},
		{Slug: "client-lead", Featured: true, RoleTag: "Client Work", Status: "Delivered"},
		{Slug: "client", RoleTag: "Client Work", Status: "Live"},
		{Slug: "live-not-featured", HasLiveLink: true, LiveLink: "https://y.example", Status: "Live"},
		{Slug: "library"},
	})
	slugs := func(ps []model.ProjectItem) []string {
		out := []string{}
		for _, p := range ps {
			out = append(out, p.Slug)
		}
		return out
	}
	assert.Equal(t, []string{"web", "ios"}, slugs(tiers.Live))
	assert.Equal(t, []string{"soon", "says-live"}, slugs(tiers.InDevelopment), "HasLiveLink false means the link is not public")
	assert.Equal(t, []string{"client-lead"}, slugs(tiers.ClientLead))
	assert.Equal(t, []string{"client"}, slugs(tiers.Client))
	assert.Equal(t, []string{"live-not-featured", "library"}, slugs(tiers.More), "Featured is the owner's call, not this function's")
}

// The green mark means running now. A product with a link but another status
// says that status instead of being called live.
func TestProjectLeadSaysLiveOnlyWhenLive(t *testing.T) {
	render := func(p model.ProjectItem) string {
		var sb strings.Builder
		require.NoError(t, ProjectLead(p).Render(context.Background(), &sb))
		return sb.String()
	}
	live := render(model.ProjectItem{Slug: "x", Title: "X", Status: "Live", HasLiveLink: true, LiveLink: "https://x.example"})
	assert.Contains(t, live, `class="live-mark"`)

	beta := render(model.ProjectItem{Slug: "x", Title: "X", Status: "Public beta", HasLiveLink: true, LiveLink: "https://x.example"})
	assert.NotContains(t, beta, `class="live-mark"`)
	assert.Contains(t, beta, "Public beta")
}
