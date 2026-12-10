package executor

import (
	"context"
	"fmt"

)

type Service struct {
	repository *Repository
}

func NewService(repository *Repository) *Service {
	return &Service{
		repository: repository,
	}
}

func (s *Service) GetAll(ctx context.Context) ([](Executor), error){
	return executors, ctx.Err()
}

func (s *Service) GetById(ctx context.Context, id int) (*Executor, error){
	if id <= 0 {
		return nil, fmt.Errorf("invalid id")
	}

	executor, err := s.repository.GetById(ctx, id)
	if err != nil {
		return nil, err
	}
	return executor, nil
}

func (s *Service) Create(ctx context.Context, executor Executor) (*Executor, error) {
	if
}
