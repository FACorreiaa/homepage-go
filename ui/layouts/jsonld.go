package layouts

import (
	"encoding/json"
	"strings"
	"time"
)

// JSON-LD helpers. Always built via encoding/json so free-text titles never break out of the script tag.

const personID = siteBaseURL + "/#person"

// BlogPostURL is a post's public address, whatever host serves the page.
func BlogPostURL(slug string) string {
	return siteBaseURL + "/blog/" + slug
}

// BlogPostJSONLD returns BlogPosting + BreadcrumbList for a blog detail page.
func BlogPostJSONLD(slug, title, summary, category, date, updatedAt, imageURL string) string {
	pageURL := BlogPostURL(slug)
	published := parseDateISO(date)
	modified := parseDateISO(updatedAt)
	if modified == "" {
		modified = published
	}
	if published == "" {
		published = modified
	}
	if imageURL == "" {
		imageURL = absoluteAssetURL("")
	}

	graph := []map[string]any{
		{
			"@type":               "BlogPosting",
			"@id":                 pageURL + "#article",
			"headline":            title,
			"description":         summary,
			"datePublished":       published,
			"dateModified":        modified,
			"inLanguage":          "en",
			"isAccessibleForFree": true,
			"mainEntityOfPage": map[string]any{
				"@type": "WebPage",
				"@id":   pageURL,
			},
			"url":   pageURL,
			"image": []string{imageURL},
			"author": map[string]any{
				"@id": personID,
			},
			"publisher": map[string]any{
				"@id": personID,
			},
		},
		breadcrumbList([]breadcrumbItem{
			{Name: "Home", URL: siteBaseURL + "/"},
			{Name: "Blog", URL: siteBaseURL + "/blog"},
			{Name: title, URL: pageURL},
		}),
	}
	if category != "" {
		graph[0]["articleSection"] = category
	}
	return scriptTag(map[string]any{
		"@context": "https://schema.org",
		"@graph":   graph,
	})
}

// ProjectJSONLD returns a CreativeWork page entity + BreadcrumbList for a project detail page.
// CreativeWork avoids SoftwareApplication's required Offer shape for portfolio pieces.
func ProjectJSONLD(slug, title, description, imageURL string) string {
	pageURL := siteBaseURL + "/projects/" + slug
	imageURL = absoluteAssetURL(imageURL)

	graph := []map[string]any{
		{
			"@type":       "CreativeWork",
			"@id":         pageURL + "#work",
			"name":        title,
			"description": description,
			"url":         pageURL,
			"image":       imageURL,
			"inLanguage":  "en",
			"author": map[string]any{
				"@id": personID,
			},
			"creator": map[string]any{
				"@id": personID,
			},
			"mainEntityOfPage": map[string]any{
				"@type": "WebPage",
				"@id":   pageURL,
			},
		},
		breadcrumbList([]breadcrumbItem{
			{Name: "Home", URL: siteBaseURL + "/"},
			{Name: "Projects", URL: siteBaseURL + "/projects"},
			{Name: title, URL: pageURL},
		}),
	}
	return scriptTag(map[string]any{
		"@context": "https://schema.org",
		"@graph":   graph,
	})
}

type breadcrumbItem struct {
	Name string
	URL  string
}

// FAQItem is one question already shown on a page. JSON-LD must not invent Q&A.
type FAQItem struct {
	Question string
	Answer   string
}

// FAQPageJSONLD emits a FAQPage block for a public path (e.g. "/projects/norviq").
func FAQPageJSONLD(path string, items []FAQItem) string {
	if len(items) == 0 {
		return ""
	}
	pageURL := siteBaseURL + path
	entities := make([]map[string]any, 0, len(items))
	for _, it := range items {
		entities = append(entities, map[string]any{
			"@type": "Question",
			"name":  it.Question,
			"acceptedAnswer": map[string]any{
				"@type": "Answer",
				"text":  it.Answer,
			},
		})
	}
	return scriptTag(map[string]any{
		"@context":   "https://schema.org",
		"@type":      "FAQPage",
		"@id":        pageURL + "#faq",
		"url":        pageURL,
		"mainEntity": entities,
	})
}

// SiteGraphJSONLD is the site-wide Person / WebSite / ProfessionalService graph.
func SiteGraphJSONLD() string {
	og := absoluteAssetURL("")
	return scriptTag(map[string]any{
		"@context": "https://schema.org",
		"@graph": []any{
			map[string]any{
				"@type":         "WebSite",
				"@id":           siteBaseURL + "/#website",
				"url":           siteBaseURL + "/",
				"name":          "Fernando Correia Software Studio",
				"alternateName": []string{"FC2S", "FC Software Studio"},
				"description":   "Portugal-based product engineering studio. Go backends, SwiftUI iOS apps, Kubernetes production systems.",
				"inLanguage":    "en",
				"publisher":     map[string]any{"@id": personID},
				"image":         og,
			},
			map[string]any{
				"@type":      "Person",
				"@id":        personID,
				"name":       "Fernando Correia",
				"url":        siteBaseURL + "/",
				"jobTitle":   "Software Engineer",
				"image":      og,
				"address":    map[string]any{"@type": "PostalAddress", "addressLocality": "Porto", "addressCountry": "PT"},
				"sameAs":     []string{"https://github.com/FACorreiaa", "https://www.linkedin.com/in/fernando-correia-ab018079/"},
				"knowsAbout": []string{"Go", "Swift", "SwiftUI", "Kubernetes", "product engineering", "backend systems"},
			},
			map[string]any{
				"@type":             "ProfessionalService",
				"@id":               siteBaseURL + "/#studio",
				"name":              "Fernando Correia Software Studio",
				"alternateName":     []string{"FC2S", "FC Software Studio"},
				"url":               siteBaseURL + "/",
				"image":             og,
				"areaServed":        "Worldwide",
				"availableLanguage": []string{"en", "pt"},
				"founder":           map[string]any{"@id": personID},
			},
		},
	})
}

func breadcrumbList(items []breadcrumbItem) map[string]any {
	elements := make([]map[string]any, 0, len(items))
	for i, it := range items {
		elements = append(elements, map[string]any{
			"@type":    "ListItem",
			"position": i + 1,
			"name":     it.Name,
			"item":     it.URL,
		})
	}
	return map[string]any{
		"@type":           "BreadcrumbList",
		"itemListElement": elements,
	}
}

func scriptTag(payload any) string {
	b, err := json.Marshal(payload)
	if err != nil {
		return ""
	}
	return `<script type="application/ld+json">` + string(b) + `</script>`
}

// ParseBlogLastMod returns YYYY-MM-DD for sitemap lastmod, preferring updatedAt then date.
func ParseBlogLastMod(updatedAt, date string) string {
	if s := parseDateISO(updatedAt); s != "" {
		if len(s) >= 10 {
			return s[:10]
		}
		return s
	}
	if s := parseDateISO(date); s != "" {
		if len(s) >= 10 {
			return s[:10]
		}
		return s
	}
	return ""
}

func parseDateISO(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	// Already date-only.
	if len(raw) == 10 && raw[4] == '-' && raw[7] == '-' {
		if _, err := time.Parse("2006-01-02", raw); err == nil {
			return raw
		}
	}
	layouts := []string{
		time.RFC3339,
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05Z07:00",
		"2006-01-02T15:04:05",
		"2006-01-02",
		"January 2, 2006",
		"Jan 2, 2006",
		"2 January 2006",
		"02 Jan 2006",
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, raw); err == nil {
			return t.UTC().Format("2006-01-02")
		}
	}
	// SQLite datetime sometimes has no timezone; try local wall clock as UTC date.
	if t, err := time.ParseInLocation("2006-01-02 15:04:05", raw, time.UTC); err == nil {
		return t.Format("2006-01-02")
	}
	return ""
}
