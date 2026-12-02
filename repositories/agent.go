package repositories

import (
	"gorm.io/gorm"
)

type AgentRepo struct {
	db	*gorm.DB
}
