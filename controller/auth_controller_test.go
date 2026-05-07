package controller

import (
	"bytes"
	"encoding/json"
	"errors"
	"go-api/dto"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func init() {
	gin.SetMode(gin.TestMode)
}

// mockAuthUseCase implementa authUseCase para testes.
type mockAuthUseCase struct {
	registerFn func(dto.RegisterInput) error
	loginFn    func(dto.LoginInput) (string, error)
}

func (m *mockAuthUseCase) Register(input dto.RegisterInput) error { return m.registerFn(input) }
func (m *mockAuthUseCase) Login(input dto.LoginInput) (string, error) { return m.loginFn(input) }

func newTestRouter(controller *AuthController) *gin.Engine {
	r := gin.New()
	r.POST("/register", controller.Register)
	r.POST("/login", controller.Login)
	return r
}

func TestRegister_ValidInput(t *testing.T) {
	uc := &mockAuthUseCase{
		registerFn: func(input dto.RegisterInput) error { return nil },
	}
	router := newTestRouter(NewAuthController(uc))

	body, _ := json.Marshal(map[string]string{
		"name":     "João",
		"email":    "joao@example.com",
		"password": "senha123",
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("esperava 201, recebeu %d — body: %s", w.Code, w.Body.String())
	}
}

func TestRegister_InvalidJSON(t *testing.T) {
	uc := &mockAuthUseCase{}
	router := newTestRouter(NewAuthController(uc))

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewBufferString(`{invalid}`))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("esperava 400, recebeu %d", w.Code)
	}
}

func TestRegister_MissingRequiredFields(t *testing.T) {
	uc := &mockAuthUseCase{}
	router := newTestRouter(NewAuthController(uc))

	// Sem campo "name"
	body, _ := json.Marshal(map[string]string{
		"email":    "joao@example.com",
		"password": "senha123",
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("esperava 400, recebeu %d", w.Code)
	}
}

func TestRegister_UsecaseError(t *testing.T) {
	uc := &mockAuthUseCase{
		registerFn: func(input dto.RegisterInput) error {
			return errors.New("email já cadastrado")
		},
	}
	router := newTestRouter(NewAuthController(uc))

	body, _ := json.Marshal(map[string]string{
		"name":     "João",
		"email":    "joao@example.com",
		"password": "senha123",
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("esperava 400, recebeu %d", w.Code)
	}
}

func TestLogin_ValidCredentials(t *testing.T) {
	uc := &mockAuthUseCase{
		loginFn: func(input dto.LoginInput) (string, error) {
			return "jwt-token-mock", nil
		},
	}
	router := newTestRouter(NewAuthController(uc))

	body, _ := json.Marshal(map[string]string{
		"email":    "joao@example.com",
		"password": "senha123",
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("esperava 200, recebeu %d — body: %s", w.Code, w.Body.String())
	}

	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("falha ao parsear resposta: %v", err)
	}
	if resp["token"] != "jwt-token-mock" {
		t.Errorf("esperava token 'jwt-token-mock', recebeu '%s'", resp["token"])
	}
}

func TestLogin_InvalidCredentials(t *testing.T) {
	uc := &mockAuthUseCase{
		loginFn: func(input dto.LoginInput) (string, error) {
			return "", errors.New("credenciais inválidas")
		},
	}
	router := newTestRouter(NewAuthController(uc))

	body, _ := json.Marshal(map[string]string{
		"email":    "joao@example.com",
		"password": "errada",
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("esperava 401, recebeu %d", w.Code)
	}

	// Garante que não há token na resposta de erro (bug antigo)
	var resp map[string]string
	json.Unmarshal(w.Body.Bytes(), &resp)
	if _, hasToken := resp["token"]; hasToken {
		t.Error("resposta de erro não deve conter campo 'token'")
	}
}

func TestLogin_InvalidJSON(t *testing.T) {
	uc := &mockAuthUseCase{}
	router := newTestRouter(NewAuthController(uc))

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewBufferString(`{bad json}`))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("esperava 400, recebeu %d", w.Code)
	}
}
