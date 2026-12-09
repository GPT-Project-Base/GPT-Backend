package models

import (
	"gorm.io/gorm"
)

type Relation struct {
	gorm.Model
	Observer    uint `json:"observer"`
	Observee    uint `json:"observee"`
	Familiarity uint `json:"familiarity"`
	Judgment    uint `json:"judgment"`
}
