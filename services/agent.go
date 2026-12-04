package services

import (
	"github.com/gpt-backend/repositories"
	"github.com/gpt-backend/models"
	"context"
)

type AgentService struct {
	repo		repositories.AgentRepo
}

func (s *AgentService) CreateAgent(ctx context.Context, agent *models.Agent) (models.Agent, error) {

}

func NewAgentService(r repositories.AgentRepo) *AgentService {
	return &AgentService {
		repo: r,
	}
}
