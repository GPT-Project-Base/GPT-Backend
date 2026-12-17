package services

import (
	"context"

	"github.com/gpt-backend/models"
	"github.com/gpt-backend/repositories"
)

type LocationService struct {
	repo *repositories.LocationRepo
}

func NewLocationService(repo *repositories.LocationRepo) *LocationService {
	return &LocationService{repo: repo}
}

func (s *LocationService) CreateMany(ctx context.Context, locations []*models.Location) error {
	return s.repo.InsertMany(ctx, locations)
}

func (s *LocationService) GetAll(ctx context.Context) ([]models.Location, error) {
	return s.repo.GetAll(ctx)
}
