package models

import (
	"gorm.io/gorm"
)

type Space struct {
	gorm.Model
	Links []uint `json:"links" gorm:"serializer:json"`
}
