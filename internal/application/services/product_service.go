package services

import (
	"context"
	"errors"
	"lldeo-be/internal/domain/entities"
	"lldeo-be/internal/domain/ports"
)

var (
	ErrProductNotFound = errors.New("product not found")
	ErrInvalidProduct  = errors.New("invalid product data")
)

// ProductService handles product business logic
type ProductService struct {
	productRepo ports.ProductRepository
}

// NewProductService creates a new product service
func NewProductService(productRepo ports.ProductRepository) *ProductService {
	return &ProductService{
		productRepo: productRepo,
	}
}

// CreateProduct creates a new product
func (s *ProductService) CreateProduct(ctx context.Context, product *entities.Product) error {
	if product.Name == "" || product.Price <= 0 {
		return ErrInvalidProduct
	}
	return s.productRepo.Create(ctx, product)
}

// GetProduct retrieves a product by ID
func (s *ProductService) GetProduct(ctx context.Context, id uint) (*entities.Product, error) {
	product, err := s.productRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if product == nil {
		return nil, ErrProductNotFound
	}
	return product, nil
}

// GetAllProducts retrieves all products
func (s *ProductService) GetAllProducts(ctx context.Context) ([]*entities.Product, error) {
	return s.productRepo.GetAll(ctx)
}

// UpdateProduct updates an existing product
func (s *ProductService) UpdateProduct(ctx context.Context, product *entities.Product) error {
	if product.ID == 0 || product.Name == "" || product.Price <= 0 {
		return ErrInvalidProduct
	}
	return s.productRepo.Update(ctx, product)
}

// DeleteProduct deletes a product by ID
func (s *ProductService) DeleteProduct(ctx context.Context, id uint) error {
	// Check if product exists before deleting
	_, err := s.productRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	return s.productRepo.Delete(ctx, id)
}

// GetProductsByCategory retrieves products by category
func (s *ProductService) GetProductsByCategory(ctx context.Context, category string) ([]*entities.Product, error) {
	return s.productRepo.GetByCategory(ctx, category)
}
