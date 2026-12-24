package session

import (
	"crypto/rand"
	"net/http"
	"os"
	"slices"

	"github.com/gorilla/sessions"
)

const (
	sessionName = "fc_session"
	userIDKey   = "user_id"
)

// retiredSecrets were defaults in this public repo until December 2026. Anyone
// can sign a cookie with them, so they count as no secret at all.
var retiredSecrets = []string{
	"dev-secret-change-in-production!!",
	"change-me-in-production-32-chars!!",
}

var store *sessions.CookieStore

// Init sets the key that signs the admin's session cookie. Without a
// SESSION_SECRET the key is random, so a restart ends every session.
func Init() {
	store = sessions.NewCookieStore(signingKey(os.Getenv("SESSION_SECRET")))
	store.Options = &sessions.Options{
		Path:     "/",
		MaxAge:   86400 * 7,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}
}

func signingKey(secret string) []byte {
	if secret != "" && !slices.Contains(retiredSecrets, secret) {
		return []byte(secret)
	}
	key := make([]byte, 32)
	_, _ = rand.Read(key) // never fails: it crashes the program instead
	return key
}

func SetUserID(w http.ResponseWriter, r *http.Request, id string) error {
	s, _ := store.Get(r, sessionName)
	s.Values[userIDKey] = id
	return s.Save(r, w)
}

func GetUserID(r *http.Request) string {
	s, err := store.Get(r, sessionName)
	if err != nil {
		return ""
	}
	id, _ := s.Values[userIDKey].(string)
	return id
}

func Clear(w http.ResponseWriter, r *http.Request) {
	s, _ := store.Get(r, sessionName)
	s.Options.MaxAge = -1
	s.Save(r, w) //nolint:errcheck
}

func RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if GetUserID(r) == "" {
			http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r)
	})
}
