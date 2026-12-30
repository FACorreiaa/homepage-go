package handler

import (
	"net/http"

	"myapp/internal/db"
	"myapp/ui/pages"
)

type BlogHandler struct {
	Q *db.Queries
}

func (h *BlogHandler) List(w http.ResponseWriter, r *http.Request) {
	posts, err := h.Q.ListBlogPosts(r.Context())
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	if err := pages.BlogList(posts).Render(r.Context(), w); err != nil {
		http.Error(w, "Failed to render page", http.StatusInternalServerError)
	}
}

func (h *BlogHandler) Post(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	post, err := h.Q.GetBlogPostBySlug(r.Context(), slug)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	body, err := renderMarkdown(post.Body)
	if err != nil {
		http.Error(w, "render error", http.StatusInternalServerError)
		return
	}
	if err := pages.BlogPost(post, body).Render(r.Context(), w); err != nil {
		http.Error(w, "Failed to render page", http.StatusInternalServerError)
	}
}
