package handler

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRenderMarkdown(t *testing.T) {
	got, err := renderMarkdown("## Title\n\nText with `code` and [a link](https://example.com).\n")
	require.NoError(t, err)
	assert.Equal(t, "<h2>Title</h2>\n<p>Text with <code>code</code> and <a href=\"https://example.com\">a link</a>.</p>\n", got)
}

func TestRenderMarkdownDropsUnsafeHTML(t *testing.T) {
	got, err := renderMarkdown("a <script>alert(1)</script>\n\n<div onclick=\"x\">raw</div>\n\n[x](javascript:alert(1))\n")
	require.NoError(t, err)
	assert.NotContains(t, got, "<script")
	assert.NotContains(t, got, "onclick")
	assert.NotContains(t, got, "javascript:")
}

// The parser and renderer are shared by every request; run with -race.
func TestRenderMarkdownConcurrently(t *testing.T) {
	var wg sync.WaitGroup
	for range 16 {
		wg.Go(func() {
			got, err := renderMarkdown("# One\n\n- a\n- b\n\n> *quote*\n")
			assert.NoError(t, err)
			assert.Contains(t, got, "<h1>One</h1>")
		})
	}
	wg.Wait()
}
