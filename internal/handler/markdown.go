package handler

import (
	"bytes"

	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/renderer/html"
)

// Both are safe to share between requests: neither changes after it is built.
var (
	markdownParser   = parser.New()
	markdownRenderer = html.New()
)

// renderMarkdown turns CommonMark into HTML. Raw HTML in the source is left out
// and unsafe link targets are emptied, which is goldmark's default.
func renderMarkdown(source string) (string, error) {
	src := []byte(source)
	var buf bytes.Buffer
	if err := markdownRenderer.Render(&buf, src, markdownParser.Parse(src)); err != nil {
		return "", err
	}
	return buf.String(), nil
}
