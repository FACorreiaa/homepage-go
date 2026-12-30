package modules

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var navDestinations = []string{
	"/projects", "/about", "/curriculum", "/stack",
	"/blog", "/bookmarks", "/play", "/stats",
}

func renderNavbar(t *testing.T, active string) string {
	t.Helper()
	var sb strings.Builder
	require.NoError(t, Navbar(active).Render(WithBookmarks(context.Background(), true), &sb))
	return sb.String()
}

// Every destination must appear twice: once in the desktop bar and once in the
// drawer. A link added to one and forgotten in the other is invisible to half
// the visitors, which is how /stats shipped unreachable.
func TestNavbarHasEveryDestinationInBothVariants(t *testing.T) {
	body := renderNavbar(t, "home")
	for _, href := range navDestinations {
		assert.Equal(t, 2, strings.Count(body, `href="`+href+`"`),
			"%s should appear in both the desktop bar and the drawer", href)
	}
}

func TestNavbarMarksActivePage(t *testing.T) {
	// ActivePage values are set by the pages; an unconsumed one is dead wiring.
	for _, tc := range []struct{ active, href string }{
		{"projects", "/projects"},
		{"stats", "/stats"},
		{"bookmarks", "/bookmarks"},
	} {
		t.Run(tc.active, func(t *testing.T) {
			body := renderNavbar(t, tc.active)
			assert.Contains(t, body, "bg-accent", "active link should be styled")
		})
	}
}

// The breakpoint has regressed twice. The bar needs ~841px of its own width in
// the trimmed layout, so it cannot come back at md (768px), and it must not sit
// at lg (1024px) either — that collapses a 1000px-wide laptop window to a
// hamburger with room to spare.
func TestNavbarBreakpointIsMeasuredNotGuessed(t *testing.T) {
	body := renderNavbar(t, "home")

	assert.Contains(t, body, "min-[900px]:flex", "desktop bar reveals at the measured width")
	assert.Contains(t, body, "min-[900px]:hidden", "drawer hides at the same width")
	assert.NotContains(t, body, "lg:flex")
	assert.NotContains(t, body, "md:flex")

	// Below xl the bar buys room by dropping the verb, not the button, and by
	// dropping GitHub, which the footer carries on every page.
	assert.Contains(t, body, `<span class="hidden xl:inline">Request proposal</span>`)
	assert.Contains(t, body, `<span class="xl:hidden">Proposal</span>`)
	assert.Contains(t, body, "xl:inline-flex", "GitHub returns at xl")
}

func TestNavbarDrawerTeleportsToBody(t *testing.T) {
	body := renderNavbar(t, "home")
	assert.Contains(t, body, `x-teleport="body"`)
	assert.Contains(t, body, `id="mobile-nav"`)
	assert.Contains(t, body, `aria-controls="mobile-nav"`)
	assert.Contains(t, body, `@keydown.escape.window="open = false"`)
}

func TestNavbarDrawerIncludesGitHub(t *testing.T) {
	body := renderNavbar(t, "home")
	assert.GreaterOrEqual(t, strings.Count(body, `href="https://github.com/FACorreiaa"`), 2,
		"GitHub should appear in the desktop bar and the mobile drawer")
}

func TestNavbarCarriesFC2SBrandMark(t *testing.T) {
	body := renderNavbar(t, "home")
	assert.Contains(t, body, "brand-mark")
	assert.Contains(t, body, "brand-mark--sm")
	assert.Contains(t, body, `aria-label="FC2S home, Fernando Correia Software Studio"`)
	assert.GreaterOrEqual(t, strings.Count(body, ">F</span>"), 2)
	assert.GreaterOrEqual(t, strings.Count(body, ">2</span>"), 2)
}

// With no notes, a Bookmarks link would lead to an empty page.
func TestBookmarksLinkNeedsNotes(t *testing.T) {
	for _, tc := range []struct {
		name        string
		has         bool
		nav, footer int
	}{
		{"with notes", true, 2, 1},
		{"without notes", false, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := WithBookmarks(context.Background(), tc.has)
			var nav, footer strings.Builder
			require.NoError(t, Navbar("home").Render(ctx, &nav))
			require.NoError(t, Footer().Render(ctx, &footer))
			assert.Equal(t, tc.nav, strings.Count(nav.String(), `href="/bookmarks"`))
			assert.Equal(t, tc.footer, strings.Count(footer.String(), `href="/bookmarks"`))
			assert.Contains(t, footer.String(), `href="/blog"`, "the other links stay")
		})
	}
}

// The drawer says it is a modal dialog, so it has to behave like one: focus
// goes in when it opens, the page behind it is inert, and focus returns to the
// button that opened it.
func TestNavbarDrawerHoldsFocus(t *testing.T) {
	body := renderNavbar(t, "home")
	assert.Contains(t, body, `role="dialog"`)
	assert.Contains(t, body, `aria-modal="true"`)
	assert.Contains(t, body, `id="site-menu"`)
	assert.Contains(t, body, `id="mobile-nav-toggle"`)
	assert.Contains(t, body, `id="mobile-nav-close"`)
	assert.Contains(t, body, "el.inert = isOpen")
	assert.Contains(t, body, "isOpen ? 'mobile-nav-close' : 'mobile-nav-toggle'")
}
