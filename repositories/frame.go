package repositories

import (
	"gorm.io/gorm"
)

type FrameRepo struct {
	db *gorm.DB
}
