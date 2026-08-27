package models

import "time"

// Session is a temporary authentication record tied to a User — not a
// user itself. It deliberately carries no username/password/email:
// its only job is to answer "who is this cookie for, and is it still
// valid?"
type Session struct {
	ID        string    `json:"id"`
	UserID    int       `json:"user_id"`
	ExpiresAt time.Time `json:"expires_at"`
}
