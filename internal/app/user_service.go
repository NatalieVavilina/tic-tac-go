package app

import (
	"errors"
	"strings"

	"tic-tac/internal/domain"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type UserRepository interface {
	Create(user domain.User) error
	GetByLogin(login string) (domain.User, error)
	GetByUUID(uuid string) (domain.User, error)
}

type UserService struct {
	repository UserRepository
}

func NewUserService(repository UserRepository) *UserService {
	return &UserService{
		repository: repository,
	}
}

func (s *UserService) Create(login, password string) error {
	if strings.TrimSpace(login) == "" || password == "" {
		return errors.New("login and password are required")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)

	if err != nil {
		return err
	}

	user := domain.User{
		UUID:     uuid.NewString(),
		Login:    login,
		Password: string(hashedPassword),
	}

	return s.repository.Create(user)
}

func (s *UserService) GetByLogin(login string) (domain.User, error) {
	return s.repository.GetByLogin(login)
}

func (s *UserService) GetByUUID(uuid string) (domain.User, error) {
	return s.repository.GetByUUID(uuid)
}
