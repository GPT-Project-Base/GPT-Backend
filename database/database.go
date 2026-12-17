package database

import (
	"github.com/glebarez/sqlite"
	"github.com/gpt-backend/models"
	"gorm.io/gorm"
)

func NewDatabase(dbfile *string) (*gorm.DB, error) {
	var filename string
	if dbfile == nil {
		filename = "file::memory:?cache=shared"
	} else {
		filename = *dbfile
	}

	db, err := gorm.Open(sqlite.Open(filename), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	if err := db.AutoMigrate(
		&models.Project{},
		&models.Agent{},
		&models.Location{},
		&models.Opinion{},
		&models.LocationState{},
		&models.OpinionState{},
		&models.RelationState{},
		&models.Event{},
	); err != nil {
		return nil, err
	}

	return db, nil
}
