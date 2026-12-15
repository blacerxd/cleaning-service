package executor

import (
	"context"

	db "github.com/blacerxd/cleaning-service/internal/db/sqlc"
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

func (r *Repository) GetAll(ctx context.Context) ([]db.Executor, error) {
	executors, err := r.queries.GetExecutors(ctx)
	if err != nil {
		return nil, err
	}

	if executors == nil {
		return make([]db.Executor, 0), nil
	}

	return executors, nil
}

func (r *Repository) GetByID(ctx context.Context, id int32) (db.Executor, error) {
	return r.queries.GetExecutorById(ctx, id)
}

func (r *Repository) GetByAccountID(ctx context.Context, accountID int32) (db.Executor, error) {
	return r.queries.GetExecutorByAccountID(ctx, accountID)
}
