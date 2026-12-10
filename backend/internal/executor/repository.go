package executor

import (
	"context"

	"github.com/blacerxd/cleaning-service/internal/db/sqlc"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	queries db.Querier
}

func NewRepository(p *pgxpool.Pool) *Repository {
	queries := db.New(p)
	return &Repository{
		queries: queries,
	}
}

func (r *Repository) GetAll(ctx context.Context) ([]db.Executor, error){
	executors, err := r.queries.GetExecutors(ctx)
	if err != nil {
		return nil, err
	}
	if executors == nil{
		sl1 := make ([]db.Executor, 0)
		return sl1, nil
	}

	return executors, nil
}

func (r *Repository) GetById (ctx context.Context, id int32) (db.Executor, error){
	executor, err := r.queries.GetExecutorById(ctx, id)
	if err != nil {
		return db.Executor{}, err
	}
	return executor, nil
}
