package repositories

import (
	"context"

	"github.com/gpt-backend/models"
	"gorm.io/gorm"
)

type RelationStateRepo struct {
	db *gorm.DB
}

func NewRelationStateRepo(db *gorm.DB) *RelationStateRepo {
	return &RelationStateRepo{db: db}
}

func (r *RelationStateRepo) InsertMany(ctx context.Context, states []*models.RelationState) error {
	if len(states) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Create(states).Error
}

func (r *RelationStateRepo) GetAll(ctx context.Context) ([]models.RelationState, error) {
	var states []models.RelationState
	err := r.db.WithContext(ctx).Order("id ASC").Find(&states).Error
	return states, err
}
