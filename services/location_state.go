package services

import (
	"context"

	"github.com/gpt-backend/models"
	"github.com/gpt-backend/repositories"
)

type LocationStateService struct {
	repo *repositories.LocationStateRepo
}

func NewLocationStateService(repo *repositories.LocationStateRepo) *LocationStateService {
	return &LocationStateService{repo: repo}
}

func (s *LocationStateService) CreateMany(ctx context.Context, states []*models.LocationState) error {
	return s.repo.InsertMany(ctx, states)
}

func (s *LocationStateService) GetAll(ctx context.Context) ([]models.LocationState, error) {
	return s.repo.GetAll(ctx)
}
