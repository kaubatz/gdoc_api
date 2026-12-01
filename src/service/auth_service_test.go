package service

import (
	"testing"
	"time"

	"gdoc-api/src/infra/repository"
	"gdoc-api/src/model"

	"github.com/golang-jwt/jwt/v5"
)

func TestGenerateToken(t *testing.T) {
	auth := NewAuthService(repository.UserRepository{}, "segredo-teste", 30*time.Minute)
	user := model.User{Id: 7, Email: "ana@exemplo.com", AccessLevel: "ADMIN"}
	expiresAt := time.Now().Add(30 * time.Minute)

	tokenString, err := auth.generateToken(user, expiresAt)
	if err != nil {
		t.Fatal(err)
	}

	token, err := jwt.Parse(tokenString, func(*jwt.Token) (any, error) { return []byte("segredo-teste"), nil },
		jwt.WithValidMethods([]string{"HS256"}), jwt.WithIssuer(tokenIssuer), jwt.WithExpirationRequired())
	if err != nil {
		t.Fatalf("token inválido: %v", err)
	}

	claims := token.Claims.(jwt.MapClaims)
	if claims["sub"] != "7" || claims["email"] != "ana@exemplo.com" || claims["nivel"] != "ADMIN" {
		t.Errorf("claims inesperadas: %v", claims)
	}

	if exp, _ := claims.GetExpirationTime(); exp.Unix() != expiresAt.Unix() {
		t.Errorf("exp = %v, want %v", exp, expiresAt)
	}

	if _, err := jwt.Parse(tokenString, func(*jwt.Token) (any, error) { return []byte("outro-segredo"), nil }); err == nil {
		t.Error("token aceito com segredo errado")
	}
}

func TestLoginRequiredFields(t *testing.T) {
	auth := NewAuthService(repository.UserRepository{}, "s", time.Minute)

	if _, _, _, err := auth.Login(" ", "x"); err == nil {
		t.Error("esperava erro com email vazio")
	}

	if _, _, _, err := auth.Login("a@b.com", ""); err == nil {
		t.Error("esperava erro com senha vazia")
	}
}
