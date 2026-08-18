package domain

import "errors"

// Retorna cuando el usuario/contraseña no son válidos.
var ErrInvalidCredentials = errors.New("credenciales inválidas")

// Retorna cuando un token JWT es inválido o expiró.
var ErrInvalidToken = errors.New("token inválido o expirado")

// Representa una solicitud de inicio de sesión.
type Credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// Puerto para generar tokens JWT a partir de un nombre de usuario autenticado.
type TokenIssuer interface {
	Issue(username string) (string, error)
}
