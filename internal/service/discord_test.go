package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/require"

	"myapp/internal/db"
)

func TestPostLead(t *testing.T) {
	var got struct {
		Content         string `json:"content"`
		AllowedMentions struct {
			Parse []string `json:"parse"`
		} `json:"allowed_mentions"`
	}
	status := http.StatusNoContent
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Error(err)
		}
		w.WriteHeader(status)
	}))
	t.Cleanup(srv.Close)
	ctx := context.Background()
	lead := db.ProposalLead{
		Name: "Ana", Email: "ana@example.com", ProjectType: "Web App", Details: "Hello @everyone",
		Company: sql.NullString{String: "Example Ltd", Valid: true},
	}

	require.NoError(t, postLead(ctx, srv.URL, lead))
	for _, want := range []string{"Ana", "ana@example.com", "Example Ltd", "Web App", "Hello @everyone", "/admin/dashboard"} {
		require.Contains(t, got.Content, want)
	}
	require.NotContains(t, got.Content, "Budget", "an empty field is left out")
	require.NotNil(t, got.AllowedMentions.Parse, "null would allow every mention")
	require.Empty(t, got.AllowedMentions.Parse)

	lead.Details = strings.Repeat("é", 5000)
	require.NoError(t, postLead(ctx, srv.URL, lead))
	require.LessOrEqual(t, utf8.RuneCountInString(got.Content), 2000, "Discord refuses more")
	require.Contains(t, got.Content, "/admin/dashboard")

	status = http.StatusNotFound
	require.ErrorContains(t, postLead(ctx, srv.URL, lead), "404")
}

// The webhook address is a secret: whoever has it can post to the channel.
func TestPostLeadErrorsHideTheAddress(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	closed := srv.URL
	srv.Close()
	for _, address := range []string{closed + "/top-secret", "http://bad host/top-secret", "top-secret"} {
		err := postLead(context.Background(), address, db.ProposalLead{Name: "Ana"})
		require.Error(t, err)
		require.NotContains(t, err.Error(), "top-secret")
	}
}
