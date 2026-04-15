package auth

import (
	"time"
	"github.com/golang-jwt/jwt/v5"
)

// GenerateToken creates a new JWT for an authenticated user.
func GenerateToken(userID string, email string, secret string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": userID,
		"email":   email,
		"exp":     time.Now().Add(time.Hour * 24).Unix(), 
	})

	//Sign the token using our secret key
	return token.SignedString([]byte(secret))
}