package services

import (
	"github.com/gpt-backend/models"
	"github.com/gpt-backend/repositories"
)

type SpaceService struct {
	repo repositories.SpaceRepo
}

func (s *SpaceService) CreateOne(space *models.Space) error {
	return s.repo.InsertOne(space)
}

func (s *SpaceService) UpdateOne(space *models.Space) error {
	return s.repo.UpdateOne(space)
}

func (s *SpaceService) DeleteOneById(id uint) error {
	return s.repo.DeleteOneById(id)
}

func (s *SpaceService) GetOneById(id uint) (*models.Space, error) {
	return s.repo.GetOneById(id)
}

func NewSpaceService(r repositories.SpaceRepo) *SpaceService {
	return &SpaceService{
		repo: r,
	}
}
