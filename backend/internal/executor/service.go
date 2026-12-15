package executor

import (
	"context"
	"errors"
	"fmt"

	db "github.com/blacerxd/cleaning-service/internal/db/sqlc"
)

var ErrInvalidID = errors.New("invalid id")

type Service struct {
	repository *Repository
}

func NewService(repository *Repository) *Service {
	return &Service{
		repository: repository,
	}
}

func (s *Service) GetAll(ctx context.Context) ([]db.Executor, error) {
	executors, err := s.repository.GetAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("service: get all executors: %w", err)
	}
	return executors, nil
}

func (s *Service) GetByID(ctx context.Context, id int32) (db.Executor, error) {
	if id <= 0 {
		return db.Executor{}, ErrInvalidID
	}

	executor, err := s.repository.GetByID(ctx, id)
	if err != nil {
		return db.Executor{}, fmt.Errorf("service: get executor by id: %w", err)
	}

	return executor, nil
}

func (s *Service) GetByAccountID(ctx context.Context, accountID int32) (db.Executor, error) {
	if accountID <= 0 {
		return db.Executor{}, ErrInvalidID
	}

	executor, err := s.repository.GetByAccountID(ctx, accountID)
	if err != nil {
		return db.Executor{}, fmt.Errorf("service: get executor by account id: %w", err)
	}

	return executor, nil
}
