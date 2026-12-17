package models

import "gorm.io/gorm"

type Event struct {
	gorm.Model
	Layer  string `json:"layer"`
	Status string `json:"status"`
}
