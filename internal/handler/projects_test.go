package handler_test

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"myapp/internal/handler"

	"github.com/stretchr/testify/assert"
)

const (
	norviqWebsiteURL     = "https://norviq.org"
	norviqAppStoreURL    = "https://apps.apple.com/pt/app/norviq/id6765849578?l=en-GB"
	aaruAppStoreURL      = "https://apps.apple.com/pt/app/aaru-media-manager/id6821299076?l=en-GB"
	rumosolWebsiteURL    = "https://rumosol.com"
	rumosolAppStoreURL   = "https://apps.apple.com/pt/app/rumosol/id6815721581?l=en-GB"
	lugarlyWebsiteURL    = "https://lugarly.com"
	evenwatchAppStoreURL = "https://apps.apple.com/pt/app/evenwatch/id6848247139?l=en-GB"
	lugarlyAppStoreURL   = "https://apps.apple.com/pt/app/lugarly-city-trip-planner/id6814013376?l=en-GB"
	luminaWebsiteURL     = "https://app.luminavault.fyi"
	luminaTestFlightURL  = "https://testflight.apple.com/join/s1qKaww4"
)

// websiteButton matches the live-site link on a detail page, which must be
// absent for a project that is not deployed.
var websiteButton = regexp.MustCompile(`<a href="[^"]+" target="_blank"[^>]*>\s*Website`)

func TestProjectsList(t *testing.T) {
	r := httptest.NewRequest("GET", "/projects", nil)
	w := httptest.NewRecorder()
	handler.ProjectsList(w, r)
	assert.Equal(t, http.StatusOK, w.Code)
	body := w.Body.String()
	assert.Contains(t, body, `href="`+norviqWebsiteURL+`"`)
	assert.Contains(t, body, `href="`+norviqAppStoreURL+`"`)
	assert.Contains(t, body, "norviq.org")
	assert.Contains(t, body, "Featured projects")
	// Uniform grid: no flagship hero, every featured card has the same anatomy.
	assert.NotContains(t, body, "project-feature-card--flagship")
	assert.Equal(t, 10, strings.Count(body, `class="project-feature-card `),
		"featured list is Norviq, Rumosol, Lugarly, LuminaVault, Aaru, ScanItNow, Evenwatch, Tattoo Platform, The Last Light, Fandemic")
	assert.Contains(t, body, `href="/projects/tattoo-platform"`)
	assert.Contains(t, body, "Clients, VIP tiers and campaigns for tattoo studios")
	assert.Contains(t, body, "Know your shopping total before the till")
	assert.Contains(t, body, `href="/projects/postitheka"`)
	assert.Contains(t, body, `href="/projects/evenwatch"`)
	assert.Contains(t, body, "/assets/static/projects/evenwatch-icon-v2.webp")
	assert.Contains(t, body, "project-highlights")
	assert.Contains(t, body, "One private shelf for everything you watch and read")
	assert.Contains(t, body, `href="https://aaruapp.com"`)
	assert.Contains(t, body, `href="`+aaruAppStoreURL+`"`)
	assert.Contains(t, body, "Holdings, watchlists, allocation with live pricing")
	assert.Contains(t, body, "Private financial command center, web + iPhone")
	assert.Contains(t, body, `href="/projects/luminavault"`)
	assert.Contains(t, body, `href="/projects/fandemic"`)
	assert.Contains(t, body, `href="/projects/rumosol"`)
	assert.Contains(t, body, `href="/projects/lugarly"`)
	assert.Contains(t, body, `href="`+rumosolWebsiteURL+`"`)
	assert.Contains(t, body, `href="`+rumosolAppStoreURL+`"`)
	assert.Contains(t, body, `href="`+lugarlyWebsiteURL+`"`)
	assert.Contains(t, body, `href="`+lugarlyAppStoreURL+`"`)
	assert.Contains(t, body, "rumosol.com")
	assert.Contains(t, body, "lugarly.com")
	assert.Contains(t, body, `href="`+luminaWebsiteURL+`"`)
	assert.Contains(t, body, `href="`+luminaTestFlightURL+`"`)
	assert.Contains(t, body, "app.luminavault.fyi")
	assert.Contains(t, body, "TestFlight")
	assert.Contains(t, body, `href="/projects/goknox"`)
	assert.Contains(t, body, "writes a whole Go web app laid out like Laravel")
	assert.Contains(t, body, "/assets/static/projects/the-last-light-icon.webp")
	for _, slug := range []string{"the-last-light", "feeds", "go-utils"} {
		assert.Contains(t, body, `href="/projects/`+slug+`"`)
	}
	// Taken off the site by the owner (2026-12-24).
	assert.NotContains(t, body, "Seshat")
	assert.NotContains(t, body, "Skyvisor")
}

// Which projects are Featured is the owner's choice (2026-12-23). A count alone
// would let one project replace another unnoticed.
func TestProjectsListFeaturedSet(t *testing.T) {
	w := httptest.NewRecorder()
	handler.ProjectsList(w, httptest.NewRequest(http.MethodGet, "/projects", nil))
	featured, _, found := strings.Cut(w.Body.String(), "Additional work")
	assert.True(t, found, "the page has an Additional work section after the featured one")

	var got []string
	for _, m := range regexp.MustCompile(`aria-label="View [^"]+ case study"`).FindAllString(featured, -1) {
		got = append(got, strings.TrimSuffix(strings.TrimPrefix(m, `aria-label="View `), ` case study"`))
	}
	assert.Equal(t, []string{
		"Norviq", "Rumosol", "Lugarly", "LuminaVault", "Aaru Media Manager",
		"ScanItNow", "Evenwatch", "Tattoo Platform", "The Last Light", "Fandemic",
	}, got)
}

func TestProjectDetail(t *testing.T) {
	tests := []struct {
		name string
		slug string
		want int
	}{
		{"known slug", "norviq", http.StatusOK},
		{"luminavault branded", "luminavault", http.StatusOK},
		{"rumosol case study", "rumosol", http.StatusOK},
		{"lugarly case study", "lugarly", http.StatusOK},
		{"aaru case study", "aaru", http.StatusOK},
		{"scanitnow case study", "scanitnow", http.StatusOK},
		{"postitheka case study", "postitheka", http.StatusOK},
		{"evenwatch case study", "evenwatch", http.StatusOK},
		{"tattoo platform case study", "tattoo-platform", http.StatusOK},
		{"goknox", "goknox", http.StatusOK},
		{"the last light case study", "the-last-light", http.StatusOK},
		{"seshat removed", "seshat", http.StatusNotFound},
		{"skyvisor removed", "skyvisor", http.StatusNotFound},
		{"feeds", "feeds", http.StatusOK},
		{"go-utils", "go-utils", http.StatusOK},
		{"unknown slug", "does-not-exist", http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest("GET", "/projects/"+tt.slug, nil)
			r.SetPathValue("slug", tt.slug)
			w := httptest.NewRecorder()
			handler.ProjectDetail(w, r)
			assert.Equal(t, tt.want, w.Code)
			if tt.slug == "norviq" {
				assert.Contains(t, w.Body.String(), `href="`+norviqWebsiteURL+`"`)
				assert.Contains(t, w.Body.String(), `href="`+norviqAppStoreURL+`"`)
			}
			if tt.slug == "rumosol" {
				body := w.Body.String()
				assert.Contains(t, body, `href="`+rumosolWebsiteURL+`"`)
				assert.Contains(t, body, `href="`+rumosolAppStoreURL+`"`)
				assert.Contains(t, body, "/assets/static/projects/rumosol/landing.webp")
				assert.Contains(t, body, "one coach, one memory")
			}
			if tt.slug == "lugarly" {
				body := w.Body.String()
				assert.Contains(t, body, `href="`+lugarlyWebsiteURL+`"`)
				assert.Contains(t, body, `href="`+lugarlyAppStoreURL+`"`)
				assert.Contains(t, body, "/assets/static/projects/lugarly/landing.webp")
				assert.Contains(t, body, "trip you can keep")
			}
			if tt.slug == "aaru" {
				body := w.Body.String()
				assert.Contains(t, body, `href="https://aaruapp.com"`)
				assert.Contains(t, body, `href="`+aaruAppStoreURL+`"`)
				assert.Contains(t, body, "One private shelf")
			}
			if tt.slug == "scanitnow" {
				assert.Contains(t, w.Body.String(), "/assets/static/projects/scanitnow/store-01.webp")
			}
			if tt.slug == "postitheka" {
				body := w.Body.String()
				assert.Contains(t, body, "write once, choose the destinations")
				assert.Contains(t, body, "/assets/static/projects/postitheka-icon.webp")
				assert.Contains(t, body, `href="https://postitheka.facorreia.com"`)
				assert.NotContains(t, body, "not deployed")
			}
			if tt.slug == "goknox" {
				body := w.Body.String()
				assert.Contains(t, body, `href="https://github.com/FACorreiaa/go-knox"`)
				assert.Contains(t, body, "Nothing registers itself")
			}
			if tt.slug == "the-last-light" {
				assert.Contains(t, w.Body.String(), "Checked against the original")
			}
			if tt.slug == "feeds" {
				assert.Contains(t, w.Body.String(), `href="https://github.com/FACorreiaa/FCFeeds"`)
			}
			if tt.slug == "go-utils" {
				assert.Contains(t, w.Body.String(), `href="https://github.com/FACorreiaa/go-utils"`)
			}
			if tt.slug == "evenwatch" {
				assert.Contains(t, w.Body.String(), "One map, many sources")
				assert.Contains(t, w.Body.String(), "does not replace national emergency services")
				assert.Contains(t, w.Body.String(), `href="https://evenwatch.facorreia.com"`)
				assert.Contains(t, w.Body.String(), `href="`+evenwatchAppStoreURL+`"`)
				assert.Regexp(t, websiteButton, w.Body.String())
			}
			if tt.slug == "tattoo-platform" {
				body := w.Body.String()
				assert.Contains(t, body, "VIP clients, with the reasons")
				assert.Contains(t, body, "One studio never sees another")
				// Not deployed: the page must not link to a site that is not up.
				assert.NotContains(t, body, "betastudio")
			}
			if tt.slug == "luminavault" {
				body := w.Body.String()
				assert.Contains(t, body, `href="`+luminaWebsiteURL+`"`)
				assert.Contains(t, body, `href="`+luminaTestFlightURL+`"`)
				assert.Contains(t, body, "Open the web app")
				assert.Contains(t, body, "Join on TestFlight")
				assert.NotContains(t, body, "TestFlight Waitlist")
				assert.NotContains(t, body, "No web app")
			}
		})
	}
}

func TestNorviqProductPage(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /projects/{slug}", handler.ProjectDetail)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/projects/norviq", nil))
	assert.Equal(t, http.StatusOK, w.Code)
	body := w.Body.String()
	assert.Contains(t, body, "Nothing slips past.")
	assert.Contains(t, body, `id="screenshots"`)
	assert.Contains(t, body, "/assets/static/projects/norviq/home.webp")
	assert.Contains(t, body, `href="/privacy/norviq"`)
	assert.Contains(t, body, `href="/terms/norviq"`)
	assert.Contains(t, body, `href="/support/norviq"`)
	assert.Contains(t, body, `href="`+norviqAppStoreURL+`"`)
}

// Every live product with an MCP server shows the connector section on its
// detail page, including the hand-built Norviq and LuminaVault pages, with
// the exact endpoint and the setup message, and never a key prefix.
func TestProjectDetailShowsConnector(t *testing.T) {
	cases := []struct{ slug, name, mcpURL, guideURL string }{
		{"norviq", "Norviq", "https://mcp.norviq.org/mcp", "https://norviq.org/mcp"},
		{"rumosol", "Rumosol", "https://kheprios.com/mcp", "https://rumosol.com/connect"},
		{"lugarly", "Lugarly", "https://api.lociai.fyi/mcp", "https://lugarly.com/mcp"},
		{"luminavault", "LuminaVault", "https://api.luminavault.fyi/v1/mcp", "https://app.luminavault.fyi/connect"},
		{"aaru", "Aaru", "https://api.aaruapp.com/v1/mcp", "https://aaruapp.com/mcp"},
		{"postitheka", "Postitheka", "https://postitheka.facorreia.com/v1/mcp", "https://postitheka.facorreia.com/connect/"},
	}
	for _, c := range cases {
		t.Run(c.slug, func(t *testing.T) {
			r := httptest.NewRequest("GET", "/projects/"+c.slug, nil)
			r.SetPathValue("slug", c.slug)
			w := httptest.NewRecorder()
			handler.ProjectDetail(w, r)
			assert.Equal(t, http.StatusOK, w.Code)
			body := w.Body.String()
			assert.Contains(t, body, "Connect your AI assistant")
			assert.Contains(t, body, "Create a custom connector named "+c.name+". It is a remote MCP server using streamable HTTP at "+c.mcpURL+".")
			assert.Contains(t, body, "secure credential prompt")
			assert.Contains(t, body, `href="`+c.guideURL+`"`)
			for _, prefix := range []string{"lv_", "nvq_pat_", "nk_", "loci_sk_", "aaru_mcp_", "pst_mcp_"} {
				assert.NotContains(t, body, prefix, "a setup message must never carry a key")
			}
		})
	}
}

func TestProjectDetailWithoutConnectorHasNoSection(t *testing.T) {
	r := httptest.NewRequest("GET", "/projects/scanitnow", nil)
	r.SetPathValue("slug", "scanitnow")
	w := httptest.NewRecorder()
	handler.ProjectDetail(w, r)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.NotContains(t, w.Body.String(), "Connect your AI assistant")
}

// Khepri became Rumosol, Loci Lugarly and Aegis Terra Evenwatch; their old pages were shared
// and indexed, so they must keep redirecting for good.
func TestProjectDetailRedirectsRenamedProducts(t *testing.T) {
	for old, current := range map[string]string{"khepri": "rumosol", "loci": "lugarly", "aegis-terra": "evenwatch"} {
		t.Run(old, func(t *testing.T) {
			r := httptest.NewRequest("GET", "/projects/"+old, nil)
			r.SetPathValue("slug", old)
			w := httptest.NewRecorder()
			handler.ProjectDetail(w, r)
			assert.Equal(t, http.StatusMovedPermanently, w.Code)
			assert.Equal(t, "/projects/"+current, w.Header().Get("Location"))
		})
	}
}

// Headings go down one level at a time. A plain case study has no section
// heading above its feature list, so the titles are h2 there; Norviq's sit under
// "What Norviq does" and stay h3.
func TestProjectDetailHeadingOrder(t *testing.T) {
	level := regexp.MustCompile(`<h([1-6])`)
	for _, slug := range []string{"evenwatch", "tattoo-platform", "norviq", "luminavault", "go-utils"} {
		r := httptest.NewRequest(http.MethodGet, "/projects/"+slug, nil)
		r.SetPathValue("slug", slug)
		w := httptest.NewRecorder()
		handler.ProjectDetail(w, r)
		main, _, _ := strings.Cut(w.Body.String(), "</main>")
		last := 0
		for _, m := range level.FindAllStringSubmatch(main, -1) {
			n := int(m[1][0] - '0')
			assert.LessOrEqual(t, n, last+1, "%s: h%d follows h%d", slug, n, last)
			last = n
		}
	}
}

// The screenshot strip scrolls sideways, so it has to take focus for the arrow
// keys to move it.
func TestProjectGalleryIsKeyboardReachable(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/projects/norviq", nil)
	r.SetPathValue("slug", "norviq")
	w := httptest.NewRecorder()
	handler.ProjectDetail(w, r)
	assert.Contains(t, w.Body.String(), `<div tabindex="0" role="group" aria-label="iPhone screenshots, scrolls sideways"`)
}
