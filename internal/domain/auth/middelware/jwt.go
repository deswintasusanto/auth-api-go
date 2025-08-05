package middleware

import (
    "time"
    "github.com/golang-jwt/jwt/v5"
    "api-my-project/internal/domain/auth/model"
)

var jwtKey = []byte("your_secret_key")

func GenerateJWT(user model.User) (string, error) {
    claims := jwt.MapClaims{
        "user_id": user.ID,
        "email":   user.Email,
        "exp":     time.Now().Add(time.Hour * 24).Unix(),
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString(jwtKey)
}
