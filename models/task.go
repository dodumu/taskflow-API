package models

import "time"

// Task represents a single to-do item owned by a User.
//
// UserID is what scopes every task to its owner — it's how the database
// layer answers "give me only David's tasks" instead of every task in
// the table.
type Task struct {
	ID          int       `json:"id"`
	UserID      int       `json:"user_id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	Priority    string    `json:"priority"`
	CreatedAt   time.Time `json:"created_at"`
}
