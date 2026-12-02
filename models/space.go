package models

import (
	"gorm.io/gorm"
)

type Space struct {
	gorm.Model
	Connecting		[]uint
}
