package repositories

import (
	"context"

	"github.com/gpt-backend/models"
	"gorm.io/gorm"
)

type OpinionStateRepo struct {
	db *gorm.DB
}

func NewOpinionStateRepo(db *gorm.DB) *OpinionStateRepo {
	return &OpinionStateRepo{db: db}
}

func (r *OpinionStateRepo) InsertMany(ctx context.Context, states []*models.OpinionState) error {
	if len(states) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Create(states).Error
}

func (r *OpinionStateRepo) GetAll(ctx context.Context) ([]models.OpinionState, error) {
	var states []models.OpinionState
	err := r.db.WithContext(ctx).Order("id ASC").Find(&states).Error
	return states, err
}
