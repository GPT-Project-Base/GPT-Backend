package services

import (
	"github.com/gpt-backend/models"
	"github.com/gpt-backend/repositories"
)

type OpinionService struct {
	repo repositories.OpinionRepo
}

func (s *OpinionService) CreateOne(opinion *models.Opinion) error {
	return s.repo.InsertOne(opinion)
}

func (s *OpinionService) UpdateOne(opinion *models.Opinion) error {
	return s.repo.UpdateOne(opinion)
}

func (s *OpinionService) DeleteOneById(id uint) error {
	return s.repo.DeleteOneById(id)
}

func (s *OpinionService) GetOneById(id uint) (*models.Opinion, error) {
	return s.repo.GetOneById(id)
}

func NewOpinionService(r repositories.OpinionRepo) *OpinionService {
	return &OpinionService{
		repo: r,
	}
}
