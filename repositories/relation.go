
package repositories

import (
	"gorm.io/gorm"
)

type RelationRepo struct {
	db *gorm.DB
}

func NewRelationRepo(db *gorm.DB) *RelationRepo{
	return &RelationRepo {
		db,
	}
}
