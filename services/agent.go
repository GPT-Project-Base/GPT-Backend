package services

import (
	"context"

	"github.com/gpt-backend/models"
	"github.com/gpt-backend/repositories"
)

type AgentService struct {
	repo *repositories.AgentRepo
}

func NewAgentService(repo *repositories.AgentRepo) *AgentService {
	return &AgentService{repo: repo}
}

func (s *AgentService) CreateMany(ctx context.Context, agents []*models.Agent) error {
	return s.repo.InsertMany(ctx, agents)
}

func (s *AgentService) GetAll(ctx context.Context) ([]models.Agent, error) {
	return s.repo.GetAll(ctx)
}
