package utils

import (
	"errors"
	"os"
	"slices"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type JWTClaims struct {
	UserID uint   `json:"user_id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

const minSecretLength = 32

// publicSecrets pernah tertulis di repo ini, jadi siapa pun bisa memakainya untuk memalsukan token.
var publicSecrets = []string{
	"default_secret_change_in_production",
	"your_super_secret_jwt_key_change_in_production",
	"your_secret_key_min_32_chars",
}

// CheckJWTSecret dipanggil saat server mulai, supaya aplikasi tidak pernah jalan dengan kunci yang bisa ditebak.
func CheckJWTSecret(secret string) error {
	if len(secret) < minSecretLength || slices.Contains(publicSecrets, secret) {
		return errors.New("JWT_SECRET kosong, kurang dari 32 karakter, atau masih memakai contoh. Buat kunci baru dengan: openssl rand -hex 32")
	}
	return nil
}

func GenerateToken(userID uint, email, role string) (string, error) {
	claims := JWTClaims{
		UserID: userID,
		Email:  email,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(os.Getenv("JWT_SECRET")))
}

func ValidateToken(tokenStr string) (*JWTClaims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(os.Getenv("JWT_SECRET")), nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*JWTClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}

	return claims, nil
}
