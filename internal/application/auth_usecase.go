package application

import "github.com/interseguro/qr-api/internal/domain"

// AuthUseCase valida credenciales contra un usuario de demostración
// (configurado por variables de entorno) y emite un token JWT.
//
// NOTA: para este challenge se usa un único usuario de demo comparado en
// texto plano vía variables de entorno, ya que el objetivo es proteger
// las rutas con JWT, no implementar gestión de usuarios. En un sistema
// real, la verificación de credenciales viviría en un puerto propio
// (ej. UserRepository) con hashing de contraseñas (bcrypt/argon2).
type AuthUseCase struct {
	issuer       domain.TokenIssuer
	demoUsername string
	demoPassword string
}

// NewAuthUseCase construye el caso de uso de autenticación.
func NewAuthUseCase(issuer domain.TokenIssuer, demoUsername, demoPassword string) *AuthUseCase {
	return &AuthUseCase{issuer: issuer, demoUsername: demoUsername, demoPassword: demoPassword}
}

// Login valida las credenciales y retorna un token JWT firmado.
func (uc *AuthUseCase) Login(creds domain.Credentials) (string, error) {
	if creds.Username != uc.demoUsername || creds.Password != uc.demoPassword {
		return "", domain.ErrInvalidCredentials
	}
	return uc.issuer.Issue(creds.Username)
}
