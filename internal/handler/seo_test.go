package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"myapp/internal/service"
)

func TestRobotsListsLLMsTxt(t *testing.T) {
	rec := httptest.NewRecorder()
	RobotsTxt(rec, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/robots.txt", nil))
	body := rec.Body.String()
	for _, want := range []string{"Sitemap: https://facorreia.com/sitemap.xml", "llms.txt"} {
		if !strings.Contains(body, want) {
			t.Fatalf("robots.txt missing %q:\n%s", want, body)
		}
	}
}

func TestLLMsTxt(t *testing.T) {
	rec := httptest.NewRecorder()
	LLMsTxt(rec, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/llms.txt", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/plain") {
		t.Fatalf("content type %q", ct)
	}
	body := rec.Body.String()
	for _, want := range []string{
		"# Fernando Correia Software Studio",
		"https://facorreia.com/",
		"linkedin.com/in/fernando-correia",
		"norviq.org",
		"rumosol.com",
		"lugarly.com",
		"app.luminavault.fyi",
		"AI assistant connectors",
		"- Norviq: https://mcp.norviq.org/mcp (setup guide: https://norviq.org/mcp)",
		"- Rumosol: https://kheprios.com/mcp",
		"- Lugarly: https://api.lociai.fyi/mcp",
		"- LuminaVault: https://api.luminavault.fyi/v1/mcp",
		"- Aaru: https://api.aaruapp.com/v1/mcp",
		"- Postitheka: https://postitheka.facorreia.com/v1/mcp",
		"Evenwatch (https://evenwatch.facorreia.com, https://apps.apple.com/pt/app/evenwatch/id6848247139?l=en-GB, https://facorreia.com/projects/evenwatch)",
		"Postitheka (https://postitheka.facorreia.com",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("llms.txt missing %q:\n%s", want, body)
		}
	}
}

func TestSitemapListsBookmarksOnlyWithNotes(t *testing.T) {
	const page = "<loc>https://facorreia.com/bookmarks</loc>"
	for _, tc := range []struct {
		name  string
		vault fstest.MapFS
		want  bool
	}{
		{"empty vault", fstest.MapFS{}, false},
		{"one note", fstest.MapFS{"raw/Go/note.md": {Data: []byte("A note.")}}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := &SitemapHandler{Store: service.NewBookmarkStore(tc.vault)}
			rec := httptest.NewRecorder()
			h.Serve(rec, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/sitemap.xml", nil))
			body := rec.Body.String()
			if got := strings.Contains(body, page); got != tc.want {
				t.Fatalf("bookmarks page listed = %v, want %v:\n%s", got, tc.want, body)
			}
			if got := strings.Contains(body, "https://facorreia.com/bookmarks/"); got != tc.want {
				t.Fatalf("note listed = %v, want %v:\n%s", got, tc.want, body)
			}
			if !strings.Contains(body, "<loc>https://facorreia.com/blog</loc>") {
				t.Fatalf("sitemap lost /blog:\n%s", body)
			}
		})
	}
}
