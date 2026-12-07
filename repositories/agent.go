package repositories

import (
	"github.com/gpt-backend/models"
	"gorm.io/gorm"
)

type AgentRepo struct {
	db	*gorm.DB
}

func (r *AgentRepo) InsertAgent(agent *models.Agent) {

	r.db.Create(agent)

}

func NewAgentRepo(db *gorm.DB) *AgentRepo{
	return &AgentRepo {
		db,
	}
}
