package services

import (
	"context"
	"errors"

	"github.com/gpt-backend/models"
	"github.com/gpt-backend/repositories"
	"gorm.io/gorm"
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

func (s *EventService) GetFirstByLayer(ctx context.Context, layer string) (*models.Event, error) {
	return s.repo.GetFirstByLayer(ctx, layer)
}

func (s *EventService) SeedStartupEvents(ctx context.Context) error {
	events := []*models.Event{
		{Layer: "engine", Status: "NOT DONE"},
		{Layer: "visualizer", Status: "NOT DONE"},
	}

	for _, event := range events {
		if _, err := s.repo.GetFirstByLayer(ctx, event.Layer); err == nil {
			continue
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if err := s.repo.InsertOne(ctx, event); err != nil {
			return err
		}
	}

	return nil
}
