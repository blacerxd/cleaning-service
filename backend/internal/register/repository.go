package register

import (
	"context"
	"errors"
	_ "fmt"

	db "github.com/blacerxd/cleaning-service/internal/db/sqlc"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrAccountExist = errors.New("Account already exists")

type Repository struct{
	queries db.Querier
}

func NewRepository(p *pgxpool.Pool) *Repository{
	queries := db.New(p)
	return &Repository{
		queries: queries,
	}
}

func (r *Repository) Register(ctx context.Context, email, passHash, role string) (db.Account, error){
	registerParams := db.RegisterUserParams{
		Email: email,
		PassHash: passHash,
		Role: db.UserRole(role),
	}
	var pgError *pgconn.PgError

	regReq, err := r.queries.RegisterUser(ctx, registerParams)
	if err != nil{
		if errors.As(err, &pgError){
			if pgError.Code == "23505"{
				return db.Account{}, ErrAccountExist
			}
			return db.Account{}, err
		}
		return db.Account{}, err
	}

	return regReq, nil
}
