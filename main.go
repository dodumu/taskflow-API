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

	// Serve the frontend as static files. This is registered on the
	// catch-all "/" pattern, which Go's ServeMux treats as lowest
	// priority — every more specific pattern below (like "GET /tasks")
	// still wins for its exact path, so there's no conflict.
	mux.Handle("/", http.FileServer(http.Dir("static")))

	// Auth routes — no session required to reach these.
	mux.HandleFunc("POST /register", handlers.Register)
	mux.HandleFunc("POST /login", handlers.Login)
	mux.HandleFunc("POST /logout", handlers.Logout)
	mux.HandleFunc("GET /me", middleware.RequireAuth(handlers.Me))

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
