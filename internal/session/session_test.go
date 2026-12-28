package session

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/sessions"
	"github.com/stretchr/testify/require"
)

// visit asks for an admin page with the given cookies and returns the status.
func visit(cookies []*http.Cookie) int {
	r := httptest.NewRequest(http.MethodGet, "/admin/dashboard", nil)
	for _, c := range cookies {
		r.AddCookie(c)
	}
	w := httptest.NewRecorder()
	RequireAuth(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})).ServeHTTP(w, r)
	return w.Code
}

func logIn(t *testing.T) []*http.Cookie {
	t.Helper()
	w := httptest.NewRecorder()
	require.NoError(t, SetUserID(w, httptest.NewRequest(http.MethodPost, "/admin/login", nil), "admin"))
	return w.Result().Cookies()
}

func TestCookiesSignedWithAPublicSecretAreRefused(t *testing.T) {
	for _, public := range retiredSecrets {
		forger := sessions.NewCookieStore([]byte(public))
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		s, err := forger.Get(r, sessionName)
		require.NoError(t, err)
		s.Values[userIDKey] = "anyone"
		w := httptest.NewRecorder()
		require.NoError(t, s.Save(r, w))
		forged := w.Result().Cookies()

		for _, configured := range []string{"", public} {
			t.Setenv("SESSION_SECRET", configured)
			Init()
			require.Equal(t, http.StatusSeeOther, visit(forged), "SESSION_SECRET=%q", configured)
			require.Equal(t, http.StatusOK, visit(logIn(t)), "a real login still works")
		}
	}
}

func TestSessionsAcrossARestart(t *testing.T) {
	t.Setenv("SESSION_SECRET", "a secret of its own, for this test")
	Init()
	cookies := logIn(t)
	Init()
	require.Equal(t, http.StatusOK, visit(cookies), "a set secret keeps the session")

	t.Setenv("SESSION_SECRET", "")
	Init()
	cookies = logIn(t)
	Init()
	require.Equal(t, http.StatusSeeOther, visit(cookies), "a random key ends it")
}
