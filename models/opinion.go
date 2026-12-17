package models

import (
	"gorm.io/gorm"
)

type Opinion struct {
	gorm.Model
	Topic string `json:"topic"`
}
