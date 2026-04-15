package api

import (
    "encoding/json"
    "net/http"

	"github.com/go-chi/chi/v5"
    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/prathamesh152/taskflow/internal/auth"
)

// JSON structure we expect from the client
type RegisterRequest struct {
    Name     string `json:"name"`
    Email    string `json:"email"`
    Password string `json:"password"`
}

// HandleRegister 
func HandleRegister(pool *pgxpool.Pool) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        // Decode the incoming JSON into struct
        var req RegisterRequest
        if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
            http.Error(w, "Invalid JSON format", http.StatusBadRequest)
            return
        }
        
        // TODO: checking if the email is valid, password length > 8, etc.

        // Hash the password
        hashedPassword, err := auth.HashPassword(req.Password)
        if err != nil {
            http.Error(w, "Internal server error", http.StatusInternalServerError)
            return
        }

        // Insert the user into the database . returns the newly generated UUID
        var newUserID string
        sql := `INSERT INTO users (name, email, password) VALUES ($1, $2, $3) RETURNING id`

        err = pool.QueryRow(r.Context(), sql, req.Name, req.Email, hashedPassword).Scan(&newUserID)
		// If the email already exists, throw error
        if err != nil {
            http.Error(w, "Could not create user (email might already exist)", http.StatusConflict)
            return
        }

        //Success 
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusCreated) // 201 Created

        //Return the new ID as JSON
        response := map[string]string{"id": newUserID, "message": "User registered successfully"}
        json.NewEncoder(w).Encode(response)
    }
}

//expected JSON for logging in
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// HandleLogin requires the database pool AND our JWT secret key
func HandleLogin(pool *pgxpool.Pool, jwtSecret string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req LoginRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON format", http.StatusBadRequest)
			return
		}

		//Look up the user in the database by email
		var storedID, storedHash, storedName string
		sql := `SELECT id, password, name FROM users WHERE email = $1`
		
		err := pool.QueryRow(r.Context(), sql, req.Email).Scan(&storedID, &storedHash, &storedName)
		if err != nil {
			http.Error(w, "Invalid email or password", http.StatusUnauthorized)
			return
		}

		//Verify the password
		if !auth.CheckPasswordHash(req.Password, storedHash) {
			http.Error(w, "Invalid email or password", http.StatusUnauthorized)
			return
		}

		//Generate the JWT
		tokenString, err := auth.GenerateToken(storedID, req.Email, jwtSecret)
		if err != nil {
			http.Error(w, "Could not generate token", http.StatusInternalServerError)
			return
		}

		//Send the success response!
		w.Header().Set("Content-Type", "application/json")
		response := map[string]interface{}{
			"token": tokenString,
			"user": map[string]string{
				"id":    storedID,
				"name":  storedName,
				"email": req.Email,
			},
		}
		json.NewEncoder(w).Encode(response)
	}
}

// HandleListProjects
func HandleListProjects(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Extract the user ID from the context
		userID := r.Context().Value(userContextKey).(string)
		
		w.Header().Set("Content-Type", "application/json")
		response := map[string]string{
			"message": "Welcome to the protected projects area!",
			"your_id": userID,
		}
		json.NewEncoder(w).Encode(response)
	}
}

//expected JSON for a new project
type CreateProjectRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"` // optional
}

func HandleCreateProject(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 2. Decode the incoming JSON
		var req CreateProjectRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON format", http.StatusBadRequest)
			return
		}

		//validate required fields
		if req.Name == "" {
			http.Error(w, "Project name is required", http.StatusBadRequest)
			return
		}

		//get the User ID from AuthMiddleware
		userID := r.Context().Value(userContextKey).(string)

		//Insert the new project into the database
		var projectID string
		sql := `
			INSERT INTO projects (name, description, owner_id) 
			VALUES ($1, $2, $3) 
			RETURNING id
		`
		
		err := pool.QueryRow(r.Context(), sql, req.Name, req.Description, userID).Scan(&projectID)
		if err != nil {
			http.Error(w, "Failed to create project", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated) // 201 Created
		
		response := map[string]string{
			"id":          projectID,
			"name":        req.Name,
			"description": req.Description,
			"owner_id":    userID,
			"message":     "Project created successfully!",
		}
		json.NewEncoder(w).Encode(response)
	}
}

//expected JSON for a new task
type CreateTaskRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      string `json:"status"`   // "todo", "in_progress", or "done"
	Priority    string `json:"priority"` // "low", "medium", or "high"
}

func HandleCreateTask(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		//Extract the Project ID from the URL
		projectIDStr := chi.URLParam(r, "id")
		if projectIDStr == "" {
			http.Error(w, "Project ID is required in the URL", http.StatusBadRequest)
			return
		}

		//Decode the incoming JSON
		var req CreateTaskRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON format", http.StatusBadRequest)
			return
		}

		if req.Title == "" {
			http.Error(w, "Task title is required", http.StatusBadRequest)
			return
		}

		//defaults 
		if req.Status == "" {
			req.Status = "todo"
		}
		if req.Priority == "" {
			req.Priority = "medium"
		}

		//Insert the Task into the database
		var taskID string
		sql := `
			INSERT INTO tasks (title, description, status, priority, project_id) 
			VALUES ($1, $2, $3, $4, $5) 
			RETURNING id
		`
		
		err := pool.QueryRow(r.Context(), sql, req.Title, req.Description, req.Status, req.Priority, projectIDStr).Scan(&taskID)
		if err != nil {
			http.Error(w, "Failed to create task. Check if project ID is valid.", http.StatusInternalServerError)
			return
		}
		
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated) // 201 Created
		
		response := map[string]string{
			"id":         taskID,
			"title":      req.Title,
			"status":     req.Status,
			"project_id": projectIDStr,
			"message":    "Task created successfully!",
		}
		json.NewEncoder(w).Encode(response)
	}
}