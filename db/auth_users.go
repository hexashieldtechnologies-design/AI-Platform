package db

import (
	"database/sql"
	"errors"
	"strings"
)

var ErrAuthUserExists = errors.New("an account with this email already exists")

type AuthUser struct {
	ID           int64
	Email        string
	DisplayName  string
	AvatarURL    string
	PasswordHash string
	GoogleSub    string
}

const authUserCols = `id, email, display_name, avatar_url, COALESCE(password_hash,''), COALESCE(google_sub,'')`

func scanAuthUser(row interface{ Scan(...any) error }) (*AuthUser, error) {
	var user AuthUser
	if err := row.Scan(&user.ID, &user.Email, &user.DisplayName, &user.AvatarURL, &user.PasswordHash, &user.GoogleSub); err != nil {
		return nil, err
	}
	return &user, nil
}

func (d *DB) AuthUserByEmail(email string) (*AuthUser, error) {
	user, err := scanAuthUser(d.QueryRow(`SELECT `+authUserCols+` FROM auth_users WHERE email=$1`, strings.ToLower(strings.TrimSpace(email))))
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return user, err
}

func (d *DB) CreateEmailAuthUser(email, displayName, passwordHash string) (*AuthUser, error) {
	user, err := scanAuthUser(d.QueryRow(`
INSERT INTO auth_users(email, display_name, password_hash)
VALUES ($1, $2, $3)
ON CONFLICT (email) DO NOTHING
RETURNING `+authUserCols, strings.ToLower(strings.TrimSpace(email)), strings.TrimSpace(displayName), passwordHash))
	if err == sql.ErrNoRows {
		return nil, ErrAuthUserExists
	}
	return user, err
}

// UpsertGoogleAuthUser links a verified Google identity to an email account or
// creates a new chat-only member. The unique Google subject prevents one Google
// account from being linked to two local accounts.
func (d *DB) UpsertGoogleAuthUser(googleSub, email, displayName, avatarURL string) (*AuthUser, error) {
	user, err := scanAuthUser(d.QueryRow(`
INSERT INTO auth_users(google_sub, email, display_name, avatar_url)
VALUES ($1, $2, $3, $4)
ON CONFLICT (email) DO UPDATE SET
  google_sub = EXCLUDED.google_sub,
  display_name = CASE WHEN EXCLUDED.display_name <> '' THEN EXCLUDED.display_name ELSE auth_users.display_name END,
  avatar_url = CASE WHEN EXCLUDED.avatar_url <> '' THEN EXCLUDED.avatar_url ELSE auth_users.avatar_url END,
  updated_at = now()
WHERE auth_users.google_sub IS NULL OR auth_users.google_sub = EXCLUDED.google_sub
RETURNING `+authUserCols, strings.TrimSpace(googleSub), strings.ToLower(strings.TrimSpace(email)), strings.TrimSpace(displayName), strings.TrimSpace(avatarURL)))
	if err == sql.ErrNoRows {
		return nil, ErrAuthUserExists
	}
	return user, err
}
