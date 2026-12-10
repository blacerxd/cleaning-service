package executor

import (
	"context"
	"fmt"

	"github.com/blacerxd/cleaning-service/internal/db/sqlc"
)
type Service struct {
	repository *Repository
}

func NewService(repository *Repository) *Service {
	return &Service{
		repository: repository,
	}
}

func (s *Service) GetAll(ctx context.Context) ([]db.Executor, error){
	executors, err := s.repository.GetAll(ctx)
	if err != nil {
		return nil, err
	}
	return executors, nil
}

func (s *Service) GetById(ctx context.Context, id int32) (db.Executor, error){
	if id <= 0 {
		return db.Executor{}, fmt.Errorf("invalid id")
	}

	executor, err := s.repository.GetById(ctx, id)
	if err != nil {
		return db.Executor{}, err
	}
	return executor, nil
}
/*
func (s *Service) Create(ctx context.Context, executor Executor) (*Executor, error) {
	return nil, nil
}
*/
