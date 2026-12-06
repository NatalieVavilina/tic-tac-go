package app

import (
	"encoding/base64"
	"errors"
	"strings"

	"tic-tac/internal/api"

	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userService *UserService
}

func NewAuthService(userService *UserService) *AuthService {
	return &AuthService{
		userService: userService,
	}
}

func (s *AuthService) SignUp(request api.SignUpRequest) bool {
	err := s.userService.Create(request.Login, request.Password)

	return err == nil
}

func (s *AuthService) Authorize(header string) (string, error) {
	if !strings.HasPrefix(header, "Basic ") {
		return "", errors.New("invalid authorization header")
	}

	encoded := strings.TrimPrefix(header, "Basic ")

	decoded, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", errors.New("invalid base64")
	}

	credentials := strings.SplitN(string(decoded), ":", 2)

	if len(credentials) != 2 {
		return "", errors.New("invalid credentials")
	}

	login := credentials[0]
	password := credentials[1]

	user, err := s.userService.GetByLogin(login)
	if err != nil {
		return "", errors.New("invalid login or password")
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(user.Password),
		[]byte(password),
	)

	if err != nil {
		return "", errors.New("invalid login or password")
	}

	return user.UUID, nil
}
