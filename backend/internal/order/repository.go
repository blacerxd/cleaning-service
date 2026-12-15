package order

import (
	"context"

	db "github.com/blacerxd/cleaning-service/internal/db/sqlc"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	queries db.Querier
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{
		queries: db.New(pool),
	}
}

func (r *Repository) CreateOrder(ctx context.Context, userID int32, address string, price pgtype.Numeric, scheduledAt pgtype.Timestamptz) (db.Order, error) {
	return r.queries.CreateOrder(ctx, db.CreateOrderParams{
		UserID:      userID,
		Address:     address,
		Price:       price,
		ScheduledAt: scheduledAt,
	})
}

func (r *Repository) GetOrderByID(ctx context.Context, id int32) (db.Order, error) {
	return r.queries.GetOrderByID(ctx, id)
}

func (r *Repository) GetOrdersByUserID(ctx context.Context, userID int32, limit int32, offset int32) ([]db.Order, error) {
	return r.queries.GetOrdersByUserID(ctx, db.GetOrdersByUserIDParams{
		UserID:      userID,
		LimitCount:  limit,
		OffsetCount: offset,
	})
}

func (r *Repository) GetOrdersByExecutorID(ctx context.Context, executorID pgtype.Int4, limit int32, offset int32) ([]db.Order, error) {
	return r.queries.GetOrdersByExecutorID(ctx, db.GetOrdersByExecutorIDParams{
		ExecutorID:  executorID,
		LimitCount:  limit,
		OffsetCount: offset,
	})
}

func (r *Repository) GetAllOrders(ctx context.Context, limit int32, offset int32) ([]db.Order, error) {
	return r.queries.GetAllOrders(ctx, db.GetAllOrdersParams{
		LimitCount:  limit,
		OffsetCount: offset,
	})
}

func (r *Repository) GetOrdersByStatus(ctx context.Context, status db.OrderStatus, limit int32, offset int32) ([]db.Order, error) {
	return r.queries.GetOrdersByStatus(ctx, db.GetOrdersByStatusParams{
		Status:      status,
		LimitCount:  limit,
		OffsetCount: offset,
	})
}

func (r *Repository) AssignExecutorToOrder(ctx context.Context, orderID int32, executorID pgtype.Int4) (db.Order, error) {
	return r.queries.AssignExecutorToOrder(ctx, db.AssignExecutorToOrderParams{
		ID:         orderID,
		ExecutorID: executorID,
	})
}

func (r *Repository) UpdateOrderStatus(ctx context.Context, orderID int32, status db.OrderStatus) (db.Order, error) {
	return r.queries.UpdateOrderStatus(ctx, db.UpdateOrderStatusParams{
		ID:     orderID,
		Status: status,
	})
}

func (r *Repository) UpdateOrderDetails(ctx context.Context, orderID int32, address string, scheduledAt pgtype.Timestamptz) (db.Order, error) {
	return r.queries.UpdateOrderDetails(ctx, db.UpdateOrderDetailsParams{
		ID:          orderID,
		Address:     address,
		ScheduledAt: scheduledAt,
	})
}

func (r *Repository) DeleteOrder(ctx context.Context, orderID int32) error {
	return r.queries.DeleteOrder(ctx, orderID)
}
