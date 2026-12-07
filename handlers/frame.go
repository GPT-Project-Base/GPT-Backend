package handlers

import (
	"github.com/gpt-backend/services"
)

type frameHandler struct {
	frameService 		services.FrameService
}

func newFrameHandler(frameService services.FrameService) *frameHandler {
	return &frameHandler {
		frameService: frameService,
	}
}
