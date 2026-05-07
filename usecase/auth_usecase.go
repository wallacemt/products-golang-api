package usecase

import (
	"errors"
	"go-api/dto"
	"go-api/model"
	"go-api/service"

	"github.com/google/uuid"
)

// AuthRepository define o contrato que qualquer repositório de autenticação deve implementar.
type AuthRepository interface {
	CreateUser(user *model.User) error
	FindByEmail(email string) (*model.User, error)
}

type AuthUseCase struct {
	repository AuthRepository
}

func NewAuthUseCase(repo AuthRepository) *AuthUseCase {
	return &AuthUseCase{repository: repo}
}

func (u *AuthUseCase) Register(input dto.RegisterInput) error {
	hashed, err := service.HashPassword(input.Password)
	if err != nil {
		return err
	}

	user := model.User{
		ID:       uuid.New(),
		Name:     input.Name,
		Email:    input.Email,
		Password: hashed,
	}
	return u.repository.CreateUser(&user)
}

func (u *AuthUseCase) Login(input dto.LoginInput) (string, error) {
	user, err := u.repository.FindByEmail(input.Email)
	if err != nil {
		return "", errors.New("credenciais inválidas")
	}

	if err = service.ComparePassword(user.Password, input.Password); err != nil {
		return "", errors.New("credenciais inválidas")
	}

	token, err := service.GenerateToken(user.ID.String())
	if err != nil {
		return "", err
	}

	return token, nil
}
