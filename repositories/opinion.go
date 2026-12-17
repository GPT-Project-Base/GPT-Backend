package repositories

import (
	"github.com/gpt-backend/models"
	"gorm.io/gorm"
)

type OpinionRepo struct {
	db *gorm.DB
}

func (r *OpinionRepo) InsertOne(opinion *models.Opinion) error {
	return r.db.Create(opinion).Error
}

func (r *OpinionRepo) UpdateOne(opinion *models.Opinion) error {
	return r.db.Save(opinion).Error
}

func (r *OpinionRepo) DeleteOneById(id uint) error {
	return r.db.Delete(&models.Opinion{}, id).Error
}

func (r *OpinionRepo) GetOneById(id uint) (*models.Opinion, error) {
	var opinion models.Opinion
	if err := r.db.First(&opinion, id).Error; err != nil {
		return nil, err
	}

	return &opinion, nil
}

func NewOpinionRepo(db *gorm.DB) *OpinionRepo {
	return &OpinionRepo{
		db: db,
	}
}
