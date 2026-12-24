package pages

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	"myapp/internal/db"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func renderDashboard(t *testing.T, leads []db.ProposalLead, posts []db.ListBlogPostsRow) string {
	t.Helper()
	var sb strings.Builder
	require.NoError(t, Dashboard(leads, posts).Render(context.Background(), &sb))
	return sb.String()
}

func TestDashboardShowsTheWholeLead(t *testing.T) {
	body := renderDashboard(t, []db.ProposalLead{{
		Name: "Ana", Email: "ana@example.com", ProjectType: "Web App",
		Company: sql.NullString{String: "Example Ltd", Valid: true},
		Details: "First line\n<script>alert(1)</script>", CreatedAt: "2026-12-19 10:00:00",
	}}, nil)
	for _, want := range []string{"Ana", `href="mailto:ana@example.com"`, "Example Ltd", "Web App", "First line\n&lt;script&gt;", "2026-12-19"} {
		assert.Contains(t, body, want)
	}
	assert.NotContains(t, body, "10:00:00")
	assert.NotContains(t, body, "Budget", "a field left empty is not shown")
}

func TestDashboardLinksToEveryPostsEditor(t *testing.T) {
	body := renderDashboard(t, nil, []db.ListBlogPostsRow{{Slug: "one", Title: "One"}, {Slug: "two", Title: "Two"}})
	assert.Contains(t, body, `href="/admin/blog/one/edit"`)
	assert.Contains(t, body, `href="/admin/blog/two/edit"`)
	assert.Contains(t, body, `href="/admin/blog/new"`)
}

func TestDashboardAsksBeforeDeletingALead(t *testing.T) {
	body := renderDashboard(t, []db.ProposalLead{{ID: "a1", Name: "Ana"}, {ID: "b2", Name: "Rui"}}, nil)
	assert.Contains(t, body, `method="POST" action="/admin/leads/a1/delete"`)
	assert.Contains(t, body, `method="POST" action="/admin/leads/b2/delete"`)
	assert.Contains(t, body, "This cannot be undone.")
	assert.NotContains(t, body, "<details open", "the delete step stays closed until asked for")
}
