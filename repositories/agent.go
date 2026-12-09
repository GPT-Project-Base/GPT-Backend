package repositories

import (
	"github.com/gpt-backend/models"
	"gorm.io/gorm"
)

type AgentRepo struct {
	db *gorm.DB
}

func (r *AgentRepo) InsertOne(agent *models.Agent) error {
	return r.db.Create(agent).Error
}

// InsertAgent is retained for compatibility.
// Deprecated: use InsertOne.
func (r *AgentRepo) InsertAgent(agent *models.Agent) error {
	return r.InsertOne(agent)
}

func (r *AgentRepo) UpdateOne(agent *models.Agent) error {
	return r.db.Save(agent).Error
}

func (r *AgentRepo) DeleteOneById(id uint) error {
	return r.db.Delete(&models.Agent{}, id).Error
}

func (r *AgentRepo) GetOneById(id uint) (*models.Agent, error) {
	var agent models.Agent
	if err := r.db.First(&agent, id).Error; err != nil {
		return nil, err
	}

	return &agent, nil
}

func NewAgentRepo(db *gorm.DB) *AgentRepo {
	return &AgentRepo{
		db: db,
	}
}
