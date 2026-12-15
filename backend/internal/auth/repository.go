package auth

import (
	"context"
	"errors"

	"github.com/blacerxd/cleaning-service/internal/db/sqlc"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct{
	queries db.Querier
}

func NewRepository(p *pgxpool.Pool) *Repository {
	queries := db.New(p)
	return &Repository{
		queries: queries,
	}
}


func (r *Repository) GetByEmail(ctx context.Context, email string) (db.Account, error){
	user, err := r.queries.GetAccountByEmail(ctx, email)
	if errors.Is(err, pgx.ErrNoRows) {
		return db.Account{}, ErrInvalidAccount
	}
	if err != nil {
		return db.Account{}, err
	}

	return user, nil
}

func (r *Repository) CreateRefreshToken (ctx context.Context, accountID int32, tokenHash string, expiresAt pgtype.Timestamptz) (db.RefreshToken, error){
	createRefresh, err := r.queries.CreateRefreshToken(ctx, db.CreateRefreshTokenParams{
		AccountID: accountID,
		TokenHash: tokenHash,
		ExpiresAt: expiresAt,
	})
	if err != nil {
		return db.RefreshToken{}, err
	}
	return createRefresh, nil
}

func (r *Repository) GetRefreshTokenByHash(ctx context.Context, tokenHash string) (db.RefreshToken, error){
	getToken, err := r.queries.GetRefreshTokenByHash(ctx, tokenHash)
	if err != nil {
		return db.RefreshToken{}, err
	}
	return getToken, nil
}

func (r *Repository) RevokeRefreshToken(ctx context.Context, id int32) error {
	return r.queries.RevokeRefreshToken(ctx, id)
}
