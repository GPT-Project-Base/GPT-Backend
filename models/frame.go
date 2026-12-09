package models

import (
	"gorm.io/gorm"
)

type Frame struct {
	gorm.Model
	Agent       uint `json:"agent"`
	Space       uint `json:"space"`
	Interaction uint `json:"interaction"`
	Frame       uint `json:"frame"`
}
