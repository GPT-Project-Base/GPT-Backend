package repositories

import (
	"github.com/gpt-backend/models"
	"gorm.io/gorm"
)

type SpaceRepo struct {
	db *gorm.DB
}

func (r *SpaceRepo) InsertOne(space *models.Space) error {
	return r.db.Create(space).Error
}

func (r *SpaceRepo) UpdateOne(space *models.Space) error {
	return r.db.Save(space).Error
}

func (r *SpaceRepo) DeleteOneById(id uint) error {
	return r.db.Delete(&models.Space{}, id).Error
}

func (r *SpaceRepo) GetOneById(id uint) (*models.Space, error) {
	var space models.Space
	if err := r.db.First(&space, id).Error; err != nil {
		return nil, err
	}

	return &space, nil
}

func NewSpaceRepo(db *gorm.DB) *SpaceRepo {
	return &SpaceRepo{
		db: db,
	}
}
