package models

import (
	"gorm.io/gorm"
)

type Location struct {
	gorm.Model
	Links []uint `json:"links" gorm:"serializer:json"`
}
