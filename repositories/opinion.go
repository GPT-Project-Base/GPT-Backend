package repositories

import (
	"context"

	"github.com/gpt-backend/models"
	"gorm.io/gorm"
)

type OpinionRepo struct {
	db *gorm.DB
}

func NewOpinionRepo(db *gorm.DB) *OpinionRepo {
	return &OpinionRepo{db: db}
}

func (r *OpinionRepo) InsertMany(ctx context.Context, opinions []*models.Opinion) error {
	if len(opinions) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Create(opinions).Error
}

func (r *OpinionRepo) GetAll(ctx context.Context) ([]models.Opinion, error) {
	var opinions []models.Opinion
	err := r.db.WithContext(ctx).Order("id ASC").Find(&opinions).Error
	return opinions, err
}
