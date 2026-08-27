package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"taskflow-api/database"
	"taskflow-api/middleware"
)

type taskInput struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      string `json:"status"`
	Priority    string `json:"priority"`
}

// CreateTask handles POST /tasks.
func CreateTask(w http.ResponseWriter, r *http.Request) {
	user, _ := middleware.UserFromContext(r)

	var in taskInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if in.Title == "" {
		http.Error(w, "title is required", http.StatusBadRequest)
		return
	}
	if in.Status == "" {
		in.Status = "pending"
	}
	if in.Priority == "" {
		in.Priority = "medium"
	}

	id, err := database.CreateTask(user.ID, in.Title, in.Description, in.Status, in.Priority)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]int{"id": id})
}

// ListTasks handles GET /tasks — always scoped to the logged-in user;
// this never reaches for database.GetTaskByID or a bare "SELECT *".
func ListTasks(w http.ResponseWriter, r *http.Request) {
	user, _ := middleware.UserFromContext(r)

	tasks, err := database.GetTasksByUserID(user.ID)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(tasks)
}

// GetTask handles GET /tasks/{id}.
func GetTask(w http.ResponseWriter, r *http.Request) {
	user, _ := middleware.UserFromContext(r)
	id, err := idFromRequest(r)
	if err != nil {
		http.Error(w, "invalid task id", http.StatusBadRequest)
		return
	}

	task, err := database.GetTaskByID(id)
	if err != nil {
		http.Error(w, "task not found", http.StatusNotFound)
		return
	}
	if task.UserID != user.ID {
		// 404, not 403: don't confirm to the caller that a task with
		// this ID exists at all if it isn't theirs.
		http.Error(w, "task not found", http.StatusNotFound)
		return
	}

	json.NewEncoder(w).Encode(task)
}

// UpdateTask handles PUT /tasks/{id}.
func UpdateTask(w http.ResponseWriter, r *http.Request) {
	user, _ := middleware.UserFromContext(r)
	id, err := idFromRequest(r)
	if err != nil {
		http.Error(w, "invalid task id", http.StatusBadRequest)
		return
	}

	existing, err := database.GetTaskByID(id)
	if err != nil || existing.UserID != user.ID {
		http.Error(w, "task not found", http.StatusNotFound)
		return
	}

	var in taskInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if err := database.UpdateTask(id, in.Title, in.Description, in.Status, in.Priority); err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

// DeleteTask handles DELETE /tasks/{id}.
func DeleteTask(w http.ResponseWriter, r *http.Request) {
	user, _ := middleware.UserFromContext(r)
	id, err := idFromRequest(r)
	if err != nil {
		http.Error(w, "invalid task id", http.StatusBadRequest)
		return
	}

	existing, err := database.GetTaskByID(id)
	if err != nil || existing.UserID != user.ID {
		http.Error(w, "task not found", http.StatusNotFound)
		return
	}

	if err := database.DeleteTask(id); err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// idFromRequest reads the {id} path segment registered in main.go's
// route patterns (Go 1.22+ ServeMux supports this natively — no router
// library needed).
func idFromRequest(r *http.Request) (int, error) {
	return strconv.Atoi(r.PathValue("id"))
}
