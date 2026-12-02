package database


import (
	"gorm.io/gorm"
	"github.com/glebarez/sqlite"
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

	return db, nil
}
