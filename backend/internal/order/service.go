package order

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	db "github.com/blacerxd/cleaning-service/internal/db/sqlc"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

var (
	ErrInvalidID               = errors.New("invalid id")
	ErrInvalidAddress          = errors.New("invalid address")
	ErrInvalidPrice            = errors.New("invalid price")
	ErrInvalidScheduledAt      = errors.New("invalid scheduled time")
	ErrInvalidPagination       = errors.New("invalid pagination")
	ErrInvalidStatus           = errors.New("invalid order status")
	ErrInvalidStatusTransition = errors.New("invalid order status transition")
	ErrOrderNotPending         = errors.New("order is not pending")
	ErrNotFound                = errors.New("order not found")
)

const (
	defaultPage  int32 = 1
	defaultLimit int32 = 10
	maxLimit     int32 = 100
)

type Service struct {
	repository *Repository
}

func NewService(repository *Repository) *Service {
	return &Service{
		repository: repository,
	}
}

func (s *Service) CreateOrder(ctx context.Context, userID int32, address string, price pgtype.Numeric, scheduledAt pgtype.Timestamptz) (db.Order, error) {
	if userID <= 0 {
		return db.Order{}, ErrInvalidID
	}

	address = strings.TrimSpace(address)
	if address == "" {
		return db.Order{}, ErrInvalidAddress
	}

	if !price.Valid || price.Int == nil || price.Int.Sign() < 0 {
		return db.Order{}, ErrInvalidPrice
	}

	if !scheduledAt.Valid || !scheduledAt.Time.After(time.Now()) {
		return db.Order{}, ErrInvalidScheduledAt
	}

	order, err := s.repository.CreateOrder(ctx, userID, address, price, scheduledAt)
	if err != nil {
		return db.Order{}, fmt.Errorf("service: create order: %w", err)
	}

	return order, nil
}

func (s *Service) GetOrderByID(ctx context.Context, id int32) (db.Order, error) {
	if id <= 0 {
		return db.Order{}, ErrInvalidID
	}

	order, err := s.repository.GetOrderByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return db.Order{}, ErrNotFound
		}
		return db.Order{}, fmt.Errorf("service: get order by id: %w", err)
	}

	return order, nil
}

func (s *Service) GetOrdersByUserID(ctx context.Context, userID int32, page int32, limit int32) ([]db.Order, error) {
	if userID <= 0 {
		return nil, ErrInvalidID
	}

	offset, err := paginationOffset(page, limit)
	if err != nil {
		return nil, err
	}

	if page == 0 {
		page = defaultPage
	}
	if limit == 0 {
		limit = defaultLimit
	}

	orders, err := s.repository.GetOrdersByUserID(ctx, userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("service: get user orders: %w", err)
	}

	return orders, nil
}

func (s *Service) GetOrdersByExecutorID(ctx context.Context, executorID int32, page int32, limit int32) ([]db.Order, error) {
	if executorID <= 0 {
		return nil, ErrInvalidID
	}

	if page <= 0 {
		page = 1
	}

	if limit <= 0 {
		limit = 10
	}

	if limit > 100 {
		limit = 100
	}

	offset := (page - 1) * limit

	var id pgtype.Int4
	id.Int32 = executorID
	id.Valid = true

	orders, err := s.repository.GetOrdersByExecutorID(ctx, id, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("service: get orders by executor id: %w", err)
	}

	return orders, nil
}
func (s *Service) GetAllOrders(ctx context.Context, page int32, limit int32) ([]db.Order, error) {
	offset, err := paginationOffset(page, limit)
	if err != nil {
		return nil, err
	}

	if page == 0 {
		page = defaultPage
	}
	if limit == 0 {
		limit = defaultLimit
	}

	orders, err := s.repository.GetAllOrders(ctx, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("service: get all orders: %w", err)
	}

	return orders, nil
}

func (s *Service) GetOrdersByStatus(ctx context.Context, status db.OrderStatus, page int32, limit int32) ([]db.Order, error) {
	if !isValidStatus(status) {
		return nil, ErrInvalidStatus
	}

	offset, err := paginationOffset(page, limit)
	if err != nil {
		return nil, err
	}

	if page == 0 {
		page = defaultPage
	}
	if limit == 0 {
		limit = defaultLimit
	}

	orders, err := s.repository.GetOrdersByStatus(ctx, status, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("service: get orders by status: %w", err)
	}

	return orders, nil
}

func (s *Service) AssignExecutorToOrder(ctx context.Context, orderID int32, executorID int32) (db.Order, error) {
	if orderID <= 0 || executorID <= 0 {
		return db.Order{}, ErrInvalidID
	}

	currentOrder, err := s.GetOrderByID(ctx, orderID)
	if err != nil {
		return db.Order{}, err
	}

	if currentOrder.Status != db.OrderStatusPending {
		return db.Order{}, ErrOrderNotPending
	}

	order, err := s.repository.AssignExecutorToOrder(ctx, orderID, pgtype.Int4{
		Int32: executorID,
		Valid: true,
	})
	if err != nil {
		return db.Order{}, fmt.Errorf("service: assign executor: %w", err)
	}

	return order, nil
}

func (s *Service) UpdateOrderStatus(ctx context.Context, orderID int32, status db.OrderStatus) (db.Order, error) {
	if orderID <= 0 {
		return db.Order{}, ErrInvalidID
	}

	if !isValidStatus(status) {
		return db.Order{}, ErrInvalidStatus
	}

	currentOrder, err := s.GetOrderByID(ctx, orderID)
	if err != nil {
		return db.Order{}, err
	}

	if !canChangeStatus(currentOrder.Status, status) {
		return db.Order{}, ErrInvalidStatusTransition
	}

	order, err := s.repository.UpdateOrderStatus(ctx, orderID, status)
	if err != nil {
		return db.Order{}, fmt.Errorf("service: update order status: %w", err)
	}

	return order, nil
}

func (s *Service) UpdateOrderDetails(ctx context.Context, orderID int32, address string, scheduledAt pgtype.Timestamptz) (db.Order, error) {
	if orderID <= 0 {
		return db.Order{}, ErrInvalidID
	}

	address = strings.TrimSpace(address)
	if address == "" {
		return db.Order{}, ErrInvalidAddress
	}

	if !scheduledAt.Valid || !scheduledAt.Time.After(time.Now()) {
		return db.Order{}, ErrInvalidScheduledAt
	}

	currentOrder, err := s.GetOrderByID(ctx, orderID)
	if err != nil {
		return db.Order{}, err
	}

	if currentOrder.Status != db.OrderStatusPending {
		return db.Order{}, ErrOrderNotPending
	}

	order, err := s.repository.UpdateOrderDetails(ctx, orderID, address, scheduledAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return db.Order{}, ErrNotFound
		}
		return db.Order{}, fmt.Errorf("service: update order details: %w", err)
	}

	return order, nil
}

func (s *Service) DeleteOrder(ctx context.Context, orderID int32) error {
	if orderID <= 0 {
		return ErrInvalidID
	}

	currentOrder, err := s.GetOrderByID(ctx, orderID)
	if err != nil {
		return err
	}

	if currentOrder.Status != db.OrderStatusPending {
		return ErrOrderNotPending
	}

	if err := s.repository.DeleteOrder(ctx, orderID); err != nil {
		return fmt.Errorf("service: delete order: %w", err)
	}

	return nil
}

func paginationOffset(page int32, limit int32) (int32, error) {
	if page == 0 {
		page = defaultPage
	}

	if limit == 0 {
		limit = defaultLimit
	}

	if page < 1 || limit < 1 || limit > maxLimit {
		return 0, ErrInvalidPagination
	}

	offset := int64(page-1) * int64(limit)
	if offset > math.MaxInt32 {
		return 0, ErrInvalidPagination
	}

	return int32(offset), nil
}

func isValidStatus(status db.OrderStatus) bool {
	switch status {
	case db.OrderStatusPending, db.OrderStatusAssigned, db.OrderStatusInProgress, db.OrderStatusCompleted, db.OrderStatusCancelled:
		return true
	default:
		return false
	}
}

func canChangeStatus(current db.OrderStatus, next db.OrderStatus) bool {
	switch current {
	case db.OrderStatusPending:
		return next == db.OrderStatusAssigned || next == db.OrderStatusCancelled
	case db.OrderStatusAssigned:
		return next == db.OrderStatusInProgress || next == db.OrderStatusCancelled
	case db.OrderStatusInProgress:
		return next == db.OrderStatusCompleted || next == db.OrderStatusCancelled
	default:
		return false
	}
}
