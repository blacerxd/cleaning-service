package customers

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

func (r *Repository) GetByAccountID(ctx context.Context, accountID int32) (db.User, error) {
	user, err := r.queries.GetUserByAccountID(ctx, accountID)
	if err != nil {
		return db.User{}, err
	}
	return user, nil
}
