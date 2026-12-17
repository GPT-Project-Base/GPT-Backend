package services

import (
	"context"

	"github.com/gpt-backend/models"
	"github.com/gpt-backend/repositories"
)

type OpinionService struct {
	repo *repositories.OpinionRepo
}

func NewOpinionService(repo *repositories.OpinionRepo) *OpinionService {
	return &OpinionService{repo: repo}
}

func (s *OpinionService) CreateMany(ctx context.Context, opinions []*models.Opinion) error {
	return s.repo.InsertMany(ctx, opinions)
}

func (s *OpinionService) GetAll(ctx context.Context) ([]models.Opinion, error) {
	return s.repo.GetAll(ctx)
}
