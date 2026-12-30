package handler

// ProjectSlugs is every project on the site, for tests outside the package.
func ProjectSlugs() []string {
	out := make([]string, 0, len(allProjects))
	for _, p := range allProjects {
		out = append(out, p.Slug)
	}
	return out
}
