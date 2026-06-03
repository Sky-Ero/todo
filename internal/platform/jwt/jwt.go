package jwt

import (
	"fmt"
	"time"

	"strconv"

	"github.com/golang-jwt/jwt/v5"
)

type HS256Signer struct {
	secretKey []byte
	duration  time.Duration
}

func NewHS256Signer(secret string, duration time.Duration) *HS256Signer {
	return &HS256Signer{
		secretKey: []byte(secret),
		duration:  duration,
	}
}

type contextKey string

const userIDKey contextKey = "user_id"

type UserClaims struct {
	jwt.RegisteredClaims
	UserID string `json:"user_id"`
}

func (m *HS256Signer) SignAccess(userID int64) (string, error) {
	claims := UserClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(m.duration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
		UserID: fmt.Sprintf("%d", userID),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(m.secretKey)
}

func (m *HS256Signer) Parse(tokenStr string) (int64, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &UserClaims{}, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return m.secretKey, nil
	})

	if err != nil {
		return 0, err
	}

	claims, ok := token.Claims.(*UserClaims)
	if !ok || !token.Valid {
		return 0, fmt.Errorf("invalid token")
	}

	userID, err := strconv.ParseInt(claims.UserID, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid user id in claims: %w", err)
	}

	return userID, nil
}
