package modules

import (
	"context"
	"strings"
	"testing"

	"myapp/internal/model"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func renderConnector(t *testing.T, p model.ProjectItem) string {
	t.Helper()
	var sb strings.Builder
	require.NoError(t, ProjectConnector(p).Render(context.Background(), &sb))
	return sb.String()
}

func TestProjectConnectorIsSilentWhenEmpty(t *testing.T) {
	assert.Empty(t, strings.TrimSpace(renderConnector(t, model.ProjectItem{Title: "ScanItNow"})))

	var sb strings.Builder
	require.NoError(t, ProjectMCPLabel(model.ProjectItem{Title: "ScanItNow"}).Render(context.Background(), &sb))
	assert.Empty(t, strings.TrimSpace(sb.String()))
}

func TestProjectConnectorRendersMessageAndGuide(t *testing.T) {
	body := renderConnector(t, model.ProjectItem{
		Title: "Aaru Media Manager",
		Connector: model.ProjectConnector{
			Name:     "Aaru",
			MCPURL:   "https://api.aaruapp.com/v1/mcp",
			GuideURL: "https://aaruapp.com/mcp",
		},
	})

	// The connector name is the short product name, not the card title.
	assert.Contains(t, body, "Create a custom connector named Aaru. It is a remote MCP server using streamable HTTP at https://api.aaruapp.com/v1/mcp.")
	assert.Contains(t, body, "Authorization: Bearer &lt;key&gt;")
	assert.Contains(t, body, "Ask me for the key through your secure credential prompt, not in this chat.")
	assert.Contains(t, body, `href="https://aaruapp.com/mcp"`)
	assert.Contains(t, body, `rel="noopener noreferrer"`)
	assert.Contains(t, body, "never into a chat")
}

func TestMuseMessageMatchesTheAppsTemplate(t *testing.T) {
	c := model.ProjectConnector{Name: "LuminaVault", MCPURL: "https://api.luminavault.fyi/v1/mcp"}
	assert.Equal(t,
		`Create a custom connector named LuminaVault. It is a remote MCP server using streamable HTTP at https://api.luminavault.fyi/v1/mcp. It needs the header "Authorization: Bearer <key>". Ask me for the key through your secure credential prompt, not in this chat. Then list its tools to check that it works.`,
		c.MuseMessage())
}
