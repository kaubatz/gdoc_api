package service

import (
	"errors"
	"strconv"
	"strings"
	"time"

	"gdoc-api/src/infra/repository"
	"gdoc-api/src/model"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

const tokenIssuer = "gdoc-api"

// hash usado quando o e-mail não existe, para o tempo de resposta não revelar isso
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("dummy-password"), bcrypt.DefaultCost)

var errInvalidCredentials = &UnauthorizedError{Message: "Email ou senha inválidos"}

type AuthService struct {
	userRepository repository.UserRepository
	tokenSecret    []byte
	tokenTTL       time.Duration
}

func NewAuthService(userRepository repository.UserRepository, tokenSecret string, tokenTTL time.Duration) AuthService {
	return AuthService{
		userRepository: userRepository,
		tokenSecret:    []byte(tokenSecret),
		tokenTTL:       tokenTTL,
	}
}

// valida e-mail e senha e devolve o usuário, o token e sua expiração
func (a *AuthService) Login(email, password string) (model.User, string, time.Time, error) {
	email = strings.TrimSpace(email)

	if email == "" || password == "" {
		return model.User{}, "", time.Time{}, invalid("Email e Password são obrigatórios")
	}

	user, err := a.userRepository.GetByEmail(email)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		bcrypt.CompareHashAndPassword(dummyHash, []byte(password))
		return model.User{}, "", time.Time{}, errInvalidCredentials
	}
	if err != nil {
		return model.User{}, "", time.Time{}, err
	}

	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
		return model.User{}, "", time.Time{}, errInvalidCredentials
	}

	expiresAt := time.Now().Add(a.tokenTTL)

	token, err := a.generateToken(user, expiresAt)
	if err != nil {
		return model.User{}, "", time.Time{}, err
	}

	return user, token, expiresAt, nil
}

func (a *AuthService) generateToken(user model.User, expiresAt time.Time) (string, error) {
	claims := jwt.MapClaims{
		"iss":   tokenIssuer,
		"sub":   strconv.FormatInt(user.Id, 10),
		"email": user.Email,
		"nivel": user.AccessLevel,
		"iat":   time.Now().Unix(),
		"exp":   expiresAt.Unix(),
	}

	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(a.tokenSecret)
}
