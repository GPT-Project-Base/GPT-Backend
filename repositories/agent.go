package repositories

import (
	"gorm.io/gorm"
)

type AgentRepo struct {
	db	*gorm.DB
}

func NewAgentRepo(db *gorm.DB) *AgentRepo{
	return &AgentRepo {
		db,
	}
}
