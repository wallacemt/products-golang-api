package controller

import (
	"bytes"
	"encoding/json"
	"errors"
	"go-api/model"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

// mockProductUseCase implementa productUseCase para testes.
type mockProductUseCase struct {
	getProductsFn  func() ([]model.Product, error)
	createFn       func(model.Product) (model.Product, error)
	getByIdFn      func(int) (*model.Product, error)
	updateFn       func(int, model.Product) (model.Product, error)
	deleteFn       func(int) error
}

func (m *mockProductUseCase) GetProducts() ([]model.Product, error) { return m.getProductsFn() }
func (m *mockProductUseCase) CreateProduct(p model.Product) (model.Product, error) { return m.createFn(p) }
func (m *mockProductUseCase) GetProductById(id int) (*model.Product, error) { return m.getByIdFn(id) }
func (m *mockProductUseCase) UpdateProduct(id int, p model.Product) (model.Product, error) { return m.updateFn(id, p) }
func (m *mockProductUseCase) DeleteProduct(id int) error { return m.deleteFn(id) }

func newProductTestRouter(c *productController) *gin.Engine {
	r := gin.New()
	r.GET("/products", c.GetProducts)
	r.GET("/product/:id", c.GetProductById)
	r.POST("/product", c.CreateProduct)
	r.PUT("/product/:id", c.UpdateProduct)
	r.DELETE("/product/:id", c.DeleteById)
	return r
}

func TestGetProducts_Returns200(t *testing.T) {
	uc := &mockProductUseCase{
		getProductsFn: func() ([]model.Product, error) {
			return []model.Product{{ID: 1, Name: "A", Price: 10}}, nil
		},
	}
	router := newProductTestRouter(NewProductController(uc))

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/products", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("esperava 200, recebeu %d", w.Code)
	}
}

func TestGetProducts_Error(t *testing.T) {
	uc := &mockProductUseCase{
		getProductsFn: func() ([]model.Product, error) {
			return nil, errors.New("db error")
		},
	}
	router := newProductTestRouter(NewProductController(uc))

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/products", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("esperava 500, recebeu %d", w.Code)
	}
}

func TestCreateProduct_ValidInput(t *testing.T) {
	uc := &mockProductUseCase{
		createFn: func(p model.Product) (model.Product, error) {
			p.ID = 99
			return p, nil
		},
	}
	router := newProductTestRouter(NewProductController(uc))

	body, _ := json.Marshal(model.Product{Name: "Produto X", Price: 49.9})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/product", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("esperava 201, recebeu %d", w.Code)
	}

	var resp model.Product
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.ID != 99 {
		t.Errorf("esperava ID 99, recebeu %d", resp.ID)
	}
}

func TestCreateProduct_InvalidJSON(t *testing.T) {
	uc := &mockProductUseCase{}
	router := newProductTestRouter(NewProductController(uc))

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/product", bytes.NewBufferString(`bad`))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("esperava 400, recebeu %d", w.Code)
	}
}

func TestGetProductById_Found(t *testing.T) {
	uc := &mockProductUseCase{
		getByIdFn: func(id int) (*model.Product, error) {
			return &model.Product{ID: id, Name: "Produto", Price: 15}, nil
		},
	}
	router := newProductTestRouter(NewProductController(uc))

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/product/1", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("esperava 200, recebeu %d", w.Code)
	}
}

func TestGetProductById_NotFound(t *testing.T) {
	uc := &mockProductUseCase{
		getByIdFn: func(id int) (*model.Product, error) { return nil, nil },
	}
	router := newProductTestRouter(NewProductController(uc))

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/product/999", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("esperava 404, recebeu %d", w.Code)
	}
}

func TestGetProductById_InvalidId(t *testing.T) {
	uc := &mockProductUseCase{}
	router := newProductTestRouter(NewProductController(uc))

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/product/abc", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("esperava 400, recebeu %d", w.Code)
	}
}

func TestUpdateProduct_ValidInput(t *testing.T) {
	uc := &mockProductUseCase{
		updateFn: func(id int, p model.Product) (model.Product, error) {
			return model.Product{ID: id, Name: p.Name, Price: p.Price}, nil
		},
	}
	router := newProductTestRouter(NewProductController(uc))

	body, _ := json.Marshal(model.Product{Name: "Atualizado", Price: 88.0})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPut, "/product/1", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("esperava 200, recebeu %d", w.Code)
	}
}

func TestDeleteById_Success(t *testing.T) {
	uc := &mockProductUseCase{
		deleteFn: func(id int) error { return nil },
	}
	router := newProductTestRouter(NewProductController(uc))

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodDelete, "/product/1", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("esperava 200, recebeu %d", w.Code)
	}
}

func TestDeleteById_NotFound(t *testing.T) {
	uc := &mockProductUseCase{
		deleteFn: func(id int) error {
			return errors.New("produto com id 999 não encontrado")
		},
	}
	router := newProductTestRouter(NewProductController(uc))

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodDelete, "/product/999", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("esperava 500, recebeu %d", w.Code)
	}
}

func TestDeleteById_InvalidId(t *testing.T) {
	uc := &mockProductUseCase{}
	router := newProductTestRouter(NewProductController(uc))

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodDelete, "/product/xyz", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("esperava 400, recebeu %d", w.Code)
	}
}
