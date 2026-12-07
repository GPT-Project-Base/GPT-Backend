package handlers

import (
	"net/http"
	"encoding/json"
	"github.com/gpt-backend/services"
)

type spaceHandler struct {
	spaceService 		services.spaceService
}


func newSpaceHandler(spaceService services.SpaceService) *spaceHandler {
	return &spaceHandler {
		spaceService: spaceService,
	}
}
