package services

import (
	"github.com/gpt-backend/repositories"
)

type RelationService struct {
	repo		repositories.RelationRepo
}

func NewRelationService(r repositories.RelationRepo) *RelationService {
	return &RelationService {
		repo: r,
	}
}
