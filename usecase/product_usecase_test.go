package usecase

import (
	"errors"
	"go-api/model"
	"testing"
)

// mockProductRepo implementa ProductRepository para testes.
type mockProductRepo struct {
	getProductsFn  func() ([]model.Product, error)
	createFn       func(model.Product) (int, error)
	getByIdFn      func(int) (*model.Product, error)
	updateByIdFn   func(int, model.Product) (model.Product, error)
	deleteByIdFn   func(int) error
}

func (m *mockProductRepo) GetProducts() ([]model.Product, error)                   { return m.getProductsFn() }
func (m *mockProductRepo) CreateProduct(p model.Product) (int, error)              { return m.createFn(p) }
func (m *mockProductRepo) GetById(id int) (*model.Product, error)                  { return m.getByIdFn(id) }
func (m *mockProductRepo) UpdateById(id int, p model.Product) (model.Product, error) { return m.updateByIdFn(id, p) }
func (m *mockProductRepo) DeleteById(id int) error                                 { return m.deleteByIdFn(id) }

func TestGetProducts_Success(t *testing.T) {
	expected := []model.Product{
		{ID: 1, Name: "Produto A", Price: 10.0},
		{ID: 2, Name: "Produto B", Price: 20.0},
	}
	repo := &mockProductRepo{
		getProductsFn: func() ([]model.Product, error) { return expected, nil },
	}

	uc := NewProductUseCase(repo)
	products, err := uc.GetProducts()
	if err != nil {
		t.Fatalf("esperava nil, recebeu: %v", err)
	}
	if len(products) != len(expected) {
		t.Errorf("esperava %d produtos, recebeu %d", len(expected), len(products))
	}
}

func TestGetProducts_Error(t *testing.T) {
	repo := &mockProductRepo{
		getProductsFn: func() ([]model.Product, error) {
			return nil, errors.New("database error")
		},
	}

	uc := NewProductUseCase(repo)
	_, err := uc.GetProducts()
	if err == nil {
		t.Fatal("esperava erro, recebeu nil")
	}
}

func TestCreateProduct_Success(t *testing.T) {
	repo := &mockProductRepo{
		createFn: func(p model.Product) (int, error) { return 42, nil },
	}

	uc := NewProductUseCase(repo)
	result, err := uc.CreateProduct(model.Product{Name: "Novo Produto", Price: 99.9})
	if err != nil {
		t.Fatalf("esperava nil, recebeu: %v", err)
	}
	if result.ID != 42 {
		t.Errorf("esperava ID 42, recebeu %d", result.ID)
	}
	if result.Name != "Novo Produto" {
		t.Errorf("esperava nome 'Novo Produto', recebeu '%s'", result.Name)
	}
}

func TestCreateProduct_Error(t *testing.T) {
	repo := &mockProductRepo{
		createFn: func(p model.Product) (int, error) {
			return 0, errors.New("constraint violation")
		},
	}

	uc := NewProductUseCase(repo)
	_, err := uc.CreateProduct(model.Product{Name: "X", Price: 1.0})
	if err == nil {
		t.Fatal("esperava erro, recebeu nil")
	}
}

func TestGetProductById_Found(t *testing.T) {
	expected := &model.Product{ID: 5, Name: "Produto C", Price: 30.0}
	repo := &mockProductRepo{
		getByIdFn: func(id int) (*model.Product, error) {
			if id != 5 {
				t.Errorf("esperava id 5, recebeu %d", id)
			}
			return expected, nil
		},
	}

	uc := NewProductUseCase(repo)
	product, err := uc.GetProductById(5)
	if err != nil {
		t.Fatalf("esperava nil, recebeu: %v", err)
	}
	if product == nil {
		t.Fatal("esperava produto, recebeu nil")
	}
	if product.ID != expected.ID {
		t.Errorf("esperava ID %d, recebeu %d", expected.ID, product.ID)
	}
}

func TestGetProductById_NotFound(t *testing.T) {
	repo := &mockProductRepo{
		getByIdFn: func(id int) (*model.Product, error) { return nil, nil },
	}

	uc := NewProductUseCase(repo)
	product, err := uc.GetProductById(999)
	if err != nil {
		t.Fatalf("esperava nil, recebeu: %v", err)
	}
	if product != nil {
		t.Error("esperava nil para produto não encontrado")
	}
}

func TestUpdateProduct_Success(t *testing.T) {
	updated := model.Product{ID: 3, Name: "Atualizado", Price: 55.0}
	repo := &mockProductRepo{
		updateByIdFn: func(id int, p model.Product) (model.Product, error) {
			return updated, nil
		},
	}

	uc := NewProductUseCase(repo)
	result, err := uc.UpdateProduct(3, model.Product{Name: "Atualizado", Price: 55.0})
	if err != nil {
		t.Fatalf("esperava nil, recebeu: %v", err)
	}
	if result.Name != "Atualizado" {
		t.Errorf("esperava nome 'Atualizado', recebeu '%s'", result.Name)
	}
}

func TestDeleteProduct_Success(t *testing.T) {
	repo := &mockProductRepo{
		deleteByIdFn: func(id int) error { return nil },
	}

	uc := NewProductUseCase(repo)
	if err := uc.DeleteProduct(1); err != nil {
		t.Fatalf("esperava nil, recebeu: %v", err)
	}
}

func TestDeleteProduct_NotFound(t *testing.T) {
	repo := &mockProductRepo{
		deleteByIdFn: func(id int) error {
			return errors.New("produto com id 999 não encontrado")
		},
	}

	uc := NewProductUseCase(repo)
	err := uc.DeleteProduct(999)
	if err == nil {
		t.Fatal("esperava erro, recebeu nil")
	}
}
