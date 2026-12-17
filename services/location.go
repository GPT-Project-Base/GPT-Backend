package services

import (
	"github.com/gpt-backend/models"
	"github.com/gpt-backend/repositories"
)

type LocationService struct {
	repo repositories.LocationRepo
}

func (s *LocationService) CreateOne(location *models.Location) error {
	return s.repo.InsertOne(location)
}

func (s *LocationService) UpdateOne(location *models.Location) error {
	return s.repo.UpdateOne(location)
}

func (s *LocationService) DeleteOneById(id uint) error {
	return s.repo.DeleteOneById(id)
}

func (s *LocationService) GetOneById(id uint) (*models.Location, error) {
	return s.repo.GetOneById(id)
}

func NewLocationService(r repositories.LocationRepo) *LocationService {
	return &LocationService{
		repo: r,
	}
}
