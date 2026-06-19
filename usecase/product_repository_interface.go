package usecase

import "go-api/model"

type ProductRepository interface {
	GetProducts() ([]model.Product, error)
	CreateProduct(product model.Product) (int, error)
	GetProductById(id int) (*model.Product, error)
	DeleteProduct(id int) error
}