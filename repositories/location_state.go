package repositories

import (
	"context"

	"github.com/gpt-backend/models"
	"gorm.io/gorm"
)

type LocationStateRepo struct {
	db *gorm.DB
}

func NewLocationStateRepo(db *gorm.DB) *LocationStateRepo {
	return &LocationStateRepo{db: db}
}

func (r *LocationStateRepo) InsertMany(ctx context.Context, states []*models.LocationState) error {
	if len(states) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Create(states).Error
}

func (r *LocationStateRepo) GetAll(ctx context.Context) ([]models.LocationState, error) {
	var states []models.LocationState
	err := r.db.WithContext(ctx).Order("id ASC").Find(&states).Error
	return states, err
}
