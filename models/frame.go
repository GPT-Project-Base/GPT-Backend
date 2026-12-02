package models

import (
	"gorm.io/gorm"
)

type Frame struct {
	gorm.Model
	PersonID		uint
	NodeID			uint
	Frame			uint
	InterID			uint
}
