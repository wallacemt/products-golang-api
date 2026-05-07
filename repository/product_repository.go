package repository

import (
	"database/sql"
	"fmt"
	"go-api/model"
)

type ProductRepository struct {
	connection *sql.DB
}

func NewProductRepository(connection *sql.DB) *ProductRepository {
	return &ProductRepository{connection: connection}
}

func (pr *ProductRepository) GetProducts() ([]model.Product, error) {
	query := "SELECT id, product_name, price FROM product"
	rows, err := pr.connection.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []model.Product
	for rows.Next() {
		var p model.Product
		if err = rows.Scan(&p.ID, &p.Name, &p.Price); err != nil {
			return nil, err
		}
		products = append(products, p)
	}

	return products, nil
}

func (pr *ProductRepository) CreateProduct(product model.Product) (int, error) {
	query := "INSERT INTO product (product_name, price) VALUES ($1, $2) RETURNING id"

	var id int
	err := pr.connection.QueryRow(query, product.Name, product.Price).Scan(&id)
	if err != nil {
		return 0, err
	}

	return id, nil
}

func (pr *ProductRepository) GetById(id int) (*model.Product, error) {
	query := "SELECT id, product_name, price FROM product WHERE id = $1"

	var product model.Product
	err := pr.connection.QueryRow(query, id).Scan(&product.ID, &product.Name, &product.Price)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &product, nil
}

func (pr *ProductRepository) UpdateById(id int, product model.Product) (model.Product, error) {
	query := "UPDATE product SET product_name = $1, price = $2 WHERE id = $3 RETURNING id, product_name, price"

	var updated model.Product
	err := pr.connection.QueryRow(query, product.Name, product.Price, id).
		Scan(&updated.ID, &updated.Name, &updated.Price)
	if err != nil {
		if err == sql.ErrNoRows {
			return model.Product{}, fmt.Errorf("produto com id %d não encontrado", id)
		}
		return model.Product{}, err
	}

	return updated, nil
}

func (pr *ProductRepository) DeleteById(id int) error {
	result, err := pr.connection.Exec("DELETE FROM product WHERE id = $1", id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("produto com id %d não encontrado", id)
	}

	return nil
}
