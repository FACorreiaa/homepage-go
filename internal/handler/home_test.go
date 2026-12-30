package handler_test

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"myapp/assets"
	"myapp/internal/handler"
	"myapp/ui/modules"

	"github.com/stretchr/testify/assert"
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
	h := &handler.HomeHandler{}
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
		strings.Index(body, `<h2 class="hero-title`),
		"wordmark must precede the hero line",
	)

	// Demoted, not deleted: the old hero line is now the sub-head.
	assert.Contains(t, body, `<h2 class="hero-title`)
	assert.Equal(t, 1, strings.Count(body, "<h1"), "exactly one h1 on the page")
}

// The first screen offers both next steps, in the order the panels repeat them.
func TestHomeHeroActions(t *testing.T) {
	body := renderHome(t)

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

// The fork panels became an index: the two conversion paths kept their copy and
// gained two navigation siblings.
func TestHomeIndexGrid(t *testing.T) {
	body := renderHome(t)

	assert.Equal(t, 4, strings.Count(body, `class="fork-panel"`), "four index panels")

	// The contractor and hiring paths carry equal weight, so the only filled
	// button is the bar's own (rendered twice: desktop and drawer).
	assert.Equal(t, 2, strings.Count(body, "btn-primary"), "no panel outranks another")

	assert.Contains(t, body, `href="/blog"`)
	assert.Contains(t, body, `href="/bookmarks"`)
	assert.Contains(t, body, ">Blog</h2>")
	assert.Contains(t, body, ">Bookmarks</h2>")
}

// An empty vault leaves nothing to open, so nothing on the page points there.
func TestHomeHidesBookmarksWithoutNotes(t *testing.T) {
	body := renderHomeWith(t, false)

	assert.Equal(t, 3, strings.Count(body, `class="fork-panel"`), "the other panels stay")
	assert.NotContains(t, body, `href="/bookmarks"`)
}

func TestHomeFeaturedWork(t *testing.T) {
	body := renderHome(t)

	cards := strings.Count(body, `class="project-feature-card `)
	assert.Equal(t, 4, cards, "landing page shows exactly four featured projects")
	assert.Equal(t, 4, strings.Count(body, `class="project-card-shot"`), "every home card carries a screenshot")

	// Uniform 2-col grid: the flagship hero is gone, so no card can outgrow its row.
	assert.NotContains(t, body, "project-feature-card--flagship")
	assert.Contains(t, body, "Featured projects")

	// Every card must link to its case study. Deep links are the whole point of
	// the section, and they are easy to lose when the markup is restructured.
	slugs := regexp.MustCompile(`href="/projects/([a-z0-9-]+)"`).FindAllStringSubmatch(body, -1)
	seen := map[string]bool{}
	for _, m := range slugs {
		seen[m[1]] = true
	}
	assert.Len(t, seen, 4, "four distinct case-study links")
	assert.True(t, seen["norviq"], "home featured includes Norviq, got %v", seen)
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
	assert.Len(t, shots, 7, "three on the stage, one on each card")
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

	assert.Contains(t, body, `<meta name="theme-color" content="#ffffff">`)
	assert.Contains(t, body, "isDark ? '#0a0a0a' : '#ffffff'")
	assert.NotContains(t, body, "#0f172a")

	manifest, err := assets.Assets.ReadFile("static/manifest.json")
	assert.NoError(t, err)
	assert.NotContains(t, string(manifest), "#0f172a")
}
