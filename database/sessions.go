package database

import (
	"database/sql"
	"errors"
	"time"

	"taskflow-api/models"
)

// CreateSession stores a new session row — called right after a
// successful login.
func CreateSession(id string, userID int, expiresAt time.Time) error {
	_, err := DB.Exec(
		`INSERT INTO sessions (id, user_id, expires_at) VALUES (?, ?, ?)`,
		id, userID, expiresAt,
	)
	return err
}

// GetSession looks up a session by the ID stored in the request's
// cookie. Returns ErrNotFound if it doesn't exist (already logged out,
// or never existed / forged).
func GetSession(id string) (*models.Session, error) {
	var s models.Session
	err := DB.QueryRow(
		`SELECT id, user_id, expires_at FROM sessions WHERE id = ?`,
		id,
	).Scan(&s.ID, &s.UserID, &s.ExpiresAt)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &s, nil
}

// DeleteSession removes a session row — used on logout, and on the
// server side after we detect an expired session.
func DeleteSession(id string) error {
	_, err := DB.Exec(`DELETE FROM sessions WHERE id = ?`, id)
	return err
}

// DeleteExpiredSessions is housekeeping you could run on a timer (or
// once at startup) so the sessions table doesn't accumulate dead rows
// forever.
func DeleteExpiredSessions() error {
	_, err := DB.Exec(`DELETE FROM sessions WHERE expires_at < ?`, time.Now())
	return err
}
