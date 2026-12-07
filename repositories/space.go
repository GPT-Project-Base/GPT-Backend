package repositories

import (
	"gorm.io/gorm"
)

type SpaceRepo struct {
	db *gorm.DB
}
func NewSpaceRepo(db *gorm.DB) *SpaceRepo{
	return &SpaceRepo {
		db,
	}
}
