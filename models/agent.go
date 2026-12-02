package models

import (
	"gorm.io/gorm"
)

type Agent struct {
	gorm.Model
	Willingness 	uint
	Susceptibility	uint
	Opinions		[]uint
	Confidence 		[]uint
}
