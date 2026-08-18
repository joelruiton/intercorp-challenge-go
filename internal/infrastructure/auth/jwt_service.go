package auth

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/interseguro/qr-api/internal/domain"
)

// Implementa domain.TokenIssuer y además expone Validate, usado por el middleware HTTP para proteger rutas.
type JWTService struct {
	secret []byte
	ttl    time.Duration
}

// Crea el servicio JWT con el secreto compartido y el tiempo de vida del token.
func NewJWTService(secret string, ttl time.Duration) *JWTService {
	return &JWTService{secret: []byte(secret), ttl: ttl}
}

// Issue firma un nuevo token JWT (HS256) para el usuario dado.
func (s *JWTService) Issue(username string) (string, error) {
	claims := jwt.RegisteredClaims{
		Subject:   username,
		IssuedAt:  jwt.NewNumericDate(time.Now()),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(s.ttl)),
		Issuer:    "qr-api",
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.secret)
}

// Validate verifica la firma y expiración de un token, retornando el nombre de usuario (subject) si es válido.
func (s *JWTService) Validate(tokenString string) (string, error) {
	claims := &jwt.RegisteredClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (interface{}, error) {
		return s.secret, nil
	})
	if err != nil || !token.Valid {
		return "", domain.ErrInvalidToken
	}
	return claims.Subject, nil
}
