package repositories

import (
	"github.com/gpt-backend/models"
	"gorm.io/gorm"
)

type RelationRepo struct {
	db *gorm.DB
}

func (r *RelationRepo) InsertOne(relation *models.Relation) error {
	return r.db.Create(relation).Error
}

func (r *RelationRepo) UpdateOne(relation *models.Relation) error {
	return r.db.Save(relation).Error
}

func (r *RelationRepo) DeleteOneById(id uint) error {
	return r.db.Delete(&models.Relation{}, id).Error
}

func (r *RelationRepo) GetOneById(id uint) (*models.Relation, error) {
	var relation models.Relation
	if err := r.db.First(&relation, id).Error; err != nil {
		return nil, err
	}

	return &relation, nil
}

func NewRelationRepo(db *gorm.DB) *RelationRepo {
	return &RelationRepo{
		db: db,
	}
}
