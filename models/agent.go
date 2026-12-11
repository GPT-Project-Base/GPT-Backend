package models

import (
	"gorm.io/gorm"
)

type Agent struct {
	gorm.Model
	Name           string `json:"name"`
	StartPos       uint   `json:"startPos"`
	Willingness    uint   `json:"willingness"`
	Susceptibility uint   `json:"susceptibility"`
	Opinions       []uint `json:"opinions" gorm:"serializer:json"`
	Confidence     []uint `json:"confidence" gorm:"serializer:json"`
}
