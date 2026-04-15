package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/prathamesh152/taskflow/internal/db"
	"github.com/prathamesh152/taskflow/internal/api"

	// Import the migration libraries
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func main() {
	//DATABASE_URL from environment variable
	dbURL := os.Getenv("DATABASE_URL")
	
	// fallback to localhost if blank
	if dbURL == "" {
		fmt.Println("No DATABASE_URL environment variable found. Falling back to localhost.")
		dbURL = "postgres://postgres:secretpassword@localhost:5432/taskflow?sslmode=disable"
	}

	fmt.Println("Connecting to database...")
	ctx := context.Background()
	
	pool, err := db.NewPool(ctx, dbURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v\n", err) 
	}
	defer pool.Close() 

	fmt.Println("Successfully connected to the database!")

	// ---MIGRATIONS ---
	fmt.Println("Running database migrations...")
	m, err := migrate.New("file://migrations", dbURL)
	if err != nil {
		log.Fatalf("Could not create migration instance: %v", err)
	}
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		log.Fatalf("Could not run up migrations: %v", err)
	}
	fmt.Println("Database migrated successfully!")
	// ---------------------------------

	jwtSecret := "super_secret_assignment_key_123"

	r := chi.NewRouter()
	r.Use(middleware.Logger)

	// --- PUBLIC ROUTES ---
	r.Get("/health", func(w http.ResponseWriter, req *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("API and Database are up and running!"))
	})
	r.Post("/auth/register", api.HandleRegister(pool))
	r.Post("/auth/login", api.HandleLogin(pool, jwtSecret))

	// --- PROTECTED ROUTES ---
	r.Group(func(r chi.Router) {
		r.Use(api.AuthMiddleware(jwtSecret))
		
		r.Get("/projects/test", api.HandleListProjects(pool)) 
		r.Post("/projects", api.HandleCreateProject(pool))
		
		// --- NEW ROUTE: Create Task ---
		r.Post("/projects/{id}/tasks", api.HandleCreateTask(pool))
	})

	port := "4000"
	fmt.Printf("Starting server on port %s...\n", port)
	err = http.ListenAndServe(":"+port, r)
	if err != nil {
		log.Fatalf("Server failed to start: %v\n", err)
	}
}