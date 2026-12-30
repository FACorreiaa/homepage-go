package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"myapp/internal/model"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func findTool(t *testing.T, sections []model.StackSection, name string) model.StackTool {
	t.Helper()
	for _, sec := range sections {
		for _, tool := range sec.Tools {
			if tool.Name == name {
				return tool
			}
		}
	}
	require.Failf(t, "tool not listed", "%s is not on /stack", name)
	return model.StackTool{}
}

func slugs(tool model.StackTool) []string {
	out := make([]string, 0, len(tool.Projects))
	for _, p := range tool.Projects {
		out = append(out, p.Slug)
	}
	return out
}

// The evidence on /stack is worked out from the project data. These are the
// ways that could go wrong: a name matching part of another, an alias being
// missed, a project counted twice, and a tool nobody uses being dropped.
func TestStackEvidence(t *testing.T) {
	projects := []model.ProjectItem{
		{Slug: "api", Title: "API", Tags: []string{"Go", "Postgres", "REST API"}},
		{Slug: "game", Title: "Game", Tags: []string{"Godot 4", "GDScript"}},
		{Slug: "app", Title: "App", Tags: []string{"React Native", "TypeScript"}},
		{Slug: "web", Title: "Web", Tags: []string{"react", "PostgreSQL"}},
		{Slug: "studio", Title: "Studio", Tags: []string{"Go"}},
	}
	builtWith := func(p model.ProjectItem) []string {
		if p.Slug == "studio" {
			return []string{"Go", "PostgreSQL RLS", "OpenAPI", "Tailwind"}
		}
		return p.Tags
	}
	sections := stackEvidence(projects, builtWith)

	assert.Equal(t, []string{"api", "studio"}, slugs(findTool(t, sections, "Go")), "Go is not Godot, and a project counts once")
	assert.Equal(t, []string{"web"}, slugs(findTool(t, sections, "React")), "React is not React Native, whatever the case")
	assert.Equal(t, []string{"app"}, slugs(findTool(t, sections, "React Native")))
	assert.Equal(t, []string{"api", "web", "studio"}, slugs(findTool(t, sections, "PostgreSQL")), "aliases count, in project order")
	assert.Equal(t, []string{"api", "studio"}, slugs(findTool(t, sections, "REST")))
	assert.Equal(t, []string{"studio"}, slugs(findTool(t, sections, "Tailwind CSS")), "the case study's list counts as well as the card's")

	figma := findTool(t, sections, "Figma")
	assert.Empty(t, figma.Projects, "a tool without a project stays listed, with nothing behind it")

	var backend model.StackSection
	for _, sec := range sections {
		if sec.Title == "Backend" {
			backend = sec
		}
	}
	proven := backend.Proven()
	require.Len(t, proven, 2)
	assert.Equal(t, "Go", proven[0].Name, "most used first")
	assert.Equal(t, "TypeScript", proven[1].Name)
	assert.Equal(t, []string{"Vapor", "Hummingbird", "C#"}, backend.Unproven())
}

// The same rules against the real list.
func TestStackEvidenceFromTheProjects(t *testing.T) {
	sections := stackEvidence(allProjects, func(p model.ProjectItem) []string { return detailFor(p).TechStack })

	goProjects := slugs(findTool(t, sections, "Go"))
	assert.Contains(t, goProjects, "norviq")
	assert.NotContains(t, goProjects, "the-last-light", "a Godot game is not a Go project")
	assert.NotContains(t, slugs(findTool(t, sections, "React")), "social-learning-platform", "React Native is its own line")
	assert.Contains(t, slugs(findTool(t, sections, "React Native")), "social-learning-platform")
	assert.Contains(t, slugs(findTool(t, sections, "PostgreSQL")), "financial-services-platform", `tagged "Postgres"`)

	for _, sec := range sections {
		for _, tool := range sec.Tools {
			for _, p := range tool.Projects {
				_, ok := projectBySlug(p.Slug)
				assert.True(t, ok, "%s links to a project that does not exist: %s", tool.Name, p.Slug)
			}
		}
	}
}

// The page shows the evidence and no self-assessment.
func TestStackPage(t *testing.T) {
	w := httptest.NewRecorder()
	Stack(w, httptest.NewRequest(http.MethodGet, "/stack", nil))
	require.Equal(t, http.StatusOK, w.Code)
	body := w.Body.String()

	assert.NotContains(t, body, ">Expert<")
	assert.NotContains(t, body, ">Strong<")
	assert.Contains(t, body, `href="/projects/norviq"`)
	assert.Contains(t, body, "Without a project on this site:")
	for _, name := range []string{"Go", "SwiftUI", "PostgreSQL", "Figma", "Hummingbird", "HTML5"} {
		assert.Contains(t, body, name, "every tool is still named")
	}
}
