package db

import (
	"context"
	"errors"
	"os"
	"uuid"

	"golang.org/x/crypto/bcrypt"
)

// retiredAdminPassword was the default in this public repo until December
// 2026, so it counts as no password at all.
const retiredAdminPassword = "StudioAdmin123!"

// bcryptCost is a variable only so that tests can lower it.
var bcryptCost = bcrypt.DefaultCost

// ErrNoAdminPassword means the admin login is closed until ADMIN_PASSWORD holds
// a password of its own.
var ErrNoAdminPassword = errors.New("ADMIN_PASSWORD is not set, so the admin login is closed")

// SeedAdminUser makes ADMIN_EMAIL and ADMIN_PASSWORD the only way to log in, at
// every start: a changed password replaces the stored one, and any other
// account is locked. Without a usable password every account is locked.
func SeedAdminUser(ctx context.Context, q *Queries) error {
	email := getEnvOrDefault("ADMIN_EMAIL", "fernando@facorreia.com")

	hash, err := adminPasswordHash()
	if err != nil {
		return errors.Join(err, q.LockUsersExcept(ctx, ""))
	}
	if err := q.LockUsersExcept(ctx, email); err != nil {
		return err
	}
	return q.UpsertUser(ctx, UpsertUserParams{
		ID:            uuid.New().String(),
		Name:          "Fernando Correia",
		Email:         email,
		PasswordHash:  hash,
		ProjectStatus: "System Administrator",
	})
}

func adminPasswordHash() (string, error) {
	password := os.Getenv("ADMIN_PASSWORD")
	if password == "" || password == retiredAdminPassword {
		return "", ErrNoAdminPassword
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	return string(hash), err
}

func getEnvOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
