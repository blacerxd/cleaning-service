package customers

import (
	"context"
	"errors"
	"fmt"

	db "github.com/blacerxd/cleaning-service/internal/db/sqlc"
)

var ErrInvalidAccountID = errors.New("invalid account id")

type Service struct {
	repository *Repository
}

func NewService(repository *Repository) *Service {
	return &Service{
		repository: repository,
	}
}

func (s *Service) GetByAccountID(ctx context.Context, accountID int32) (db.User, error) {
	if accountID <= 0 {
		return db.User{}, ErrInvalidAccountID
	}

	user, err := s.repository.GetByAccountID(ctx, accountID)
	if err != nil {
		return db.User{}, fmt.Errorf("service: get user by account id: %w", err)
	}

	return user, nil
}
