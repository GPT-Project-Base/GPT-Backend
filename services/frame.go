package services

import (
	"github.com/gpt-backend/repositories"
)

type FrameService struct {
	repo		repositories.FrameRepo
}

func NewFrameService(r repositories.FrameRepo) *FrameService {
	return &FrameService {
		repo: r,
	}
}
