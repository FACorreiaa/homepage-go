package handler

import (
	"net/http"

	"myapp/assets"
	"myapp/internal/model"
	"myapp/internal/service"
	"myapp/ui/pages"
)

// homeFeaturedWork is the case studies the landing page carries before handing
// off to /projects, in the order they appear: four live products, each with a
// real screenshot of it. Four fills the two-column grid. Each slug must be
// Featured in allProjects; a test checks it.
var homeFeaturedWork = []struct{ slug, shot, alt string }{
	{"norviq", "static/home/card-norviq.webp", "Norviq on iPhone: portfolio, stock metrics, and the monthly report"},
	{"rumosol", "static/home/card-rumosol.webp", "Rumosol training: a barbell squat shown as load on each muscle group"},
	{"lugarly", "static/home/card-lugarly.webp", "Lugarly on the web: plan a trip in one sentence, beside a day route on iPhone"},
	{"luminavault", "static/home/card-luminavault.webp", "LuminaVault on the web: the landing page above a wall of saved notes"},
}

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
	out := make([]model.ProjectItem, 0, len(homeFeaturedWork))
	for _, w := range homeFeaturedWork {
		if p, ok := projectBySlug(w.slug); ok && p.Featured {
			p.CardShot = model.GalleryShot{Src: assets.URL(w.shot), Alt: w.alt}
			out = append(out, p)
		}
	}
	return out
}
