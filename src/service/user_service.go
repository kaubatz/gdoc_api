package service

import (
	"errors"
	"net/mail"
	"strings"
	"time"

	"gdoc-api/src/infra/repository"
	"gdoc-api/src/model"

	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	userRepository repository.UserRepository
}

func NewUserService(userRepository repository.UserRepository) UserService {
	return UserService{
		userRepository: userRepository,
	}
}

func (u *UserService) GetAll() ([]model.User, error) {
	return u.userRepository.GetAll()
}

func (u *UserService) GetById(id int64) (model.User, error) {
	return u.userRepository.GetById(id)
}

func (u *UserService) Post(user *model.User) error {
	user.Id = 0
	user.CreatedAt = time.Time{} // definido pelo servidor

	if err := validateUser(user); err != nil {
		return err
	}

	if user.Password == "" {
		return invalid("Password é obrigatório")
	}

	if err := hashPassword(user); err != nil {
		return err
	}

	return u.userRepository.Post(user)
}

// senha vazia mantém a atual
func (u *UserService) Update(id int64, user *model.User) error {
	user.Id = id

	if err := validateUser(user); err != nil {
		return err
	}

	if user.Password == "" {
		return u.userRepository.Update(user, "senha_hash")
	}

	if err := hashPassword(user); err != nil {
		return err
	}

	return u.userRepository.Update(user)
}

func (u *UserService) Delete(id int64) error {
	return u.userRepository.Delete(id)
}

func validateUser(user *model.User) error {
	user.Name = strings.TrimSpace(user.Name)
	user.Email = strings.ToLower(strings.TrimSpace(user.Email))
	user.AccessLevel = strings.TrimSpace(user.AccessLevel)

	if err := required("Name", user.Name, "Email", user.Email, "AccessLevel", user.AccessLevel); err != nil {
		return err
	}

	if _, err := mail.ParseAddress(user.Email); err != nil {
		return invalid("Email inválido")
	}

	return nil
}

func hashPassword(user *model.User) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if errors.Is(err, bcrypt.ErrPasswordTooLong) {
		return invalid("Password deve ter no máximo 72 bytes")
	}
	if err != nil {
		return err
	}

	user.PasswordHash = string(hash)
	user.Password = ""

	return nil
}
