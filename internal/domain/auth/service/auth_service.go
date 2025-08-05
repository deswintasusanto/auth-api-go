package service

import (
	"api-my-project/internal/domain/auth/dto"
	"api-my-project/internal/domain/auth/model"
	"api-my-project/internal/domain/auth/repository"
	"errors"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

type AuthService interface {
	Login(req dto.LoginRequest) (string, error)
	Register(req dto.RegisterRequest) error
}

type authService struct {
	repo repository.AuthRepository
}

func NewService(repo repository.AuthRepository) AuthService {
	return &authService{repo: repo}
}

func (s *authService) Register(req dto.RegisterRequest) error {
	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user := model.User{
		Username: req.Username,
		Password: string(hashed),
		Email:    req.Email,
		RoleID:   req.RoleID, 
	}
	return s.repo.CreateUser(user)
}

func (s *authService) Login(req dto.LoginRequest) (string, error) {
	user, err := s.repo.FindByEmail(req.Email)
	if err != nil {
		return "", err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return "", errors.New("invalid password")
	}

	token := fmt.Sprintf("mocked-token-for-user-%d", user.ID) // replace with JWT generator
	return token, nil
}
