package order

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/blacerxd/cleaning-service/internal/customers"
	db "github.com/blacerxd/cleaning-service/internal/db/sqlc"
	"github.com/blacerxd/cleaning-service/internal/executor"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type Handler struct {
	service         *Service
	customerService *customers.Service
	executorService *executor.Service
}

func NewHandler(service *Service, customerService *customers.Service, executorService *executor.Service) *Handler {
	return &Handler{
		service:         service,
		customerService: customerService,
		executorService: executorService,
	}
}

type createOrderRequest struct {
	Address     string `json:"address" binding:"required"`
	Price       string `json:"price" binding:"required"`
	ScheduledAt string `json:"scheduled_at" binding:"required"`
}

type assignExecutorRequest struct {
	ExecutorAccountID int32 `json:"executor_account_id" binding:"required"`
}

type updateStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

type updateOrderDetailsRequest struct {
	Address     string `json:"address" binding:"required"`
	ScheduledAt string `json:"scheduled_at" binding:"required"`
}

func (h *Handler) CreateOrder(c *gin.Context) {
	if getRole(c) != "user" {
		c.JSON(http.StatusForbidden, gin.H{"error": "only users can create orders"})
		return
	}

	accountID, ok := getAccountID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	user, err := h.customerService.GetByAccountID(c.Request.Context(), accountID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			c.JSON(http.StatusForbidden, gin.H{"error": "user profile not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	var request createOrderRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	var price pgtype.Numeric
	if err := price.Scan([]byte(request.Price)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid price"})
		return
	}

	scheduledAt, err := time.Parse(time.RFC3339, request.ScheduledAt)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "scheduled_at must be RFC3339"})
		return
	}

	order, err := h.service.CreateOrder(c.Request.Context(), user.ID, request.Address, price, pgtype.Timestamptz{
		Time:  scheduledAt,
		Valid: true,
	})
	if err != nil {
		h.handleServiceError(c, err)
		return
	}

	c.JSON(http.StatusCreated, order)
}

func (h *Handler) GetOrders(c *gin.Context) {
	accountID, ok := getAccountID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	page, err := parseQueryInt(c, "page")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid page"})
		return
	}

	limit, err := parseQueryInt(c, "limit")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid limit"})
		return
	}

	var orders []db.Order

	switch getRole(c) {
	case "admin":
		status := strings.TrimSpace(c.Query("status"))
		if status != "" {
			orders, err = h.service.GetOrdersByStatus(c.Request.Context(), db.OrderStatus(status), page, limit)
		} else {
			orders, err = h.service.GetAllOrders(c.Request.Context(), page, limit)
		}

	case "user":
		user, userErr := h.customerService.GetByAccountID(c.Request.Context(), accountID)
		if userErr != nil {
			if errors.Is(userErr, pgx.ErrNoRows) {
				c.JSON(http.StatusForbidden, gin.H{"error": "user profile not found"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			return
		}

		orders, err = h.service.GetOrdersByUserID(c.Request.Context(), user.ID, page, limit)

	case "executor":
		executorProfile, executorErr := h.executorService.GetByAccountID(c.Request.Context(), accountID)
		if executorErr != nil {
			if errors.Is(executorErr, pgx.ErrNoRows) {
				c.JSON(http.StatusForbidden, gin.H{"error": "executor profile not found"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			return
		}

		orders, err = h.service.GetOrdersByExecutorID(c.Request.Context(), executorProfile.ID, page, limit)

	default:
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return
	}

	if err != nil {
		h.handleServiceError(c, err)
		return
	}

	if orders == nil {
		orders = make([]db.Order, 0)
	}

	c.JSON(http.StatusOK, orders)
}

func (h *Handler) GetOrderByID(c *gin.Context) {
	orderID, ok := parsePathID(c)
	if !ok {
		return
	}

	currentOrder, err := h.service.GetOrderByID(c.Request.Context(), orderID)
	if err != nil {
		h.handleServiceError(c, err)
		return
	}

	allowed, err := h.canAccessOrder(c, currentOrder)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	if !allowed {
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return
	}

	c.JSON(http.StatusOK, currentOrder)
}

func (h *Handler) AssignExecutor(c *gin.Context) {
	if getRole(c) != "admin" {
		c.JSON(http.StatusForbidden, gin.H{"error": "admin access required"})
		return
	}

	orderID, ok := parsePathID(c)
	if !ok {
		return
	}

	var request assignExecutorRequest
	if err := c.ShouldBindJSON(&request); err != nil || request.ExecutorAccountID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	executorProfile, err := h.executorService.GetByAccountID(c.Request.Context(), request.ExecutorAccountID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "executor profile not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	updatedOrder, err := h.service.AssignExecutorToOrder(c.Request.Context(), orderID, executorProfile.ID)
	if err != nil {
		h.handleServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, updatedOrder)
}

func (h *Handler) UpdateOrderStatus(c *gin.Context) {
	orderID, ok := parsePathID(c)
	if !ok {
		return
	}

	currentOrder, err := h.service.GetOrderByID(c.Request.Context(), orderID)
	if err != nil {
		h.handleServiceError(c, err)
		return
	}

	allowed, err := h.canAccessOrder(c, currentOrder)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	if !allowed {
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return
	}

	var request updateStatusRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	nextStatus := db.OrderStatus(request.Status)

	switch getRole(c) {
	case "user":
		if currentOrder.Status != db.OrderStatusPending || nextStatus != db.OrderStatusCancelled {
			c.JSON(http.StatusForbidden, gin.H{"error": "users can only cancel pending orders"})
			return
		}

	case "executor":
		if (currentOrder.Status != db.OrderStatusAssigned || nextStatus != db.OrderStatusInProgress) &&
			(currentOrder.Status != db.OrderStatusInProgress || nextStatus != db.OrderStatusCompleted) {
			c.JSON(http.StatusForbidden, gin.H{"error": "invalid executor status transition"})
			return
		}

	case "admin":
		// Администратор может использовать все допустимые переходы сервиса.

	default:
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return
	}

	updatedOrder, err := h.service.UpdateOrderStatus(c.Request.Context(), orderID, nextStatus)
	if err != nil {
		h.handleServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, updatedOrder)
}

func (h *Handler) UpdateOrderDetails(c *gin.Context) {
	orderID, ok := parsePathID(c)
	if !ok {
		return
	}

	currentOrder, err := h.service.GetOrderByID(c.Request.Context(), orderID)
	if err != nil {
		h.handleServiceError(c, err)
		return
	}

	if getRole(c) != "admin" {
		allowed, accessErr := h.canAccessOrder(c, currentOrder)
		if accessErr != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			return
		}
		if !allowed || getRole(c) != "user" {
			c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			return
		}
	}

	if currentOrder.Status != db.OrderStatusPending {
		c.JSON(http.StatusConflict, gin.H{"error": "only pending orders can be changed"})
		return
	}

	var request updateOrderDetailsRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	scheduledAt, err := time.Parse(time.RFC3339, request.ScheduledAt)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "scheduled_at must be RFC3339"})
		return
	}

	updatedOrder, err := h.service.UpdateOrderDetails(c.Request.Context(), orderID, request.Address, pgtype.Timestamptz{
		Time:  scheduledAt,
		Valid: true,
	})
	if err != nil {
		h.handleServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, updatedOrder)
}

func (h *Handler) DeleteOrder(c *gin.Context) {
	orderID, ok := parsePathID(c)
	if !ok {
		return
	}

	currentOrder, err := h.service.GetOrderByID(c.Request.Context(), orderID)
	if err != nil {
		h.handleServiceError(c, err)
		return
	}

	if getRole(c) != "admin" {
		allowed, accessErr := h.canAccessOrder(c, currentOrder)
		if accessErr != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			return
		}
		if !allowed || getRole(c) != "user" {
			c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			return
		}
	}

	if err := h.service.DeleteOrder(c.Request.Context(), orderID); err != nil {
		h.handleServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "order deleted"})
}

func (h *Handler) canAccessOrder(c *gin.Context, currentOrder db.Order) (bool, error) {
	accountID, ok := getAccountID(c)
	if !ok {
		return false, errors.New("account id missing")
	}

	switch getRole(c) {
	case "admin":
		return true, nil

	case "user":
		user, err := h.customerService.GetByAccountID(c.Request.Context(), accountID)
		if err != nil {
			return false, err
		}
		return currentOrder.UserID == user.ID, nil

	case "executor":
		executorProfile, err := h.executorService.GetByAccountID(c.Request.Context(), accountID)
		if err != nil {
			return false, err
		}
		return currentOrder.ExecutorID.Valid && currentOrder.ExecutorID.Int32 == executorProfile.ID, nil

	default:
		return false, nil
	}
}

func (h *Handler) handleServiceError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrInvalidID), errors.Is(err, ErrInvalidAddress), errors.Is(err, ErrInvalidPrice),
		errors.Is(err, ErrInvalidScheduledAt), errors.Is(err, ErrInvalidPagination), errors.Is(err, ErrInvalidStatus),
		errors.Is(err, ErrInvalidStatusTransition):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})

	case errors.Is(err, ErrNotFound), errors.Is(err, pgx.ErrNoRows):
		c.JSON(http.StatusNotFound, gin.H{"error": "order not found"})

	case errors.Is(err, ErrOrderNotPending):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})

	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}

func getAccountID(c *gin.Context) (int32, bool) {
	value, exists := c.Get("account_id")
	if !exists {
		return 0, false
	}

	accountID, ok := value.(int32)
	return accountID, ok && accountID > 0
}

func getRole(c *gin.Context) string {
	role, exists := c.Get("role")
	if !exists {
		return ""
	}

	roleString, ok := role.(string)
	if !ok {
		return ""
	}

	return roleString
}

func parsePathID(c *gin.Context) (int32, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 32)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return 0, false
	}

	return int32(id), true
}

func parseQueryInt(c *gin.Context, key string) (int32, error) {
	value := c.Query(key)
	if value == "" {
		return 0, nil
	}

	parsed, err := strconv.ParseInt(value, 10, 32)
	if err != nil {
		return 0, err
	}

	return int32(parsed), nil
}
