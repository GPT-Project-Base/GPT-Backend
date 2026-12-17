package models

import "gorm.io/gorm"

type LocationState struct {
	gorm.Model
	AgentID    uint     `json:"-"`
	LocationID uint     `json:"-"`
	Agent      Agent    `json:"agent" gorm:"foreignKey:AgentID"`
	Location   Location `json:"location" gorm:"foreignKey:LocationID"`
	Frame      uint     `json:"frame"`
}
