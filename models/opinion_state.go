package models

import "gorm.io/gorm"

type OpinionState struct {
	gorm.Model
	AgentID    uint    `json:"-"`
	OpinionID  uint    `json:"-"`
	Agent      Agent   `json:"agent" gorm:"foreignKey:AgentID"`
	Opinion    Opinion `json:"opinion" gorm:"foreignKey:OpinionID"`
	Value      float64 `json:"value"`
	Confidence float64 `json:"confidence"`
	Frame      uint    `json:"frame"`
}
