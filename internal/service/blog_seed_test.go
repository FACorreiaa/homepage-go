package service

import (
	"context"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/adrg/frontmatter"
	"github.com/stretchr/testify/require"

	"myapp/content"
	"myapp/internal/db"
)

func TestKhepriAndLociPostParses(t *testing.T) {
	data, err := fs.ReadFile(content.Blog, "blog/khepri-and-loci.md")
	require.NoError(t, err)
	var fm blogFrontmatter
	body, err := frontmatter.Parse(strings.NewReader(string(data)), &fm)
	require.NoError(t, err)
	require.Equal(t, "Khepri and Loci are live", fm.Title)
	require.NotEmpty(t, fm.Summary)
	require.Equal(t, "2026-09-07", fm.Date)
	require.Contains(t, string(body), "kheprios.com")
	require.Contains(t, string(body), "lociai.fyi")
	// Renamed since: the post keeps its text but points at the current names.
	require.Contains(t, string(body), "https://rumosol.com")
	require.Contains(t, string(body), "https://lugarly.com")
}

// Every start seeds the posts again, so an edit made in the admin area must
// survive it.
func TestSeedBlogPostsKeepsAdminEdits(t *testing.T) {
	conn, err := db.Open(":memory:")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, conn.Close()) })
	q, ctx := db.New(conn), context.Background()
	file := func(title string) *fstest.MapFile {
		return &fstest.MapFile{Data: []byte("---\ntitle: " + title + "\nsummary: s\ncategory: c\ndate: 2026-01-01\n---\nfrom the repo")}
	}

	repo := fstest.MapFS{"blog/first.md": file("First")}
	require.NoError(t, SeedBlogPosts(ctx, q, repo))
	require.NoError(t, q.UpdateBlogPost(ctx, db.UpdateBlogPostParams{
		Slug: "first", Title: "Edited", Summary: "s", Category: "c", Date: "2026-01-02", Body: "from the admin area",
	}))

	repo["blog/second.md"] = file("Second")
	require.NoError(t, SeedBlogPosts(ctx, q, repo))

	first, err := q.GetBlogPostBySlug(ctx, "first")
	require.NoError(t, err)
	require.Equal(t, "Edited", first.Title)
	require.Equal(t, "from the admin area", first.Body)
	second, err := q.GetBlogPostBySlug(ctx, "second")
	require.NoError(t, err, "a new file still becomes a post")
	require.Equal(t, "Second", second.Title)
}

// A post whose header does not parse is skipped at start, which kept the Norviq
// post off the site for months: a title with a colon needs quotes.
func TestEveryRepoPostReachesTheSite(t *testing.T) {
	conn, err := db.Open(":memory:")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, conn.Close()) })
	q, ctx := db.New(conn), context.Background()
	require.NoError(t, SeedBlogPosts(ctx, q, content.Blog))

	files, err := fs.Glob(content.Blog, "blog/*.md")
	require.NoError(t, err)
	require.NotEmpty(t, files)
	for _, f := range files {
		slug := strings.TrimSuffix(strings.TrimPrefix(f, "blog/"), ".md")
		post, err := q.GetBlogPostBySlug(ctx, slug)
		require.NoError(t, err, f)
		require.NotEmpty(t, post.Title, f)
		require.NotEmpty(t, post.Summary, f)
		require.Regexp(t, `^\d{4}-\d{2}-\d{2}$`, post.Date, f)
	}
}
