package repositories

import (
	"gorm.io/gorm"
)

type FrameRepo struct {
	db *gorm.DB
}


func NewFrameRepo(db *gorm.DB) *FrameRepo{
	return &FrameRepo {
		db,
	}
}
