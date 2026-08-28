package models

import "time"

// User represents an account in the system.
//
// PasswordHash is tagged json:"-" so it's never accidentally included
// if a User ever gets serialized into an HTTP response.
//
// DateOfBirth is kept as a plain "YYYY-MM-DD" string rather than
// time.Time. The SQLite driver doesn't automatically parse TEXT
// columns into time.Time the way some database/sql drivers do for
// DATETIME, so a string keeps reads/writes simple and unambiguous.
type User struct {
	ID           int       `json:"id"`
	Username     string    `json:"username"`
	PasswordHash string    `json:"-"`
	FirstName    string    `json:"first_name"`
	LastName     string    `json:"last_name"`
	Email        string    `json:"email"`
	DateOfBirth  string    `json:"date_of_birth"`
	CreatedAt    time.Time `json:"created_at"`
}
