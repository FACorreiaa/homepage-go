package handler

import (
	"context"
	"encoding/xml"
	"net/http"
	"strings"
	"time"

	"myapp/internal/model"

	"myapp/internal/db"
	"myapp/internal/service"
	"myapp/ui/layouts"
)

const siteBase = "https://facorreia.com"

func RobotsTxt(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	_, _ = w.Write([]byte(
		"User-agent: *\n" +
			"Allow: /\n" +
			"Disallow: /admin/\n" +
			"Disallow: /api/\n" +
			"Disallow: /book-call\n" +
			"\n" +
			"Sitemap: " + siteBase + "/sitemap.xml\n" +
			"# Studio summary for AI crawlers: " + siteBase + "/llms.txt\n",
	))
}

func LLMsTxt(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	_, _ = w.Write([]byte(
		"# Fernando Correia Software Studio (FC2S)\n\n" +
			"Portugal-based solo engineer. Design, build, ship, and operate product systems: SwiftUI on iOS, Go on the server, Kubernetes in production.\n\n" +
			"- Website: https://facorreia.com/\n" +
			"- Projects: https://facorreia.com/projects\n" +
			"- Curriculum: https://facorreia.com/curriculum\n" +
			"- Blog: https://facorreia.com/blog\n" +
			"- Proposal: https://facorreia.com/proposal\n" +
			"- GitHub: https://github.com/FACorreiaa\n" +
			"- LinkedIn: https://www.linkedin.com/in/fernando-correia-ab018079/\n\n" +
			"Live products: Norviq (https://norviq.org, https://facorreia.com/projects/norviq), Rumosol (https://rumosol.com, https://facorreia.com/projects/rumosol), Lugarly (https://lugarly.com, https://facorreia.com/projects/lugarly), LuminaVault (https://app.luminavault.fyi, https://facorreia.com/projects/luminavault), Aaru Media Manager (https://aaruapp.com, https://apps.apple.com/pt/app/aaru-media-manager/id6821299076?l=en-GB, https://facorreia.com/projects/aaru), Evenwatch (https://evenwatch.facorreia.com, https://apps.apple.com/pt/app/evenwatch/id6848247139?l=en-GB, https://facorreia.com/projects/evenwatch), Postitheka (https://postitheka.facorreia.com, https://facorreia.com/projects/postitheka), and client delivery listed on /projects.\n" +
			connectorsLLMs(),
	))
}

// connectorsLLMs lists the products' remote MCP servers for AI crawlers,
// straight from allProjects so it cannot drift from the detail pages.
func connectorsLLMs() string {
	var b strings.Builder
	for _, p := range allProjects {
		if !p.Connector.Enabled() {
			continue
		}
		if b.Len() == 0 {
			b.WriteString("\nAI assistant connectors (remote MCP over streamable HTTP, header \"Authorization: Bearer <key>\", key created in each product's settings):\n")
		}
		b.WriteString("- " + p.Connector.Name + ": " + p.Connector.MCPURL)
		if p.Connector.GuideURL != "" {
			b.WriteString(" (setup guide: " + p.Connector.GuideURL + ")")
		}
		b.WriteString("\n")
	}
	return b.String()
}

type sitemapURL struct {
	Loc        string  `xml:"loc"`
	LastMod    string  `xml:"lastmod,omitempty"`
	ChangeFreq string  `xml:"changefreq,omitempty"`
	Priority   float32 `xml:"priority,omitempty"`
}

type urlSet struct {
	XMLName xml.Name     `xml:"urlset"`
	Xmlns   string       `xml:"xmlns,attr"`
	URLs    []sitemapURL `xml:"url"`
}

type SitemapHandler struct {
	Q     *db.Queries
	Store *service.BookmarkStore
}

func (h *SitemapHandler) Serve(w http.ResponseWriter, r *http.Request) {
	set := urlSet{Xmlns: "http://www.sitemaps.org/schemas/sitemap/0.9"}
	today := time.Now().UTC().Format("2006-01-02")

	type staticPage struct {
		path     string
		freq     string
		priority float32
	}
	statics := []staticPage{
		{"/", "weekly", 1.0},
		{"/projects", "weekly", 0.9},
		{"/about", "monthly", 0.8},
		{"/curriculum", "monthly", 0.8},
		{"/stack", "monthly", 0.6},
		{"/blog", "weekly", 0.8},
		{"/proposal", "monthly", 0.7},
		{"/stats", "daily", 0.4},
	}
	for _, p := range statics {
		set.URLs = append(set.URLs, sitemapURL{
			Loc: siteBase + p.path, LastMod: today, ChangeFreq: p.freq, Priority: p.priority,
		})
	}
	for _, p := range allProjects {
		set.URLs = append(set.URLs, sitemapURL{
			Loc: siteBase + "/projects/" + p.Slug, LastMod: today, ChangeFreq: "monthly", Priority: 0.7,
		})
	}
	for _, a := range model.LegalApps() {
		for _, path := range []string{"/support/", "/privacy/", "/terms/"} {
			set.URLs = append(set.URLs, sitemapURL{
				Loc: siteBase + path + a.Slug, LastMod: today, ChangeFreq: "yearly", Priority: 0.3,
			})
		}
	}
	if h.Q != nil {
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		if posts, err := h.Q.ListBlogPosts(ctx); err == nil {
			for _, b := range posts {
				lastMod := today
				// Prefer SQLite updated_at, then the editorial date field.
				if lm := layouts.ParseBlogLastMod(b.UpdatedAt, b.Date); lm != "" {
					lastMod = lm
				}
				set.URLs = append(set.URLs, sitemapURL{
					Loc:        siteBase + "/blog/" + b.Slug,
					LastMod:    lastMod,
					ChangeFreq: "monthly",
					Priority:   0.6,
				})
			}
		}
	}
	if h.Store != nil {
		idx := h.Store.Index()
		// Like the site's own links, list the page only when it has notes.
		if len(idx.Files) > 0 {
			set.URLs = append(set.URLs, sitemapURL{
				Loc: siteBase + "/bookmarks", LastMod: today, ChangeFreq: "weekly", Priority: 0.6,
			})
		}
		for i := range idx.Files {
			f := &idx.Files[i]
			set.URLs = append(set.URLs, sitemapURL{
				Loc: siteBase + "/bookmarks/" + f.Slug, LastMod: f.Date.Format("2006-01-02"),
				ChangeFreq: "monthly", Priority: 0.4,
			})
		}
	}

	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	_, _ = w.Write([]byte(xml.Header))
	_ = xml.NewEncoder(w).Encode(set)
}
