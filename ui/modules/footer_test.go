package modules

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The footer is a dark surface in both themes. Painted with the page's
// foreground colour it became a white slab at the end of a dark page.
func TestFooterKeepsItsOwnSurface(t *testing.T) {
	var sb strings.Builder
	require.NoError(t, Footer().Render(WithBookmarks(context.Background(), true), &sb))
	body := sb.String()

	assert.Contains(t, body, "bg-ink")
	assert.NotContains(t, body, "bg-foreground")
	assert.NotContains(t, body, "text-background")
}
