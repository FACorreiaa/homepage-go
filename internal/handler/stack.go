package handler

import (
	"net/http"
	"strings"

	"myapp/internal/model"
	"myapp/ui/pages"
)

// stackTool is one line on /stack. Aliases are the other spellings the project
// data uses for the same tool. A name matches whole or not at all: "Go" must
// not claim a Godot game, nor "React" a React Native app.
type stackTool struct {
	name    string
	aliases []string
}

// stackSections is what /stack lists, and all it lists by hand. Which projects
// stand behind each tool is worked out from allProjects, so the page cannot
// claim more than the case studies show.
var stackSections = []struct {
	title string
	tools []stackTool
}{
	{"Backend", []stackTool{{name: "Go"}, {name: "Vapor"}, {name: "Hummingbird"}, {name: "C#"}, {name: "TypeScript"}}},
	{"Mobile", []stackTool{{name: "SwiftUI"}, {name: "React Native"}}},
	{"Frontend", []stackTool{{name: "React"}, {name: "Angular"}, {name: "HTML5"}, {name: "CSS3"}, {name: "Tailwind CSS", aliases: []string{"Tailwind"}}}},
	{"Databases", []stackTool{{name: "PostgreSQL", aliases: []string{"Postgres", "PostgreSQL RLS"}}, {name: "MSSQL"}, {name: "MongoDB"}, {name: "Redis"}}},
	{"Cloud and APIs", []stackTool{{name: "REST", aliases: []string{"REST API", "OpenAPI"}}, {name: "gRPC"}, {name: "GraphQL"}, {name: "Linux"}}},
	{"DevOps and tools", []stackTool{{name: "Docker"}, {name: "Git"}, {name: "GitHub"}, {name: "GitLab"}, {name: "Figma"}}},
}

// stackEvidence pairs every listed tool with the projects that name it, in
// either the card's tags or the case study's "Built with" list. Projects keep
// the order of the list they came from.
func stackEvidence(projects []model.ProjectItem, builtWith func(model.ProjectItem) []string) []model.StackSection {
	named := make([]map[string]bool, len(projects))
	for i, p := range projects {
		named[i] = make(map[string]bool)
		for _, name := range append(append([]string{}, p.Tags...), builtWith(p)...) {
			named[i][strings.ToLower(strings.TrimSpace(name))] = true
		}
	}

	out := make([]model.StackSection, 0, len(stackSections))
	for _, sec := range stackSections {
		section := model.StackSection{Title: sec.title}
		for _, tool := range sec.tools {
			item := model.StackTool{Name: tool.name}
			for i, p := range projects {
				for _, name := range append([]string{tool.name}, tool.aliases...) {
					if named[i][strings.ToLower(name)] {
						item.Projects = append(item.Projects, model.StackProject{Slug: p.Slug, Title: p.Title})
						break
					}
				}
			}
			section.Tools = append(section.Tools, item)
		}
		out = append(out, section)
	}
	return out
}

func Stack(w http.ResponseWriter, r *http.Request) {
	sections := stackEvidence(allProjects, func(p model.ProjectItem) []string { return detailFor(p).TechStack })
	if err := pages.Stack(sections).Render(r.Context(), w); err != nil {
		http.Error(w, "Failed to render page", http.StatusInternalServerError)
	}
}
