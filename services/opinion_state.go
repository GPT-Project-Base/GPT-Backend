package services

import (
	"context"

	"github.com/gpt-backend/models"
	"github.com/gpt-backend/repositories"
)

type OpinionStateService struct {
	repo *repositories.OpinionStateRepo
}

func NewOpinionStateService(repo *repositories.OpinionStateRepo) *OpinionStateService {
	return &OpinionStateService{repo: repo}
}

func (s *OpinionStateService) CreateMany(ctx context.Context, states []*models.OpinionState) error {
	return s.repo.InsertMany(ctx, states)
}

func (s *OpinionStateService) GetAll(ctx context.Context) ([]models.OpinionState, error) {
	return s.repo.GetAll(ctx)
}
