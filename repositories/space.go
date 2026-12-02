package repositories

import (
	"gorm.io/gorm"
)

type SpaceRepo struct {
	db *gorm.DB
}
