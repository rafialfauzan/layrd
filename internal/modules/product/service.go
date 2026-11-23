package product

import (
	"context"
	"errors"
	"strings"

	"gorm.io/gorm"
)

var (
	ErrProductSKUExists = errors.New("product SKU already exists")
	ErrProductHasSales  = errors.New("product has sales and cannot be deleted")
	ErrInvalidProduct   = errors.New("invalid product data")
	ErrEmptyUpdate      = errors.New("product update has no fields")
)

type Service interface {
	GetProducts(ctx context.Context, page, limit int) ([]Product, int64, error)
	GetProductByID(ctx context.Context, id uint) (*Product, error)
	CreateProduct(ctx context.Context, req *CreateProductRequest) (*Product, error)
	UpdateProduct(ctx context.Context, id uint, req *UpdateProductRequest) (*Product, error)
	DeleteProduct(ctx context.Context, id uint) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) GetProducts(ctx context.Context, page, limit int) ([]Product, int64, error) {
	return s.repo.FindAll(ctx, page, limit, nil, "id desc")
}

func (s *service) GetProductByID(ctx context.Context, id uint) (*Product, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *service) CreateProduct(ctx context.Context, req *CreateProductRequest) (*Product, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" || req.Price == nil {
		return nil, ErrInvalidProduct
	}

	product := &Product{
		Name:        name,
		SKU:         normalizeSKU(req.SKU),
		Description: req.Description,
		Price:       *req.Price,
		Stock:       req.Stock,
	}
	if err := s.repo.Create(ctx, product); err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, ErrProductSKUExists
		}
		return nil, err
	}

	return product, nil
}

func (s *service) UpdateProduct(ctx context.Context, id uint, req *UpdateProductRequest) (*Product, error) {
	product, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	updated := false
	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name == "" {
			return nil, ErrInvalidProduct
		}
		product.Name = name
		updated = true
	}
	if req.SKU != nil {
		product.SKU = normalizeSKU(*req.SKU)
		updated = true
	}
	if req.Description != nil {
		product.Description = *req.Description
		updated = true
	}
	if req.Price != nil {
		product.Price = *req.Price
		updated = true
	}
	if req.Stock != nil {
		product.Stock = *req.Stock
		updated = true
	}
	if !updated {
		return nil, ErrEmptyUpdate
	}

	if err := s.repo.Update(ctx, product); err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, ErrProductSKUExists
		}
		return nil, err
	}

	return product, nil
}

func (s *service) DeleteProduct(ctx context.Context, id uint) error {
	err := s.repo.Delete(ctx, id)
	if errors.Is(err, gorm.ErrForeignKeyViolated) {
		return ErrProductHasSales
	}
	return err
}

func normalizeSKU(sku string) *string {
	sku = strings.TrimSpace(sku)
	if sku == "" {
		return nil
	}
	return &sku
}
