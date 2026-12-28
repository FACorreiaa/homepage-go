package handler_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"myapp/internal/db"
	"myapp/internal/handler"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDeleteLeadRemovesOnlyThatOne(t *testing.T) {
	conn, err := db.Open(":memory:")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, conn.Close()) })
	q := db.New(conn)
	for _, id := range []string{"advert", "client"} {
		require.NoError(t, q.CreateProposalLead(context.Background(), db.CreateProposalLeadParams{
			ID: id, Name: id, Email: id + "@example.com", ProjectType: "Web App", Details: "Hello",
		}))
	}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /admin/leads/{id}/delete", (&handler.AdminHandler{Q: q}).DeleteLead)

	for range 2 { // the second is a double click
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/admin/leads/advert/delete", nil))
		assert.Equal(t, http.StatusSeeOther, w.Code)
		assert.Equal(t, "/admin/dashboard", w.Header().Get("Location"))

		leads, err := q.ListProposalLeads(context.Background())
		require.NoError(t, err)
		require.Len(t, leads, 1)
		assert.Equal(t, "client", leads[0].ID)
	}
}
