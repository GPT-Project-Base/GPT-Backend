package models

import "gorm.io/gorm"

type RelationState struct {
	gorm.Model
	ObserverID  uint    `json:"-"`
	ObserveeID  uint    `json:"-"`
	Observer    Agent   `json:"observer" gorm:"foreignKey:ObserverID"`
	Observee    Agent   `json:"observee" gorm:"foreignKey:ObserveeID"`
	Frame       uint    `json:"frame"`
	Familiarity float64 `json:"familiarity"`
	Judgement   float64 `json:"judgement"`
}
