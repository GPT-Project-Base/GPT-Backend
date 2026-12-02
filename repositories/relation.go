
package repositories

import (
	"gorm.io/gorm"
)

type RelationRepo struct {
	db *gorm.DB
}
