package repositories

import (
	"context"

	"github.com/gpt-backend/models"
	"gorm.io/gorm"
)

type LocationRepo struct {
	db *gorm.DB
}

func NewLocationRepo(db *gorm.DB) *LocationRepo {
	return &LocationRepo{db: db}
}

func (r *LocationRepo) InsertMany(ctx context.Context, locations []*models.Location) error {
	if len(locations) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Create(locations).Error
}

func (r *LocationRepo) GetAll(ctx context.Context) ([]models.Location, error) {
	var locations []models.Location
	err := r.db.WithContext(ctx).Order("id ASC").Find(&locations).Error
	return locations, err
}
