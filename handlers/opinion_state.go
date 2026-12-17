package handlers

import (
	"net/http"

	"github.com/gpt-backend/dto"
	"github.com/gpt-backend/models"
	"github.com/gpt-backend/services"
)

type OpinionStateHandler struct {
	service *services.OpinionStateService
}

func NewOpinionStateHandler(service *services.OpinionStateService) *OpinionStateHandler {
	return &OpinionStateHandler{service: service}
}

// CreateHandler godoc
// @Summary Create opinion states
// @Tags opinion-states
// @Accept json
// @Param request body []dto.OpinionStatePostDTO true "Opinion states to create"
// @Success 201 "Created"
// @Failure 400 "Malformed JSON or insert failure"
// @Router /opinion/state [post]
func (h *OpinionStateHandler) CreateHandler(w http.ResponseWriter, r *http.Request) {
	var request []dto.OpinionStatePostDTO
	if !decodeJSON(w, r, &request) {
		return
	}

	states := make([]*models.OpinionState, 0, len(request))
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
// @Summary List opinion states
// @Tags opinion-states
// @Produce json
// @Success 200 {array} dto.OpinionStateGetDTO
// @Failure 500 "Internal server error"
// @Router /opinion/state [get]
func (h *OpinionStateHandler) GetAllHandler(w http.ResponseWriter, r *http.Request) {
	states, err := h.service.GetAll(r.Context())
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.NewOpinionStateGetDTOs(states))
}
