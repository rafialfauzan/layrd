package product

import (
	"context"
	"errors"
	"testing"

	"github.com/rafialfauzan/layrd/pkg/database"
	"gorm.io/gorm"
)

type testProductRepository struct {
	product   *Product
	createErr error
	updateErr error
}

func (r *testProductRepository) FindByID(context.Context, any) (*Product, error) {
	if r.product == nil {
		return nil, database.ErrRecordNotFound
	}
	return r.product, nil
}

func (*testProductRepository) FindAll(context.Context, int, int, map[string]any, string) ([]Product, int64, error) {
	return nil, 0, nil
}

func (r *testProductRepository) Create(_ context.Context, product *Product) error {
	if r.createErr != nil {
		return r.createErr
	}
	r.product = product
	return nil
}

func (r *testProductRepository) Update(_ context.Context, product *Product) error {
	if r.updateErr != nil {
		return r.updateErr
	}
	r.product = product
	return nil
}

func (*testProductRepository) Delete(context.Context, any) error { return nil }
func (r *testProductRepository) WithTx(*gorm.DB) database.BaseRepository[Product] {
	return r
}
func (*testProductRepository) DB() *gorm.DB { return nil }

func TestCreateProductTrimsNameAndOmitsBlankSKU(t *testing.T) {
	repo := &testProductRepository{}
	price := 12500.50

	created, err := NewService(repo).CreateProduct(context.Background(), &CreateProductRequest{
		Name:  "  Kopi Arabika  ",
		SKU:   "  ",
		Price: &price,
	})
	if err != nil {
		t.Fatalf("CreateProduct() error = %v", err)
	}
	if created.Name != "Kopi Arabika" || created.SKU != nil {
		t.Fatalf("created product = %#v, want trimmed name and empty SKU", created)
	}
}

func TestCreateProductMapsDuplicateSKU(t *testing.T) {
	repo := &testProductRepository{createErr: gorm.ErrDuplicatedKey}
	price := 12500.00

	_, err := NewService(repo).CreateProduct(context.Background(), &CreateProductRequest{
		Name:  "Kopi Arabika",
		SKU:   "PRD-001",
		Price: &price,
	})
	if !errors.Is(err, ErrProductSKUExists) {
		t.Fatalf("CreateProduct() error = %v, want %v", err, ErrProductSKUExists)
	}
}
