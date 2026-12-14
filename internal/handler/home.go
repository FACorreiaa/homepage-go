package handler

import (
	"net/http"

	"myapp/internal/model"
	"myapp/internal/service"
	"myapp/ui/pages"
)

// homeFeaturedSlugs are the case studies the landing page carries before
// handing off to /projects, in the order they appear. Six: the section is a
// two-column grid, so six fills it without an orphan row. The four live
// products lead; Aegis Terra and Tattoo Platform follow as the work in
// progress. Each slug must be Featured in allProjects; a test checks it.
var homeFeaturedSlugs = []string{"norviq", "khepri", "loci", "luminavault", "aegis-terra", "tattoo-platform"}

type HomeHandler struct {
	Tracker *service.VisitTracker
}

func (h *HomeHandler) Show(w http.ResponseWriter, r *http.Request) {
	if err := pages.Home(h.Tracker.Snapshot(r.Context()), homeFeatured()).Render(r.Context(), w); err != nil {
		http.Error(w, "Failed to render page", http.StatusInternalServerError)
	}
}

// homeFeatured reuses the single project list defined in projects.go rather
// than keeping a second copy in sync. A slug that is missing or not Featured
// is skipped, so the page never shows a project /projects does not feature.
func homeFeatured() []model.ProjectItem {
	out := make([]model.ProjectItem, 0, len(homeFeaturedSlugs))
	for _, slug := range homeFeaturedSlugs {
		if p, ok := projectBySlug(slug); ok && p.Featured {
			out = append(out, p)
		}
	}
	return out
}
