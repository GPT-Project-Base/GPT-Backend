package services

import (
	"github.com/gpt-backend/models"
	"github.com/gpt-backend/repositories"
)

type AgentService struct {
	repo		repositories.AgentRepo
}

func (s *AgentService) CreateAgentService(m *models.Agent) {

	s.repo.

}

func NewAgentService(r repositories.AgentRepo) *AgentService {
	return &AgentService {
		repo: r,
	}
}
