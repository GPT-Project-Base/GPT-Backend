package services

import (
	"context"

	"github.com/gpt-backend/models"
	"github.com/gpt-backend/repositories"
)

type RelationStateService struct {
	repo *repositories.RelationStateRepo
}

func NewRelationStateService(repo *repositories.RelationStateRepo) *RelationStateService {
	return &RelationStateService{repo: repo}
}

func (s *RelationStateService) CreateMany(ctx context.Context, states []*models.RelationState) error {
	return s.repo.InsertMany(ctx, states)
}

func (s *RelationStateService) GetAll(ctx context.Context) ([]models.RelationState, error) {
	return s.repo.GetAll(ctx)
}
