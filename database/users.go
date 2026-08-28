package database

import (
	"database/sql"
	"errors"

	"taskflow-api/models"
)

// CreateUser inserts a new user (with an already-hashed password) and
// returns the generated ID.
func CreateUser(username, passwordHash, firstName, lastName, email, dateOfBirth string) (int, error) {
	res, err := DB.Exec(
		`INSERT INTO users (username, password_hash, first_name, last_name, email, date_of_birth)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		username, passwordHash, firstName, lastName, email, dateOfBirth,
	)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	return int(id), err
}

// GetUserByUsername looks up a user during login. Returns ErrNotFound
// (not a raw sql error) when the username doesn't exist, so callers
// can treat "no such user" as an ordinary case rather than a failure.
func GetUserByUsername(username string) (*models.User, error) {
	var u models.User
	err := DB.QueryRow(
		`SELECT id, username, password_hash, first_name, last_name, email, date_of_birth, created_at
		 FROM users WHERE username = ?`,
		username,
	).Scan(&u.ID, &u.Username, &u.PasswordHash, &u.FirstName, &u.LastName, &u.Email, &u.DateOfBirth, &u.CreatedAt)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// GetUserByID is used by the auth middleware once a session has
// already told us which user ID a cookie belongs to, and by the
// profile page to fetch the full record.
func GetUserByID(id int) (*models.User, error) {
	var u models.User
	err := DB.QueryRow(
		`SELECT id, username, password_hash, first_name, last_name, email, date_of_birth, created_at
		 FROM users WHERE id = ?`,
		id,
	).Scan(&u.ID, &u.Username, &u.PasswordHash, &u.FirstName, &u.LastName, &u.Email, &u.DateOfBirth, &u.CreatedAt)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}
