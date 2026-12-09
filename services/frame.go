package services

import (
	"github.com/gpt-backend/models"
	"github.com/gpt-backend/repositories"
)

type FrameService struct {
	repo repositories.FrameRepo
}

func (s *FrameService) CreateOne(frame *models.Frame) error {
	return s.repo.InsertOne(frame)
}

func (s *FrameService) UpdateOne(frame *models.Frame) error {
	return s.repo.UpdateOne(frame)
}

func (s *FrameService) DeleteOneById(id uint) error {
	return s.repo.DeleteOneById(id)
}

func (s *FrameService) GetOneById(id uint) (*models.Frame, error) {
	return s.repo.GetOneById(id)
}

func NewFrameService(r repositories.FrameRepo) *FrameService {
	return &FrameService{
		repo: r,
	}
}
