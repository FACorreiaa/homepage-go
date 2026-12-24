package db_test

import (
	"context"
	"strings"
	"testing"

	"myapp/internal/db"

	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

func TestOpenAndSchema(t *testing.T) {
	conn, err := db.Open(":memory:")
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, conn.Close())
	})

	tables := []string{"client_users", "proposal_leads", "blog_posts"}
	for _, tbl := range tables {
		var name string
		err := conn.QueryRowContext(context.Background(),
			"SELECT name FROM sqlite_master WHERE type='table' AND name=?", tbl,
		).Scan(&name)
		require.NoError(t, err, "table %s missing", tbl)
	}
}

const adminEmail = "fernando@facorreia.com"

func newQueries(t *testing.T) *db.Queries {
	t.Helper()
	conn, err := db.Open(":memory:")
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, conn.Close())
	})
	return db.New(conn)
}

func canLogIn(t *testing.T, q *db.Queries, email, password string) bool {
	t.Helper()
	user, err := q.GetUserByEmail(context.Background(), email)
	require.NoError(t, err)
	return bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) == nil
}

func TestSeedAdminUserFollowsThePassword(t *testing.T) {
	q := newQueries(t)
	ctx := context.Background()
	t.Setenv("ADMIN_EMAIL", "")

	t.Setenv("ADMIN_PASSWORD", "first test password")
	require.NoError(t, db.SeedAdminUser(ctx, q))
	require.NoError(t, db.SeedAdminUser(ctx, q)) // idempotent
	require.True(t, canLogIn(t, q, adminEmail, "first test password"))
	before, err := q.GetUserByEmail(ctx, adminEmail)
	require.NoError(t, err)

	t.Setenv("ADMIN_PASSWORD", "second test password")
	require.NoError(t, db.SeedAdminUser(ctx, q))
	require.True(t, canLogIn(t, q, adminEmail, "second test password"))
	require.False(t, canLogIn(t, q, adminEmail, "first test password"))
	after, err := q.GetUserByEmail(ctx, adminEmail)
	require.NoError(t, err)
	require.Equal(t, before.ID, after.ID, "same account, new password")
}

// A database from before December 2026 may hold an account made with the
// password that was public, under this or another address.
func TestSeedAdminUserClosesAccountsWithThePublicPassword(t *testing.T) {
	const public = "StudioAdmin123!"
	hash, err := bcrypt.GenerateFromPassword([]byte(public), bcrypt.MinCost)
	require.NoError(t, err)

	for _, tc := range []struct {
		name, password string
		wantErr        bool
	}{
		{"no password set", "", true},
		{"the public password set", public, true},
		{"too long for bcrypt", strings.Repeat("x", 73), true},
		{"own password set", "own test password", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q := newQueries(t)
			ctx := context.Background()
			t.Setenv("ADMIN_EMAIL", "")
			t.Setenv("ADMIN_PASSWORD", tc.password)
			for _, email := range []string{adminEmail, "old@example.com"} {
				require.NoError(t, q.UpsertUser(ctx, db.UpsertUserParams{ID: email, Email: email, PasswordHash: string(hash)}))
				require.True(t, canLogIn(t, q, email, public))
			}

			err := db.SeedAdminUser(ctx, q)
			require.Equal(t, tc.wantErr, err != nil, "error: %v", err)
			require.False(t, canLogIn(t, q, adminEmail, public))
			require.False(t, canLogIn(t, q, "old@example.com", public))
			require.False(t, canLogIn(t, q, adminEmail, ""))
			require.Equal(t, !tc.wantErr, canLogIn(t, q, adminEmail, tc.password))
		})
	}
}
