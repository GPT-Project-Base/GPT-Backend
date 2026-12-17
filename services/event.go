package services

import (
	"context"

	"github.com/gpt-backend/models"
	"github.com/gpt-backend/repositories"
)

type EventService struct {
	repo *repositories.EventRepo
}

func NewEventService(repo *repositories.EventRepo) *EventService {
	return &EventService{repo: repo}
}

func (s *EventService) CreateOne(ctx context.Context, event *models.Event) error {
	return s.repo.InsertOne(ctx, event)
}

func (s *EventService) GetLatestByLayer(ctx context.Context, layer string) (*models.Event, error) {
	return s.repo.GetLatestByLayer(ctx, layer)
}
