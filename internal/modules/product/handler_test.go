package product

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/rafialfauzan/layrd/pkg/utils"
)

type testProductService struct{}

func (*testProductService) GetProducts(context.Context, int, int) ([]Product, int64, error) {
	return []Product{}, 0, nil
}
func (*testProductService) GetProductByID(context.Context, uint) (*Product, error) {
	return &Product{ID: 1}, nil
}
func (*testProductService) CreateProduct(context.Context, *CreateProductRequest) (*Product, error) {
	return &Product{ID: 1}, nil
}
func (*testProductService) UpdateProduct(context.Context, uint, *UpdateProductRequest) (*Product, error) {
	return &Product{ID: 1}, nil
}
func (*testProductService) DeleteProduct(context.Context, uint) error { return nil }

func TestProductRoutesRequireJWT(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tokenService := utils.NewTokenService("test-secret-that-is-long-enough-123", 1)
	module := &Module{
		handler:      NewHandler(&testProductService{}),
		tokenService: tokenService,
	}
	router := gin.New()
	module.RegisterRoutes(router.Group("/api/v1"))

	unauthenticated := httptest.NewRecorder()
	router.ServeHTTP(unauthenticated, httptest.NewRequest(http.MethodGet, "/api/v1/products", nil))
	if unauthenticated.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated status = %d, want %d", unauthenticated.Code, http.StatusUnauthorized)
	}

	token, err := tokenService.GenerateToken("1", "tester", "user", nil)
	if err != nil {
		t.Fatalf("GenerateToken() error = %v", err)
	}
	request := httptest.NewRequest(http.MethodGet, "/api/v1/products", nil)
	request.Header.Set("Authorization", "Bearer "+token)
	authenticated := httptest.NewRecorder()
	router.ServeHTTP(authenticated, request)
	if authenticated.Code != http.StatusOK {
		t.Fatalf("authenticated status = %d, want %d", authenticated.Code, http.StatusOK)
	}
}
