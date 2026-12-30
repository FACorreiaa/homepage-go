package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"myapp/internal/service"
	"myapp/ui/modules"

	"github.com/stretchr/testify/assert"
)

const (
	revalidate = "public, max-age=0, must-revalidate"
	immutable  = "public, max-age=31536000, immutable"
)

// Only assets that cannot change under a given path may be pinned: vendored
// libraries carry their version in the path, and fonts are content-stable.
// Everything this site builds itself is rebuilt at a fixed path on every deploy.
// Pinning any of that for a year is how a returning visitor ends up running new
// HTML against a year-old stylesheet — which is exactly what happened.
//
// This is a pure-function test on purpose. Asserting the header off a real
// response ties the test to which files happen to exist, and CI never builds
// output.css — net/http deletes Cache-Control when it serves a 404, so the
// assertion failed there for a reason that had nothing to do with the policy.
func TestAssetCacheControl(t *testing.T) {
	tests := []struct {
		path string
		want string
	}{
		// Rebuilt on every deploy at a fixed path — must never be pinned.
		{"/assets/css/output.css", revalidate},
		{"/assets/static/sw.js", revalidate},
		{"/assets/static/manifest.json", revalidate},
		{"/assets/static/globe.js", revalidate},
		{"/assets/static/three-utils.js", revalidate},
		// Version-pinned in the path, or content-stable.
		{"/assets/fonts/geist/geist-variable.woff2", immutable},
		{"/assets/static/vendor/three/three.module.min.js", immutable},
		{"/assets/static/vendor/three/addons/controls/OrbitControls.js", immutable},
		// Megabytes, only ever linked through assets.URL's content hash, and
		// served from embed with no validator to revalidate against.
		{"/assets/static/promo/reel-desktop.webm", immutable},
		{"/assets/static/home/norviq-web.webp", immutable},
		// The stripped path must never match an immutable prefix: matching after
		// StripPrefix was the original bug.
		{"static/vendor/three/three.module.min.js", revalidate},
		{"css/output.css", revalidate},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			assert.Equal(t, tt.want, assetCacheControl(tt.path, false))
			assert.Equal(t, "no-store", assetCacheControl(tt.path, true), "dev never caches")
		})
	}
}

// One end-to-end check that the policy is actually wired to the mux, on a file
// that is committed to the repo and so exists in every environment.
func TestAssetHandlerAppliesPolicy(t *testing.T) {
	t.Setenv("GO_ENV", "production")
	mux := http.NewServeMux()
	setupAssets(mux)

	r := httptest.NewRequest("GET", "/assets/static/sw.js", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, revalidate, w.Header().Get("Cache-Control"))
}

// A page asked for with a trailing slash goes to the page itself. Anything
// that is not a page stays a 404, and is never turned into a redirect.
func TestNotFoundRedirectsTrailingSlash(t *testing.T) {
	mux := http.NewServeMux()
	ok := func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }
	mux.HandleFunc("GET /{$}", ok)
	mux.HandleFunc("GET /projects", ok)
	mux.HandleFunc("GET /projects/{slug}", ok)
	mux.HandleFunc("POST /admin/logout", ok)
	mux.HandleFunc("/", notFound(mux))

	tests := []struct {
		name, method, target string
		status               int
		location             string
	}{
		{"root", "GET", "/", http.StatusOK, ""},
		{"page", "GET", "/projects", http.StatusOK, ""},
		{"page with slash", "GET", "/projects/", http.StatusMovedPermanently, "/projects"},
		{"head", "HEAD", "/projects/", http.StatusMovedPermanently, "/projects"},
		{"detail with slash", "GET", "/projects/norviq/", http.StatusMovedPermanently, "/projects/norviq"},
		{"query survives", "GET", "/projects/?utm=a&b=c", http.StatusMovedPermanently, "/projects?utm=a&b=c"},
		{"unknown", "GET", "/nope", http.StatusNotFound, ""},
		{"unknown with slash", "GET", "/nope/", http.StatusNotFound, ""},
		{"post is not redirected", "POST", "/projects/", http.StatusNotFound, ""},
		{"post-only route", "GET", "/admin/logout/", http.StatusNotFound, ""},
		{"backslash host", "GET", "/%5Cevil.com/", http.StatusNotFound, ""},
		{"encoded slash host", "GET", "/%2Fevil.com/", http.StatusNotFound, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, httptest.NewRequest(tt.method, tt.target, nil))
			assert.Equal(t, tt.status, w.Code)
			assert.Equal(t, tt.location, w.Header().Get("Location"))
		})
	}
}

func TestWithBookmarksFollowsTheVault(t *testing.T) {
	for _, tc := range []struct {
		name  string
		vault fstest.MapFS
		want  bool
	}{
		{"empty vault", fstest.MapFS{}, false},
		{"one note", fstest.MapFS{"raw/Go/note.md": {Data: []byte("A note.")}}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var got bool
			h := withBookmarks(service.NewBookmarkStore(tc.vault), http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				got = modules.HasBookmarks(r.Context())
			}))
			h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))
			assert.Equal(t, tc.want, got)
		})
	}
}
