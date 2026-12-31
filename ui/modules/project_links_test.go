package modules

import (
	"context"
	"strings"
	"testing"

	"myapp/internal/model"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProjectLinksListBrowserExtensionsAfterTheApps(t *testing.T) {
	p := model.ProjectItem{
		HasLiveLink:     true,
		LiveLink:        "https://aaruapp.com",
		MacAppStoreLink: "https://apps.apple.com/app/x?platform=mac",
		GithubLink:      "Private",
		BrowserExtensions: []model.DetailLink{
			{Label: "Chrome Web Store", URL: "https://chromewebstore.google.com/detail/x"},
			{Label: "Firefox Add-ons", URL: "https://addons.mozilla.org/firefox/addon/x/"},
		},
	}
	var labels []string
	for _, l := range projectLinks(p) {
		labels = append(labels, l.Label)
	}
	assert.Equal(t, []string{"Website", "Mac App Store", "Chrome Web Store", "Firefox Add-ons"}, labels)

	var lead strings.Builder
	require.NoError(t, ProjectLead(p).Render(context.Background(), &lead))
	assert.Contains(t, lead.String(), `href="https://chromewebstore.google.com/detail/x"`)
	assert.Contains(t, lead.String(), `href="https://addons.mozilla.org/firefox/addon/x/"`)
}

func TestProjectWithoutAnExtensionNamesNoBrowserStore(t *testing.T) {
	p := model.ProjectItem{Slug: "norviq", Title: "Norviq", GithubLink: "Private", AppStoreLink: "https://apps.apple.com/app/x"}
	assert.Len(t, projectLinks(p), 1)

	var lead strings.Builder
	require.NoError(t, ProjectLead(p).Render(context.Background(), &lead))
	assert.NotContains(t, lead.String(), "Chrome Web Store")
	assert.NotContains(t, lead.String(), "Firefox Add-ons")
}
