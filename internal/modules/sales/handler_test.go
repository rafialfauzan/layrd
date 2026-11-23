package sales

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/rafialfauzan/layrd/pkg/utils"
)

type testSalesService struct {
	createdUserID uint
	productID     uint
	quantity      int
}

func (*testSalesService) GetSales(context.Context, int, int) ([]SaleResponse, int64, error) {
	return []SaleResponse{}, 0, nil
}

func (*testSalesService) GetSaleByID(context.Context, uint) (*SaleResponse, error) {
	return &SaleResponse{ID: 1}, nil
}

func (s *testSalesService) CreateSale(_ context.Context, userID uint, req *CreateSaleRequest) (*SaleResponse, error) {
	s.createdUserID = userID
	s.productID = req.ProductID
	s.quantity = req.Quantity
	return &SaleResponse{ID: 1, UserID: userID, ProductID: req.ProductID, Quantity: req.Quantity}, nil
}

func TestCreateSaleUsesAuthenticatedUserIDAndRequiresJWT(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := &testSalesService{}
	tokenService := utils.NewTokenService("test-secret-that-is-long-enough-123", 1)
	module := &Module{handler: NewHandler(service), tokenService: tokenService}
	router := gin.New()
	module.RegisterRoutes(router.Group("/api/v1"))

	unauthenticated := httptest.NewRecorder()
	router.ServeHTTP(unauthenticated, httptest.NewRequest(http.MethodGet, "/api/v1/sales", nil))
	if unauthenticated.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated status = %d, want %d", unauthenticated.Code, http.StatusUnauthorized)
	}

	token, err := tokenService.GenerateToken("7", "cashier", "user", nil)
	if err != nil {
		t.Fatalf("GenerateToken() error = %v", err)
	}
	request := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/sales",
		strings.NewReader(`{"user_id":999,"product_id":3,"quantity":2}`),
	)
	request.Header.Set("Authorization", "Bearer "+token)
	request.Header.Set("Content-Type", "application/json")
	created := httptest.NewRecorder()
	router.ServeHTTP(created, request)
	if created.Code != http.StatusCreated {
		t.Fatalf("create status = %d, want %d; body: %s", created.Code, http.StatusCreated, created.Body.String())
	}
	if service.createdUserID != 7 || service.productID != 3 || service.quantity != 2 {
		t.Fatalf("CreateSale() args = user %d, product %d, quantity %d; want 7, 3, 2",
			service.createdUserID, service.productID, service.quantity)
	}
}
