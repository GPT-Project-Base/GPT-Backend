package handlers


import (
	"net/http"
	"encoding/json"
	"github.com/gpt-backend/services"
)

type relationHandler struct {
	relationService 		services.RelationService
}

func newRelationHandler(relationService services.RelationService) *relationHandler {
	return &relationHandler {
		relationService: relationService,
	}
}
