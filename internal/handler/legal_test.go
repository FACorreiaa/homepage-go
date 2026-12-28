package handler_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"myapp/internal/handler"

	"github.com/stretchr/testify/assert"
)

func legalRequest(t *testing.T, pattern, path string, fn http.HandlerFunc) *httptest.ResponseRecorder {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("GET "+pattern, fn)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
	return w
}

func TestNorviqTermsRenders(t *testing.T) {
	w := legalRequest(t, "/terms/{app}", "/terms/norviq", handler.LegalTerms)
	assert.Equal(t, http.StatusOK, w.Code)
	body := w.Body.String()
	assert.Contains(t, body, "Norviq Terms of Use")
	assert.Contains(t, body, "Governing law")
	assert.Contains(t, body, "laws of Portugal")
	assert.Contains(t, body, "Last updated")
}

func TestNorviqPrivacyRenders(t *testing.T) {
	w := legalRequest(t, "/privacy/{app}", "/privacy/norviq", handler.LegalPrivacy)
	assert.Equal(t, http.StatusOK, w.Code)
	body := w.Body.String()
	assert.Contains(t, body, "Norviq Privacy Policy")
	assert.Contains(t, body, "privacy@norviq.com")
	assert.Contains(t, body, "read-only basis")
}

func TestNorviqSupportRenders(t *testing.T) {
	w := legalRequest(t, "/support/{app}", "/support/norviq", handler.LegalSupport)
	assert.Equal(t, http.StatusOK, w.Code)
	body := w.Body.String()
	assert.Contains(t, body, "support@norviq.org")
	assert.Contains(t, body, `href="/privacy/norviq"`)
	assert.Contains(t, body, `href="/terms/norviq"`)
}

func TestUnknownLegalAppIs404(t *testing.T) {
	for _, tc := range []struct {
		pattern, path string
		fn            http.HandlerFunc
	}{
		{"/terms/{app}", "/terms/nope", handler.LegalTerms},
		{"/privacy/{app}", "/privacy/nope", handler.LegalPrivacy},
		{"/support/{app}", "/support/nope", handler.LegalSupport},
	} {
		w := legalRequest(t, tc.pattern, tc.path, tc.fn)
		assert.Equal(t, http.StatusNotFound, w.Code, tc.path)
	}
}

func TestTheLastLightLegalPagesRender(t *testing.T) {
	support := legalRequest(t, "/support/{app}", "/support/the-last-light", handler.LegalSupport)
	assert.Equal(t, http.StatusOK, support.Code)
	assert.Contains(t, support.Body.String(), "The Last Light")
	assert.Contains(t, support.Body.String(), `href="/privacy/the-last-light"`)
	assert.Contains(t, support.Body.String(), `href="/projects/the-last-light"`)

	privacy := legalRequest(t, "/privacy/{app}", "/privacy/the-last-light", handler.LegalPrivacy)
	assert.Equal(t, http.StatusOK, privacy.Code)
	assert.Contains(t, privacy.Body.String(), "The Last Light Privacy Policy")
	assert.Contains(t, privacy.Body.String(), "never connects to the internet")

	terms := legalRequest(t, "/terms/{app}", "/terms/the-last-light", handler.LegalTerms)
	assert.Equal(t, http.StatusOK, terms.Code)
	assert.Contains(t, terms.Body.String(), "The Last Light Terms of Use")
}
