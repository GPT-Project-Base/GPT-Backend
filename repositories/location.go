package repositories

import (
	"github.com/gpt-backend/models"
	"gorm.io/gorm"
)

type LocationRepo struct {
	db *gorm.DB
}

func (r *LocationRepo) InsertOne(location *models.Location) error {
	return r.db.Create(location).Error
}

func (r *LocationRepo) UpdateOne(location *models.Location) error {
	return r.db.Save(location).Error
}

func (r *LocationRepo) DeleteOneById(id uint) error {
	return r.db.Delete(&models.Location{}, id).Error
}

func (r *LocationRepo) GetOneById(id uint) (*models.Location, error) {
	var location models.Location
	if err := r.db.First(&location, id).Error; err != nil {
		return nil, err
	}

	return &location, nil
}

func NewLocationRepo(db *gorm.DB) *LocationRepo {
	return &LocationRepo{
		db: db,
	}
}
