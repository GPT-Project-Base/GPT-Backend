package repositories

import (
	"context"

	"github.com/gpt-backend/models"
	"gorm.io/gorm"
)

type EventRepo struct {
	db *gorm.DB
}

func NewEventRepo(db *gorm.DB) *EventRepo {
	return &EventRepo{db: db}
}

func (r *EventRepo) InsertOne(ctx context.Context, event *models.Event) error {
	return r.db.WithContext(ctx).Create(event).Error
}

func (r *EventRepo) GetLatestByLayer(ctx context.Context, layer string) (*models.Event, error) {
	var event models.Event
	if err := r.db.WithContext(ctx).Where("layer = ?", layer).Order("id DESC").First(&event).Error; err != nil {
		return nil, err
	}
	return &event, nil
}
