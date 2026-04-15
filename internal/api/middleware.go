package api

import (
	"context"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

type contextKey string
const userContextKey contextKey = "userID"

// AuthMiddleware creates the security guard for our routes
func AuthMiddleware(jwtSecret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			//Get the Authorization header
			authHeader := r.Header.Get("Authorization")
			
			//Check if it exists
			if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
				http.Error(w, "Unauthorized: Missing or invalid token", http.StatusUnauthorized)
				return
			}

			//Extract token string
			tokenStr := strings.TrimPrefix(authHeader, "Bearer ")

			//Parse and validate the token
			token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
				return []byte(jwtSecret), nil
			})

			if err != nil || !token.Valid {
				http.Error(w, "Unauthorized: Invalid or expired token", http.StatusUnauthorized)
				return
			}

			//Extract the claims
			claims, ok := token.Claims.(jwt.MapClaims)
			if !ok {
				http.Error(w, "Unauthorized: Invalid token claims", http.StatusUnauthorized)
				return
			}

			//Attach the user_id to the Request Context
			ctx := context.WithValue(r.Context(), userContextKey, claims["user_id"])
			
			//Pass the request to the handler
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}