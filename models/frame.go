package models

import (
	"gorm.io/gorm"
)

type Frame struct {
	gorm.Model
	Agent       uint `json:"agent"`
	Location    uint `json:"location"`
	Interaction uint `json:"interaction"`
	Frame       uint `json:"frame"`
}
