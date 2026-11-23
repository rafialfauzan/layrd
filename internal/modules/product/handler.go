package product

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/rafialfauzan/layrd/pkg/database"
	"github.com/rafialfauzan/layrd/pkg/logger"
	"github.com/rafialfauzan/layrd/pkg/response"
)

const maxProductPageSize = 100

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) GetProducts(c *gin.Context) {
	page, err := parseQueryInt(c, "page", 1)
	if err != nil || page < 1 {
		response.BadRequest(c, "Page must be a positive integer", nil)
		return
	}
	limit, err := parseQueryInt(c, "limit", 10)
	if err != nil || limit < 1 || limit > maxProductPageSize {
		response.BadRequest(c, "Limit must be between 1 and 100", nil)
		return
	}
	if page-1 > int(^uint(0)>>1)/limit {
		response.BadRequest(c, "Page is too large", nil)
		return
	}

	products, total, err := h.service.GetProducts(c.Request.Context(), page, limit)
	if err != nil {
		logger.Errorf("[Product] Failed to fetch products: %v", err)
		response.InternalError(c, "Failed to fetch products", nil)
		return
	}

	response.Paginated(c, "Products retrieved successfully", products, page, limit, total)
}

func (h *Handler) GetProductByID(c *gin.Context) {
	id, ok := parseProductID(c)
	if !ok {
		return
	}

	product, err := h.service.GetProductByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, database.ErrRecordNotFound) {
			response.NotFound(c, "Product not found")
			return
		}
		logger.Errorf("[Product] Failed to fetch product: %v", err)
		response.InternalError(c, "Failed to fetch product", nil)
		return
	}

	response.OK(c, "Product retrieved successfully", product)
}

func (h *Handler) CreateProduct(c *gin.Context) {
	var req CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid product data", nil)
		return
	}

	product, err := h.service.CreateProduct(c.Request.Context(), &req)
	if err != nil {
		if errors.Is(err, ErrProductSKUExists) {
			response.Conflict(c, "Product SKU already exists")
			return
		}
		if errors.Is(err, ErrInvalidProduct) {
			response.BadRequest(c, "Invalid product data", nil)
			return
		}
		logger.Errorf("[Product] Failed to create product: %v", err)
		response.InternalError(c, "Failed to create product", nil)
		return
	}

	response.Created(c, "Product created successfully", product)
}

func (h *Handler) UpdateProduct(c *gin.Context) {
	id, ok := parseProductID(c)
	if !ok {
		return
	}

	var req UpdateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid product data", nil)
		return
	}

	product, err := h.service.UpdateProduct(c.Request.Context(), id, &req)
	if err != nil {
		switch {
		case errors.Is(err, database.ErrRecordNotFound):
			response.NotFound(c, "Product not found")
		case errors.Is(err, ErrProductSKUExists):
			response.Conflict(c, "Product SKU already exists")
		case errors.Is(err, ErrInvalidProduct), errors.Is(err, ErrEmptyUpdate):
			response.BadRequest(c, "Invalid product data", nil)
		default:
			logger.Errorf("[Product] Failed to update product: %v", err)
			response.InternalError(c, "Failed to update product", nil)
		}
		return
	}

	response.OK(c, "Product updated successfully", product)
}

func (h *Handler) DeleteProduct(c *gin.Context) {
	id, ok := parseProductID(c)
	if !ok {
		return
	}

	if err := h.service.DeleteProduct(c.Request.Context(), id); err != nil {
		if errors.Is(err, database.ErrRecordNotFound) {
			response.NotFound(c, "Product not found")
			return
		}
		if errors.Is(err, ErrProductHasSales) {
			response.Conflict(c, "Product has sales and cannot be deleted")
			return
		}
		logger.Errorf("[Product] Failed to delete product: %v", err)
		response.InternalError(c, "Failed to delete product", nil)
		return
	}

	response.OK(c, "Product deleted successfully", nil)
}

func parseProductID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, strconv.IntSize)
	if err != nil || id == 0 {
		response.BadRequest(c, "Invalid product ID", nil)
		return 0, false
	}
	return uint(id), true
}

func parseQueryInt(c *gin.Context, key string, defaultValue int) (int, error) {
	value := c.Query(key)
	if value == "" {
		return defaultValue, nil
	}
	return strconv.Atoi(value)
}
