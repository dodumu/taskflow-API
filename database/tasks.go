package database

import (
	"database/sql"
	"errors"

	"taskflow-api/models"
)

// CreateTask inserts a task owned by userID and returns its generated ID.
func CreateTask(userID int, title, description, status, priority string) (int, error) {
	res, err := DB.Exec(
		`INSERT INTO tasks (user_id, title, description, status, priority) VALUES (?, ?, ?, ?, ?)`,
		userID, title, description, status, priority,
	)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	return int(id), err
}

// GetTasksByUserID returns every task owned by userID, newest first.
// This is the query that keeps one user's tasks from ever showing up
// in another user's list — we never run a bare "SELECT * FROM tasks".
func GetTasksByUserID(userID int) ([]models.Task, error) {
	rows, err := DB.Query(
		`SELECT id, user_id, title, description, status, priority, created_at
		 FROM tasks WHERE user_id = ? ORDER BY created_at DESC`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := []models.Task{}
	for rows.Next() {
		var t models.Task
		if err := rows.Scan(&t.ID, &t.UserID, &t.Title, &t.Description, &t.Status, &t.Priority, &t.CreatedAt); err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, rows.Err()
}

// GetTaskByID fetches a single task regardless of who owns it.
// Handlers — not this function — are responsible for checking
// task.UserID against the logged-in user before returning or
// modifying it. Keeping that check in the handler (not here) is what
// lets GetTaskByID stay a simple, reusable lookup.
func GetTaskByID(id int) (*models.Task, error) {
	var t models.Task
	err := DB.QueryRow(
		`SELECT id, user_id, title, description, status, priority, created_at FROM tasks WHERE id = ?`,
		id,
	).Scan(&t.ID, &t.UserID, &t.Title, &t.Description, &t.Status, &t.Priority, &t.CreatedAt)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

// UpdateTask overwrites the mutable fields of an existing task.
func UpdateTask(id int, title, description, status, priority string) error {
	_, err := DB.Exec(
		`UPDATE tasks SET title = ?, description = ?, status = ?, priority = ? WHERE id = ?`,
		title, description, status, priority, id,
	)
	return err
}

// DeleteTask removes a task by ID.
func DeleteTask(id int) error {
	_, err := DB.Exec(`DELETE FROM tasks WHERE id = ?`, id)
	return err
}
