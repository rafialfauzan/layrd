package sales

import (
	"context"
	"errors"
	"testing"
)

type testSalesRepository struct {
	userID    uint
	productID uint
	quantity  int
	createErr error
}

func (*testSalesRepository) List(context.Context, int, int) ([]SaleResponse, int64, error) {
	return nil, 0, nil
}

func (*testSalesRepository) FindByID(context.Context, uint) (*SaleResponse, error) {
	return nil, nil
}

func (r *testSalesRepository) Create(_ context.Context, userID, productID uint, quantity int) (*SaleResponse, error) {
	r.userID = userID
	r.productID = productID
	r.quantity = quantity
	if r.createErr != nil {
		return nil, r.createErr
	}
	return &SaleResponse{UserID: userID, ProductID: productID, Quantity: quantity}, nil
}

func TestCreateSaleValidatesAndUsesAuthenticatedUserID(t *testing.T) {
	repo := &testSalesRepository{}
	service := NewService(repo)

	_, err := service.CreateSale(context.Background(), 0, &CreateSaleRequest{ProductID: 2, Quantity: 1})
	if !errors.Is(err, ErrInvalidSale) {
		t.Fatalf("CreateSale() error = %v, want %v", err, ErrInvalidSale)
	}
	if repo.userID != 0 {
		t.Fatal("repository called for an invalid user ID")
	}

	created, err := service.CreateSale(context.Background(), 5, &CreateSaleRequest{ProductID: 2, Quantity: 3})
	if err != nil {
		t.Fatalf("CreateSale() error = %v", err)
	}
	if repo.userID != 5 || repo.productID != 2 || repo.quantity != 3 {
		t.Fatalf("repository args = user %d, product %d, quantity %d; want 5, 2, 3",
			repo.userID, repo.productID, repo.quantity)
	}
	if created.UserID != 5 {
		t.Fatalf("created user ID = %d, want 5", created.UserID)
	}
}
