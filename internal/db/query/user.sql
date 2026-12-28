-- name: GetUserByEmail :one
SELECT * FROM client_users WHERE email = ? LIMIT 1;

-- name: UpsertUser :exec
INSERT INTO client_users (id, name, email, password_hash, project_status)
VALUES (?, ?, ?, ?, ?)
ON CONFLICT(email) DO UPDATE SET password_hash = excluded.password_hash;

-- name: LockUsersExcept :exec
-- An empty hash matches no password.
UPDATE client_users SET password_hash = '' WHERE email <> ?;
