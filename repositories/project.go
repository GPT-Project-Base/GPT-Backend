package repositories

import (
	"context"

	"github.com/gpt-backend/models"
	"gorm.io/gorm"
)

type ProjectRepo struct {
	db *gorm.DB
}

func NewProjectRepo(db *gorm.DB) *ProjectRepo {
	return &ProjectRepo{db: db}
}

func (r *ProjectRepo) GetFirst(ctx context.Context) (*models.Project, error) {
	var project models.Project
	if err := r.db.WithContext(ctx).Order("id ASC").First(&project).Error; err != nil {
		return nil, err
	}
	return &project, nil
}

func (r *ProjectRepo) InsertInit(
	ctx context.Context,
	project *models.Project,
	opinions []*models.Opinion,
	opinionStates []*models.OpinionState,
	locations []*models.Location,
	locationStates []*models.LocationState,
	agents []*models.Agent,
	relationStates []*models.RelationState,
) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if len(agents) > 0 {
			if err := tx.Create(agents).Error; err != nil {
				return err
			}
		}
		if len(locations) > 0 {
			if err := tx.Create(locations).Error; err != nil {
				return err
			}
		}
		if len(locationStates) > 0 {
			if err := tx.Create(locationStates).Error; err != nil {
				return err
			}
		}
		if len(opinions) > 0 {
			if err := tx.Create(opinions).Error; err != nil {
				return err
			}
		}
		if len(opinionStates) > 0 {
			if err := tx.Create(opinionStates).Error; err != nil {
				return err
			}
		}
		if len(relationStates) > 0 {
			if err := tx.Create(relationStates).Error; err != nil {
				return err
			}
		}
		return tx.Create(project).Error
	})
}

func (r *ProjectRepo) InsertState(
	ctx context.Context,
	relations []*models.RelationState,
	opinionStates []*models.OpinionState,
	locationStates []*models.LocationState,
) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if len(relations) > 0 {
			if err := tx.Create(relations).Error; err != nil {
				return err
			}
		}
		if len(opinionStates) > 0 {
			if err := tx.Create(opinionStates).Error; err != nil {
				return err
			}
		}
		if len(locationStates) > 0 {
			if err := tx.Create(locationStates).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
