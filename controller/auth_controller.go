package controller

import (
	"go-api/dto"
	"net/http"

	"github.com/gin-gonic/gin"
)

type authUseCase interface {
	Register(input dto.RegisterInput) error
	Login(input dto.LoginInput) (string, error)
}

type AuthController struct {
	useCase authUseCase
}

func NewAuthController(u authUseCase) *AuthController {
	return &AuthController{useCase: u}
}

func (a *AuthController) Register(ctx *gin.Context) {
	var input dto.RegisterInput

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := a.useCase.Register(input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{"message": "Usuário criado com sucesso!"})
}

func (a *AuthController) Login(ctx *gin.Context) {
	var input dto.LoginInput

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	token, err := a.useCase.Login(input)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"token": token})
}
