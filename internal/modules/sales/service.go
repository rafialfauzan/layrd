package sales

import (
	"context"
	"errors"
)

var (
	ErrInsufficientStock = errors.New("insufficient product stock")
	ErrInvalidSale       = errors.New("invalid sale data")
)

type Service interface {
	GetSales(ctx context.Context, page, limit int) ([]SaleResponse, int64, error)
	GetSaleByID(ctx context.Context, id uint) (*SaleResponse, error)
	CreateSale(ctx context.Context, userID uint, req *CreateSaleRequest) (*SaleResponse, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) GetSales(ctx context.Context, page, limit int) ([]SaleResponse, int64, error) {
	return s.repo.List(ctx, page, limit)
}

func (s *service) GetSaleByID(ctx context.Context, id uint) (*SaleResponse, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *service) CreateSale(ctx context.Context, userID uint, req *CreateSaleRequest) (*SaleResponse, error) {
	if req == nil || userID == 0 || req.ProductID == 0 || req.Quantity < 1 {
		return nil, ErrInvalidSale
	}
	return s.repo.Create(ctx, userID, req.ProductID, req.Quantity)
}
