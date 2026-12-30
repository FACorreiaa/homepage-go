package handler

import (
	"context"
	"log/slog"
	"net/http"

	"myapp/assets"
	"myapp/internal/db"
	"myapp/internal/model"
	"myapp/internal/service"
	"myapp/ui/pages"
)

// homeFeaturedWork is the case studies the landing page carries before handing
// off to /projects, in the order they appear: three live products, each with a
// real screenshot of it. Norviq is not among them because it is the product on
// the stage directly above, and the page says each thing once. Each slug must
// be Featured in allProjects; a test checks it.
var homeFeaturedWork = []struct{ slug, shot, alt string }{
	{"rumosol", "static/home/card-rumosol.webp", "Rumosol training: a barbell squat shown as load on each muscle group"},
	{"lugarly", "static/home/card-lugarly.webp", "Lugarly on the web: plan a trip in one sentence, beside a day route on iPhone"},
	{"luminavault", "static/home/card-luminavault.webp", "LuminaVault on the web: the landing page above a wall of saved notes"},
}

// homeLatestPosts is how many posts the landing page lists before handing off
// to /blog.
const homeLatestPosts = 3

// BlogLister is the one query the landing page needs. *db.Queries satisfies it.
type BlogLister interface {
	ListBlogPosts(ctx context.Context) ([]db.ListBlogPostsRow, error)
}

type HomeHandler struct {
	Tracker *service.VisitTracker
	// Posts is optional. Without it, or when its query fails, the page links
	// to the blog and lists nothing.
	Posts BlogLister
}

func (h *HomeHandler) Show(w http.ResponseWriter, r *http.Request) {
	if err := pages.Home(h.Tracker.Snapshot(r.Context()), homeFeatured(), h.latestPosts(r.Context())).Render(r.Context(), w); err != nil {
		http.Error(w, "Failed to render page", http.StatusInternalServerError)
	}
}

// latestPosts returns the newest posts, newest first. The blog is not what the
// landing page is for, so a failed query costs the list and nothing else.
func (h *HomeHandler) latestPosts(ctx context.Context) []db.ListBlogPostsRow {
	if h.Posts == nil {
		return nil
	}
	posts, err := h.Posts.ListBlogPosts(ctx)
	if err != nil {
		slog.WarnContext(ctx, "home: latest posts unavailable", "err", err)
		return nil
	}
	if len(posts) > homeLatestPosts {
		posts = posts[:homeLatestPosts]
	}
	return posts
}

// homeFeatured reuses the single project list defined in projects.go rather
// than keeping a second copy in sync. A slug that is missing or not Featured
// is skipped, so the page never shows a project /projects does not feature.
func homeFeatured() []model.ProjectItem {
	out := make([]model.ProjectItem, 0, len(homeFeaturedWork))
	for _, w := range homeFeaturedWork {
		if p, ok := projectBySlug(w.slug); ok && p.Featured {
			p.CardShot = model.GalleryShot{Src: assets.URL(w.shot), Alt: w.alt}
			out = append(out, p)
		}
	}
	return out
}
