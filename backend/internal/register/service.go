package register

import (
	"context"
	"errors"
	"fmt"

	"github.com/blacerxd/cleaning-service/internal/auth"
	db "github.com/blacerxd/cleaning-service/internal/db/sqlc"
)

type Service struct{
	repository *Repository
}

func NewService(repository *Repository) *Service{
	return &Service{
		repository: repository,
	}
}

func (s *Service) Register(ctx context.Context, email, pass string) (db.Account, error){
	if email == ""{
		return db.Account{}, fmt.Errorf("email is empty")
	}
	if pass == ""{
		return db.Account{}, fmt.Errorf("pass is empty")
	}

	passHash, err := auth.HashPassword(pass)
	if err != nil {
		return db.Account{}, err
	}

	account, err := s.repository.Register(ctx, email, passHash, "user")
	if errors.Is(err, ErrAccountExist){
		return db.Account{}, err
	}
	if err != nil {
		return db.Account{}, err
	}

	return account, nil
}
