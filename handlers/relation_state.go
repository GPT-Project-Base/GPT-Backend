package handlers

import (
	"net/http"

	"github.com/gpt-backend/dto"
	"github.com/gpt-backend/models"
	"github.com/gpt-backend/services"
)

type RelationStateHandler struct {
	service *services.RelationStateService
}

func NewRelationStateHandler(service *services.RelationStateService) *RelationStateHandler {
	return &RelationStateHandler{service: service}
}

// CreateHandler godoc
// @Summary Create relation states
// @Tags relation-states
// @Accept json
// @Param request body []dto.RelationStatePostDTO true "Relation states to create"
// @Success 201 "Created"
// @Failure 400 "Malformed JSON or insert failure"
// @Router /relation [post]
func (h *RelationStateHandler) CreateHandler(w http.ResponseWriter, r *http.Request) {
	var request []dto.RelationStatePostDTO
	if !decodeJSON(w, r, &request) {
		return
	}

	states := make([]*models.RelationState, 0, len(request))
	for _, item := range request {
		states = append(states, item.ToModel())
	}
	if err := h.service.CreateMany(r.Context(), states); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

// GetAllHandler godoc
// @Summary List relation states
// @Tags relation-states
// @Produce json
// @Success 200 {array} dto.RelationStateGetDTO
// @Failure 500 "Internal server error"
// @Router /relation [get]
func (h *RelationStateHandler) GetAllHandler(w http.ResponseWriter, r *http.Request) {
	states, err := h.service.GetAll(r.Context())
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.NewRelationStateGetDTOs(states))
}
