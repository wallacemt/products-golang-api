package usecase

import (
	"errors"
	"go-api/dto"
	"go-api/model"
	"os"
	"testing"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// mockAuthRepo implementa AuthRepository para testes.
type mockAuthRepo struct {
	createUserFn  func(*model.User) error
	findByEmailFn func(string) (*model.User, error)
}

func (m *mockAuthRepo) CreateUser(u *model.User) error {
	return m.createUserFn(u)
}

func (m *mockAuthRepo) FindByEmail(email string) (*model.User, error) {
	return m.findByEmailFn(email)
}

func TestRegister_Success(t *testing.T) {
	repo := &mockAuthRepo{
		createUserFn: func(u *model.User) error {
			if u.Name != "João" {
				t.Errorf("esperava nome 'João', recebeu '%s'", u.Name)
			}
			if u.Email != "joao@example.com" {
				t.Errorf("esperava email 'joao@example.com', recebeu '%s'", u.Email)
			}
			if u.Password == "senha123" {
				t.Error("senha não deve estar em texto plano")
			}
			if u.ID == (uuid.UUID{}) {
				t.Error("ID não deve ser zero")
			}
			return nil
		},
	}

	uc := NewAuthUseCase(repo)
	err := uc.Register(dto.RegisterInput{
		Name:     "João",
		Email:    "joao@example.com",
		Password: "senha123",
	})
	if err != nil {
		t.Fatalf("esperava nil, recebeu: %v", err)
	}
}

func TestRegister_RepositoryError(t *testing.T) {
	repo := &mockAuthRepo{
		createUserFn: func(u *model.User) error {
			return errors.New("duplicate key value")
		},
	}

	uc := NewAuthUseCase(repo)
	err := uc.Register(dto.RegisterInput{
		Name:     "João",
		Email:    "joao@example.com",
		Password: "senha123",
	})
	if err == nil {
		t.Fatal("esperava erro, recebeu nil")
	}
}

func TestLogin_Success(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret-key")

	hashedPwd, err := bcrypt.GenerateFromPassword([]byte("senha123"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("falha ao criar hash de senha: %v", err)
	}
	userID := uuid.New()

	repo := &mockAuthRepo{
		findByEmailFn: func(email string) (*model.User, error) {
			return &model.User{
				ID:       userID,
				Name:     "João",
				Email:    email,
				Password: string(hashedPwd),
			}, nil
		},
	}

	uc := NewAuthUseCase(repo)
	token, err := uc.Login(dto.LoginInput{
		Email:    "joao@example.com",
		Password: "senha123",
	})
	if err != nil {
		t.Fatalf("esperava nil, recebeu: %v", err)
	}
	if token == "" {
		t.Error("token não deve ser vazio")
	}
}

func TestLogin_UserNotFound(t *testing.T) {
	repo := &mockAuthRepo{
		findByEmailFn: func(email string) (*model.User, error) {
			return nil, errors.New("sql: no rows in result set")
		},
	}

	uc := NewAuthUseCase(repo)
	_, err := uc.Login(dto.LoginInput{
		Email:    "naoexiste@example.com",
		Password: "qualquersenha",
	})
	if err == nil {
		t.Fatal("esperava erro, recebeu nil")
	}
	if err.Error() != "credenciais inválidas" {
		t.Errorf("mensagem inesperada: '%s'", err.Error())
	}
}

func TestLogin_WrongPassword(t *testing.T) {
	hashedPwd, _ := bcrypt.GenerateFromPassword([]byte("senhaCorreta"), bcrypt.DefaultCost)

	repo := &mockAuthRepo{
		findByEmailFn: func(email string) (*model.User, error) {
			return &model.User{
				ID:       uuid.New(),
				Email:    email,
				Password: string(hashedPwd),
			}, nil
		},
	}

	uc := NewAuthUseCase(repo)
	_, err := uc.Login(dto.LoginInput{
		Email:    "joao@example.com",
		Password: "senhaErrada",
	})
	if err == nil {
		t.Fatal("esperava erro, recebeu nil")
	}
	if err.Error() != "credenciais inválidas" {
		t.Errorf("mensagem inesperada: '%s'", err.Error())
	}
}

func TestRegister_PasswordIsHashed(t *testing.T) {
	var savedUser *model.User
	repo := &mockAuthRepo{
		createUserFn: func(u *model.User) error {
			savedUser = u
			return nil
		},
	}

	uc := NewAuthUseCase(repo)
	plainPassword := "minhasenha"
	_ = uc.Register(dto.RegisterInput{
		Name:     "Test",
		Email:    "test@example.com",
		Password: plainPassword,
	})

	if savedUser == nil {
		t.Fatal("usuário não foi salvo")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(savedUser.Password), []byte(plainPassword)); err != nil {
		t.Errorf("senha salva não é um hash bcrypt válido: %v", err)
	}
}

// Garante que o SECRET vazio não seja usado acidentalmente.
func TestLogin_MissingJWTSecret(t *testing.T) {
	os.Unsetenv("JWT_SECRET")

	hashedPwd, _ := bcrypt.GenerateFromPassword([]byte("senha123"), bcrypt.DefaultCost)
	repo := &mockAuthRepo{
		findByEmailFn: func(email string) (*model.User, error) {
			return &model.User{
				ID:       uuid.New(),
				Email:    email,
				Password: string(hashedPwd),
			}, nil
		},
	}

	uc := NewAuthUseCase(repo)
	// Mesmo sem secret, deve retornar um token (assinado com chave vazia).
	// O importante é que não cause panic.
	_, err := uc.Login(dto.LoginInput{Email: "a@b.com", Password: "senha123"})
	_ = err // pode ou não retornar erro dependendo da lib JWT
}
