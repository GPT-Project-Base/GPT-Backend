package models

import "gorm.io/gorm"

type Project struct {
	gorm.Model
	Seed      int64  `json:"seed"`
	MaxFrames uint   `json:"max_frames"`
	Name      string `json:"name"`
}
