package main

import (
	"log"
	"net/http"

	"taskflow-api/database"
	"taskflow-api/handlers"
	"taskflow-api/middleware"
)

func main() {
	if err := database.Init("taskflow.db"); err != nil {
		log.Fatalf("failed to initialize database: %v", err)
	}
	defer database.Close()

	mux := http.NewServeMux()

	// Auth routes — no session required to reach these.
	mux.HandleFunc("POST /register", handlers.Register)
	mux.HandleFunc("POST /login", handlers.Login)
	mux.HandleFunc("POST /logout", handlers.Logout)

	// Task routes — every one requires a valid session, enforced by
	// wrapping each handler in middleware.RequireAuth.
	mux.HandleFunc("POST /tasks", middleware.RequireAuth(handlers.CreateTask))
	mux.HandleFunc("GET /tasks", middleware.RequireAuth(handlers.ListTasks))
	mux.HandleFunc("GET /tasks/{id}", middleware.RequireAuth(handlers.GetTask))
	mux.HandleFunc("PUT /tasks/{id}", middleware.RequireAuth(handlers.UpdateTask))
	mux.HandleFunc("DELETE /tasks/{id}", middleware.RequireAuth(handlers.DeleteTask))

	log.Println("taskflow-api listening on :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
