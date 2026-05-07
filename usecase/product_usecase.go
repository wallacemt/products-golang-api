package usecase

import "go-api/model"

// ProductRepository define o contrato que qualquer repositório de produtos deve implementar.
type ProductRepository interface {
	GetProducts() ([]model.Product, error)
	CreateProduct(product model.Product) (int, error)
	GetById(id int) (*model.Product, error)
	UpdateById(id int, product model.Product) (model.Product, error)
	DeleteById(id int) error
}

type ProductUsecase struct {
	repository ProductRepository
}

func NewProductUseCase(repo ProductRepository) *ProductUsecase {
	return &ProductUsecase{repository: repo}
}

func (pu *ProductUsecase) GetProducts() ([]model.Product, error) {
	return pu.repository.GetProducts()
}

func (pu *ProductUsecase) CreateProduct(product model.Product) (model.Product, error) {
	productId, err := pu.repository.CreateProduct(product)
	if err != nil {
		return model.Product{}, err
	}
	product.ID = productId
	return product, nil
}

func (pu *ProductUsecase) GetProductById(id int) (*model.Product, error) {
	return pu.repository.GetById(id)
}

func (pu *ProductUsecase) UpdateProduct(id int, product model.Product) (model.Product, error) {
	return pu.repository.UpdateById(id, product)
}

func (pu *ProductUsecase) DeleteProduct(id int) error {
	return pu.repository.DeleteById(id)
}
