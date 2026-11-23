package sales

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/rafialfauzan/layrd/pkg/database"
	"github.com/rafialfauzan/layrd/pkg/logger"
	"github.com/rafialfauzan/layrd/pkg/middleware"
	"github.com/rafialfauzan/layrd/pkg/response"
)

const maxSalesPageSize = 100

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) GetSales(c *gin.Context) {
	page, err := parseQueryInt(c, "page", 1)
	if err != nil || page < 1 {
		response.BadRequest(c, "Page must be a positive integer", nil)
		return
	}
	limit, err := parseQueryInt(c, "limit", 10)
	if err != nil || limit < 1 || limit > maxSalesPageSize {
		response.BadRequest(c, "Limit must be between 1 and 100", nil)
		return
	}
	if page-1 > int(^uint(0)>>1)/limit {
		response.BadRequest(c, "Page is too large", nil)
		return
	}

	sales, total, err := h.service.GetSales(c.Request.Context(), page, limit)
	if err != nil {
		logger.Errorf("[Sales] Failed to fetch sales: %v", err)
		response.InternalError(c, "Failed to fetch sales", nil)
		return
	}

	response.Paginated(c, "Sales retrieved successfully", sales, page, limit, total)
}

func (h *Handler) GetSaleByID(c *gin.Context) {
	id, ok := parseSaleID(c)
	if !ok {
		return
	}

	sale, err := h.service.GetSaleByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, database.ErrRecordNotFound) {
			response.NotFound(c, "Sale not found")
			return
		}
		logger.Errorf("[Sales] Failed to fetch sale: %v", err)
		response.InternalError(c, "Failed to fetch sale", nil)
		return
	}

	response.OK(c, "Sale retrieved successfully", sale)
}

func (h *Handler) CreateSale(c *gin.Context) {
	var req CreateSaleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid sale data", nil)
		return
	}

	claimUserID, exists := c.Get(middleware.ContextUserID)
	userIDString, isString := claimUserID.(string)
	if !exists || !isString {
		response.Unauthorized(c, "Invalid authenticated user")
		return
	}
	userID, err := strconv.ParseUint(userIDString, 10, strconv.IntSize)
	if err != nil || userID == 0 {
		response.Unauthorized(c, "Invalid authenticated user")
		return
	}

	sale, err := h.service.CreateSale(c.Request.Context(), uint(userID), &req)
	if err != nil {
		switch {
		case errors.Is(err, database.ErrRecordNotFound):
			response.NotFound(c, "Product not found")
		case errors.Is(err, ErrInsufficientStock):
			response.Conflict(c, "Insufficient product stock")
		case errors.Is(err, ErrInvalidSale):
			response.BadRequest(c, "Invalid sale data", nil)
		default:
			logger.Errorf("[Sales] Failed to create sale: %v", err)
			response.InternalError(c, "Failed to create sale", nil)
		}
		return
	}

	response.Created(c, "Sale created successfully", sale)
}

func parseSaleID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, strconv.IntSize)
	if err != nil || id == 0 {
		response.BadRequest(c, "Invalid sale ID", nil)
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
