package services

import (
	"github.com/gpt-backend/models"
	"github.com/gpt-backend/repositories"
)

type RelationService struct {
	repo repositories.RelationRepo
}

func (s *RelationService) CreateOne(relation *models.Relation) error {
	return s.repo.InsertOne(relation)
}

func (s *RelationService) UpdateOne(relation *models.Relation) error {
	return s.repo.UpdateOne(relation)
}

func (s *RelationService) DeleteOneById(id uint) error {
	return s.repo.DeleteOneById(id)
}

func (s *RelationService) GetOneById(id uint) (*models.Relation, error) {
	return s.repo.GetOneById(id)
}

func NewRelationService(r repositories.RelationRepo) *RelationService {
	return &RelationService{
		repo: r,
	}
}
