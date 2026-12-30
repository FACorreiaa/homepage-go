package handler_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"myapp/assets"
	"myapp/internal/db"
	"myapp/internal/handler"
	"myapp/ui/modules"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Everything the landing page exists to do lives in these assertions: the two
// forks a visitor can take, the featured work, and the telemetry that backs the
// claim in the hero.
//
// A nil tracker is a legal zero-traffic tracker — Snapshot guards its receiver —
// so the page renders without a database.
func renderHome(t *testing.T) string {
	t.Helper()
	return renderHomeWith(t, true)
}

func renderHomeWith(t *testing.T, hasBookmarks bool) string {
	t.Helper()
	return renderHomeHandler(t, &handler.HomeHandler{}, hasBookmarks)
}

// stubPosts stands in for the blog query.
type stubPosts struct {
	posts []db.ListBlogPostsRow
	err   error
}

func (s stubPosts) ListBlogPosts(context.Context) ([]db.ListBlogPostsRow, error) {
	return s.posts, s.err
}

func renderHomeHandler(t *testing.T, h *handler.HomeHandler, hasBookmarks bool) string {
	t.Helper()
	r := httptest.NewRequest("GET", "/", nil)
	r = r.WithContext(modules.WithBookmarks(r.Context(), hasBookmarks))
	w := httptest.NewRecorder()
	h.Show(w, r)
	assert.Equal(t, http.StatusOK, w.Code)
	return w.Body.String()
}

func TestHomeConversionPaths(t *testing.T) {
	body := renderHome(t)

	// The two forks, and the index they both fall back to.
	assert.Contains(t, body, `href="/proposal"`)
	assert.Contains(t, body, `href="/curriculum"`)
	assert.Contains(t, body, `href="/projects"`)

	assert.Contains(t, body, "You need a contractor")
	assert.Contains(t, body, "You&#39;re hiring")
}

// The cover is the first thing rendered and the only thing on the first screen,
// so it has to survive without the scene, the fonts, or anything else landing.
func TestHomeWordmarkCover(t *testing.T) {
	body := renderHome(t)

	assert.Contains(t, body, `<h1 class="wordmark">`)

	// The split is the whole idea: one name, two colours.
	assert.Contains(t, body, `<span class="wordmark-accent">Correia</span>`)

	// The wordmark comes before the hero line it introduces.
	assert.Less(t,
		strings.Index(body, `<h1 class="wordmark">`),
		strings.Index(body, `<h2 class="hero-claim`),
		"wordmark must precede the hero line",
	)

	// Demoted, not deleted: the old hero line is the sub-head, in a class of
	// its own that is a clear step smaller than the name. Set in .hero-title
	// it was nearly the wordmark's size and the two competed.
	assert.Contains(t, body, `<h2 class="hero-claim`)
	assert.NotContains(t, body, `<h2 class="hero-title`)
	assert.Equal(t, 1, strings.Count(body, "<h1"), "exactly one h1 on the page")
}

// The two ways to hire are two buttons in the hero, and again below the work
// with a reason each. In both places they carry the same weight.
func TestHomeHirePathsCarryEqualWeight(t *testing.T) {
	body := renderHome(t)

	start := strings.Index(body, `<main id="main-content"`)
	end := strings.Index(body, "</main>")
	require.Positive(t, start)
	require.Greater(t, end, start)
	main := body[start:end]

	assert.Equal(t, 2, strings.Count(main, `href="/proposal"`), "hero and hire path, nowhere else")
	assert.Equal(t, 2, strings.Count(main, `href="/curriculum"`), "hero and hire path, nowhere else")
	assert.Contains(t, main, `<a href="/proposal" class="btn mt-auto">Request proposal</a>`)
	assert.Contains(t, main, `<a href="/curriculum" class="btn mt-auto">View CV</a>`)
	assert.Equal(t, 2, strings.Count(main, `class="hire-path"`))

	// Neither is the default: the only filled button is the bar's own
	// (rendered twice: desktop and drawer).
	assert.NotContains(t, main, "btn-primary")
	assert.Equal(t, 2, strings.Count(body, "btn-primary"), "no path outranks the other")

	// On a phone the bar's button is inside the menu, so the first screen needs
	// its own.
	hero := body[strings.Index(body, `<h1 class="wordmark">`):strings.Index(body, `class="product-stage"`)]
	assert.Contains(t, hero, `<a href="/proposal" class="btn">Request proposal</a>`)
	assert.Contains(t, hero, `<a href="/curriculum" class="btn">View CV</a>`)
}

// Work first, then what to do about it, then the evidence.
func TestHomeSectionOrder(t *testing.T) {
	body := renderHome(t)

	last := -1
	for _, mark := range []string{
		`<h1 class="wordmark">`, `class="product-stage"`, "Featured projects</h2>",
		"You need a contractor", "Live site telemetry", ">Blog</h2>",
	} {
		at := strings.Index(body, mark)
		assert.Greater(t, at, last, "%q is missing or out of order", mark)
		last = at
	}
}

// The page ends on the writing itself: the newest posts by date and title, not
// a box that describes the blog. Bookmarks is a smaller way on beside it.
func TestHomeListsLatestPosts(t *testing.T) {
	posts := []db.ListBlogPostsRow{
		{Slug: "newest", Title: "The newest post", Date: "2026-12-24"},
		{Slug: "second", Title: "The second post", Date: "2026-11-02"},
		{Slug: "third", Title: "The third post", Date: "2026-10-09"},
		{Slug: "fourth", Title: "The fourth post", Date: "2026-09-01"},
	}
	body := renderHomeHandler(t, &handler.HomeHandler{Posts: stubPosts{posts: posts}}, true)

	last := strings.Index(body, ">Blog</h2>")
	require.Positive(t, last)
	for _, p := range posts[:3] {
		at := strings.Index(body, `href="/blog/`+p.Slug+`"`)
		assert.Greater(t, at, last, "%s is missing or out of order", p.Slug)
		last = at
		assert.Contains(t, body, p.Title)
		assert.Contains(t, body, ">"+p.Date+"</time>")
	}
	assert.NotContains(t, body, `href="/blog/fourth"`, "three posts, then the blog itself")
	assert.Contains(t, body, `href="/blog"`)
	assert.Contains(t, body, `href="/bookmarks"`)
	assert.NotContains(t, body, "Notes on architecture, iOS, and solo product work.", "the posts speak for the blog")
}

// The blog is not what the landing page is for. If the query fails the page
// still renders, with the way into the blog and no list.
func TestHomeSurvivesWithoutPosts(t *testing.T) {
	for name, h := range map[string]*handler.HomeHandler{
		"no source":    {},
		"query failed": {Posts: stubPosts{err: errors.New("database is locked")}},
		"no posts":     {Posts: stubPosts{}},
	} {
		t.Run(name, func(t *testing.T) {
			body := renderHomeHandler(t, h, true)
			assert.Contains(t, body, ">Blog</h2>")
			assert.Contains(t, body, `href="/blog"`)
			assert.NotContains(t, body, "home-posts")
			assert.NotContains(t, body, "database is locked")
		})
	}
}

// An empty vault leaves nothing to open, so nothing on the page points there.
func TestHomeHidesBookmarksWithoutNotes(t *testing.T) {
	body := renderHomeWith(t, false)

	assert.Contains(t, body, ">Blog</h2>", "the blog stays")
	assert.NotContains(t, body, `href="/bookmarks"`)
}

func TestHomeFeaturedWork(t *testing.T) {
	body := renderHome(t)

	cards := strings.Count(body, `class="project-feature-card `)
	assert.Equal(t, 3, cards, "three cards: Norviq is on the stage above and is not repeated under it")
	assert.Equal(t, 3, strings.Count(body, `class="project-card-shot"`), "every home card carries a screenshot")
	assert.Contains(t, body, "md:grid-cols-3", "three cards fill one row instead of leaving a hole in two columns")

	// Uniform grid: the flagship hero is gone, so no card can outgrow its row.
	assert.NotContains(t, body, "project-feature-card--flagship")
	assert.Contains(t, body, "Featured projects")

	// Every card must link to its case study. Deep links are the whole point of
	// the section, and they are easy to lose when the markup is restructured.
	slugs := regexp.MustCompile(`href="/projects/([a-z0-9-]+)"`).FindAllStringSubmatch(body, -1)
	seen := map[string]bool{}
	for _, m := range slugs {
		seen[m[1]] = true
	}
	assert.Len(t, seen, 4, "four distinct case-study links: the stage's and the three cards'")
	assert.True(t, seen["norviq"], "the stage links to Norviq, got %v", seen)
	assert.Equal(t, 1, strings.Count(body, `href="/projects/norviq"`), "Norviq is shown once")
	assert.True(t, seen["rumosol"], "home featured includes Rumosol, got %v", seen)
	assert.True(t, seen["lugarly"], "home featured includes Lugarly, got %v", seen)
	assert.True(t, seen["luminavault"], "home featured includes LuminaVault, got %v", seen)
	// The live product link rides on the card, not only on the detail page.
	assert.Contains(t, body, `href="https://app.luminavault.fyi"`)
}

func TestHomeOpsStrip(t *testing.T) {
	body := renderHome(t)

	// The strip is the evidence for the claim in the hero. Its labels are the
	// contract; the numbers behind them change every request.
	for _, label := range []string{"Serving from", "Uptime", "Views, last 24 hours", "Visitors now"} {
		assert.Contains(t, body, label)
	}
	assert.Contains(t, body, `data-live="true"`)
	assert.Contains(t, body, `href="/stats"`)
}

// The home page used to fly a three.js camera through the sections, with Lenis
// smooth scroll and GSAP ScrollTrigger driving it. It made the page feel slower
// than /projects for no gain, so it was removed. Keep it out: native scrolling,
// no WebGL, no scroll-hijacking libraries on the landing page.
func TestHomeHasNoScrollScene(t *testing.T) {
	body := renderHome(t)

	for _, gone := range []string{
		"world-stage", "data-world", "home-world.js",
		"vendor/gsap/", "vendor/lenis/", "window.__lenis",
		`<script type="importmap">`,
	} {
		assert.NotContains(t, body, gone)
	}
	assert.Contains(t, body, `<html lang="en" class="scroll-smooth">`)
}

// The stylesheet URL must carry a content fingerprint. A browser that cached
// output.css while it was being served immutable will never revalidate the bare
// URL — no header can reach it, only a URL it has not seen. Shipping markup that
// depends on new CSS behind an unfingerprinted URL is what broke the live site.
func TestStylesheetIsFingerprinted(t *testing.T) {
	body := renderHome(t)
	assert.Regexp(t, `<link href="/assets/css/output\.css\?v=[0-9a-f]+" rel="stylesheet">`, body)
	assert.NotContains(t, body, `href="/assets/css/output.css"`,
		"the bare URL is unreachable in poisoned caches and must never be emitted")
}

func TestHomeRendersWithoutScripts(t *testing.T) {
	body := renderHome(t)

	// Strip every script tag and the page must still carry its content,
	// exactly as it does for a crawler.
	withoutScripts := regexp.MustCompile(`(?s)<script.*?</script>`).ReplaceAllString(body, "")
	assert.Contains(t, withoutScripts, "One engineer, the whole stack, in production.")
	assert.Contains(t, withoutScripts, `href="/proposal"`)
	assert.Contains(t, withoutScripts, "project-feature-card")
}

// The page shows the products in still screenshots. The keyword ticker and the
// autoplaying reel both went: they moved on their own and said less than the
// work does.
func TestHomeShowsProductsWithoutMotion(t *testing.T) {
	body := renderHome(t)

	for _, gone := range []string{"<video", "showreel", "marquee"} {
		assert.NotContains(t, body, gone)
	}

	shots := regexp.MustCompile(`src="/assets/(static/home/[^"?]+)\?v=[0-9a-f]+"`).FindAllStringSubmatch(body, -1)
	assert.Len(t, shots, 6, "three on the stage, one on each card")
	for _, m := range shots {
		_, err := assets.Assets.ReadFile(m[1])
		assert.NoError(t, err, m[1])
	}
}

// Cards and panels used to fade in as they scrolled into view. The motion said
// nothing, and it hid content from anything that did not run the observer.
func TestHomeHasNoScrollReveal(t *testing.T) {
	body := renderHome(t)

	for _, gone := range []string{"data-reveal", "revealed", "classList.add('js')"} {
		assert.NotContains(t, body, gone)
	}
}

// At the top of the page the scroll-to-top button is hidden. Transparent is not
// enough: it has to leave the tab order too, which visibility does.
func TestScrollTopButtonStartsOutOfTabOrder(t *testing.T) {
	body := renderHome(t)

	btn := regexp.MustCompile(`<button[^>]*id="scroll-top-btn"[^>]*>`).FindString(body)
	assert.Contains(t, btn, `class="invisible `)
	assert.Contains(t, body, "btn.classList.toggle('invisible', isAtTop)")
}

// The browser chrome follows the page background in both themes. Slate
// #0f172a was a colour the site never used.
func TestThemeColorFollowsTheTheme(t *testing.T) {
	body := renderHome(t)

	assert.Contains(t, body, `<meta name="theme-color" content="#fdfcfa">`)
	assert.Contains(t, body, "isDark ? '#0d0c0a' : '#fdfcfa'")
	assert.NotContains(t, body, "#0f172a")

	manifest, err := assets.Assets.ReadFile("static/manifest.json")
	assert.NoError(t, err)
	assert.NotContains(t, string(manifest), "#0f172a")
}
