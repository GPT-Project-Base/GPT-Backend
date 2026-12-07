package services

import (
	"github.com/gpt-backend/repositories"
)

type SpaceService struct {
	repo		repositories.SpaceRepo
}

func NewSpaceService(r repositories.SpaceRepo) *SpaceService {
	return &SpaceService {
		repo: r,
	}
}
