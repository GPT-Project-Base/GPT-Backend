package models

import (
	"gorm.io/gorm"
)

type Relation struct {
	gorm.Model
	Observer 		uint
	Observee		uint
	Familiarity		uint
	Judgment		uint
}
