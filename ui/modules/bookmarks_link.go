package modules

import "context"

type hasBookmarksKey struct{}

// WithBookmarks records whether there are notes to read. The navbar, footer and
// home page link to /bookmarks only then, so nobody is sent to an empty page.
func WithBookmarks(ctx context.Context, has bool) context.Context {
	return context.WithValue(ctx, hasBookmarksKey{}, has)
}

// HasBookmarks reports what WithBookmarks recorded, and false without it.
func HasBookmarks(ctx context.Context) bool {
	has, _ := ctx.Value(hasBookmarksKey{}).(bool)
	return has
}
