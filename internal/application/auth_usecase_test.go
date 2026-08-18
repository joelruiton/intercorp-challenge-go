package application

import (
	"testing"

	"github.com/interseguro/qr-api/internal/domain"
)

type fakeIssuer struct{}

func (f *fakeIssuer) Issue(username string) (string, error) {
	return "fake-token-for-" + username, nil
}

func TestLogin_ValidCredentials_ReturnsToken(t *testing.T) {
	uc := NewAuthUseCase(&fakeIssuer{}, "admin", "admin123")
	token, err := uc.Login(domain.Credentials{Username: "admin", Password: "admin123"})
	if err != nil {
		t.Fatalf("no se esperaba error: %v", err)
	}
	if token != "fake-token-for-admin" {
		t.Errorf("token inesperado: %s", token)
	}
}

func TestLogin_InvalidCredentials_ReturnsError(t *testing.T) {
	uc := NewAuthUseCase(&fakeIssuer{}, "admin", "admin123")
	_, err := uc.Login(domain.Credentials{Username: "admin", Password: "wrong"})
	if err != domain.ErrInvalidCredentials {
		t.Errorf("se esperaba ErrInvalidCredentials, se obtuvo: %v", err)
	}
}
