package models

import "time"

// User represents an account in the system.
//
// PasswordHash is tagged json:"-" so it's never accidentally included
// if a User ever gets serialized into an HTTP response.
type User struct {
	ID           int       `json:"id"`
	Username     string    `json:"username"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
}
