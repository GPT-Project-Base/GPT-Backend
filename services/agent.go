package services

import (
	"github.com/gpt-backend/models"
	"github.com/gpt-backend/repositories"
)

type AgentService struct {
	repo repositories.AgentRepo
}

func (s *AgentService) CreateOne(agent *models.Agent) error {
	return s.repo.InsertOne(agent)
}

// CreateAgentService is retained for compatibility.
// Deprecated: use CreateOne.
func (s *AgentService) CreateAgentService(agent *models.Agent) error {
	return s.CreateOne(agent)
}

func (s *AgentService) UpdateOne(agent *models.Agent) error {
	return s.repo.UpdateOne(agent)
}

func (s *AgentService) DeleteOneById(id uint) error {
	return s.repo.DeleteOneById(id)
}

func (s *AgentService) GetOneById(id uint) (*models.Agent, error) {
	return s.repo.GetOneById(id)
}

func NewAgentService(r repositories.AgentRepo) *AgentService {
	return &AgentService{
		repo: r,
	}
}
