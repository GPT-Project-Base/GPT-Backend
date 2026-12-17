package models

import "gorm.io/gorm"

type Agent struct {
	gorm.Model
	Name           string  `json:"name"`
	Susceptibility float64 `json:"susceptibility"`
	Willingness    float64 `json:"willingness"`
}
