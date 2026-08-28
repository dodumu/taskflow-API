package main

import (
	"log"
	"net/http"
	"os"

	"taskflow-api/database"
	"taskflow-api/handlers"
	"taskflow-api/middleware"
)

func main() {
	// Database path.
	// Locally, this defaults to taskflow.db.
	// On Render, we'll set DATABASE_PATH to a persistent location.
	dbPath := os.Getenv("DATABASE_PATH")
	if dbPath == "" {
		dbPath = "taskflow.db"
	}

	if err := database.Init(dbPath); err != nil {
		log.Fatalf("failed to initialize database: %v", err)
	}
	defer database.Close()

	mux := http.NewServeMux()

	// Serve the frontend as static files.
	mux.Handle("/", http.FileServer(http.Dir("static")))

	// Auth routes — no session required to reach these.
	mux.HandleFunc("POST /register", handlers.Register)
	mux.HandleFunc("POST /login", handlers.Login)
	mux.HandleFunc("POST /logout", handlers.Logout)
	mux.HandleFunc("GET /me", middleware.RequireAuth(handlers.Me))

	// Task routes — every one requires a valid session.
	mux.HandleFunc("POST /tasks", middleware.RequireAuth(handlers.CreateTask))
	mux.HandleFunc("GET /tasks", middleware.RequireAuth(handlers.ListTasks))
	mux.HandleFunc("GET /tasks/{id}", middleware.RequireAuth(handlers.GetTask))
	mux.HandleFunc("PUT /tasks/{id}", middleware.RequireAuth(handlers.UpdateTask))
	mux.HandleFunc("DELETE /tasks/{id}", middleware.RequireAuth(handlers.DeleteTask))

	// Health check endpoint.
	// Render will use this to verify that the application is running.
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	// Render provides the PORT environment variable.
	// For local development, we continue using port 8080.
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	addr := "0.0.0.0:" + port

	log.Printf("taskflow-api listening on %s", addr)

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
