package repositories

import (
	"context"

	"github.com/gpt-backend/models"
	"gorm.io/gorm"
)

type AgentRepo struct {
	db *gorm.DB
}

func NewAgentRepo(db *gorm.DB) *AgentRepo {
	return &AgentRepo{db: db}
}

func (r *AgentRepo) InsertMany(ctx context.Context, agents []*models.Agent) error {
	if len(agents) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Create(agents).Error
}

func (r *AgentRepo) GetAll(ctx context.Context) ([]models.Agent, error) {
	var agents []models.Agent
	err := r.db.WithContext(ctx).Order("id ASC").Find(&agents).Error
	return agents, err
}
