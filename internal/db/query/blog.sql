-- name: ListBlogPosts :many
SELECT slug, title, summary, category, date, created_at, updated_at
FROM blog_posts
ORDER BY date DESC;

-- name: GetBlogPostBySlug :one
SELECT * FROM blog_posts WHERE slug = ? LIMIT 1;

-- name: SeedBlogPost :exec
-- Adds a post that is not there yet, and leaves one that is alone.
INSERT INTO blog_posts (slug, title, summary, category, date, body)
VALUES (?, ?, ?, ?, ?, ?)
ON CONFLICT(slug) DO NOTHING;

-- name: CreateBlogPost :exec
INSERT INTO blog_posts (slug, title, summary, category, date, body)
VALUES (?, ?, ?, ?, ?, ?);

-- name: UpdateBlogPost :exec
UPDATE blog_posts
SET title = ?, summary = ?, category = ?, date = ?, body = ?, updated_at = datetime('now')
WHERE slug = ?;
