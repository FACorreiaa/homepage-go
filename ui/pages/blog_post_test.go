package pages_test

import (
	"context"
	"strings"
	"testing"

	"myapp/internal/db"
	"myapp/ui/pages"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBlogPostCanBeShared(t *testing.T) {
	var sb strings.Builder
	post := db.BlogPost{Slug: "go-and-swift", Title: `Go & Swift: "50% + more"`, Summary: "s", Date: "2026-12-24"}
	require.NoError(t, pages.BlogPost(post, "<p>body</p>").Render(context.Background(), &sb))
	body := sb.String()

	const address = "https%3A%2F%2Ffacorreia.com%2Fblog%2Fgo-and-swift"
	assert.Contains(t, body, `href="https://www.linkedin.com/sharing/share-offsite/?url=`+address+`"`)
	assert.Contains(t, body, `href="https://x.com/intent/post?text=Go%20%26%20Swift%3A%20%2250%25%20%2B%20more%22&amp;url=`+address+`"`)
	assert.Contains(t, body, `data-share-url="https://facorreia.com/blog/go-and-swift"`)
	assert.Contains(t, body, "Copy link")
	assert.Less(t, strings.Index(body, "<p>body</p>"), strings.Index(body, "Share this post"), "after the text")
}
