package repositories

import (
	"github.com/gpt-backend/models"
	"gorm.io/gorm"
)

type FrameRepo struct {
	db *gorm.DB
}

func (r *FrameRepo) InsertOne(frame *models.Frame) error {
	return r.db.Create(frame).Error
}

func (r *FrameRepo) UpdateOne(frame *models.Frame) error {
	return r.db.Save(frame).Error
}

func (r *FrameRepo) DeleteOneById(id uint) error {
	return r.db.Delete(&models.Frame{}, id).Error
}

func (r *FrameRepo) GetOneById(id uint) (*models.Frame, error) {
	var frame models.Frame
	if err := r.db.First(&frame, id).Error; err != nil {
		return nil, err
	}

	return &frame, nil
}

func NewFrameRepo(db *gorm.DB) *FrameRepo {
	return &FrameRepo{
		db: db,
	}
}
