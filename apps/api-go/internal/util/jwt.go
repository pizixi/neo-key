package util

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type JWTUtil struct {
	secret     []byte
	expiration time.Duration
}

type Claims struct {
	Username string `json:"username"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

func NewJWTUtil(secret string, expirationMS int64) *JWTUtil {
	return &JWTUtil{
		secret:     []byte(secret),
		expiration: time.Duration(expirationMS) * time.Millisecond,
	}
}

func (j *JWTUtil) GenerateToken(userID uuid.UUID, username, role string) (string, error) {
	now := time.Now()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{
		Username: username,
		Role:     role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(j.expiration)),
		},
	})
	return token.SignedString(j.secret)
}

func (j *JWTUtil) ParseToken(token string) (*Claims, error) {
	parsed, err := jwt.ParseWithClaims(token, &Claims{}, func(_ *jwt.Token) (any, error) {
		return j.secret, nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := parsed.Claims.(*Claims)
	if !ok || !parsed.Valid {
		return nil, jwt.ErrTokenInvalidClaims
	}
	return claims, nil
}

func (j *JWTUtil) ParseTokenSafe(token string) *Claims {
	claims, err := j.ParseToken(token)
	if err != nil {
		return nil
	}
	return claims
}
