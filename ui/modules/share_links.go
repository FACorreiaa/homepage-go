package modules

import (
	"net/url"
	"strings"
)

func linkedInShareURL(pageURL string) string {
	return "https://www.linkedin.com/sharing/share-offsite/?" + shareQuery(url.Values{"url": {pageURL}})
}

func xShareURL(pageURL, title string) string {
	return "https://x.com/intent/post?" + shareQuery(url.Values{"text": {title}, "url": {pageURL}})
}

// shareQuery writes a space as %20: a composer may show a "+" as it is.
func shareQuery(v url.Values) string {
	return strings.ReplaceAll(v.Encode(), "+", "%20")
}
