package handlers

import (
	"net/http"

	"github.com/gpt-backend/dto"
	"github.com/gpt-backend/models"
	"github.com/gpt-backend/services"
)

type LocationStateHandler struct {
	service *services.LocationStateService
}

func NewLocationStateHandler(service *services.LocationStateService) *LocationStateHandler {
	return &LocationStateHandler{service: service}
}

// CreateHandler godoc
// @Summary Create location states
// @Tags location-states
// @Accept json
// @Param request body []dto.LocationStatePostDTO true "Location states to create"
// @Success 201 "Created"
// @Failure 400 "Malformed JSON or insert failure"
// @Router /location/state [post]
func (h *LocationStateHandler) CreateHandler(w http.ResponseWriter, r *http.Request) {
	var request []dto.LocationStatePostDTO
	if !decodeJSON(w, r, &request) {
		return
	}

	states := make([]*models.LocationState, 0, len(request))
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
// @Summary List location states
// @Tags location-states
// @Produce json
// @Success 200 {array} dto.LocationStateGetDTO
// @Failure 500 "Internal server error"
// @Router /location/state [get]
func (h *LocationStateHandler) GetAllHandler(w http.ResponseWriter, r *http.Request) {
	states, err := h.service.GetAll(r.Context())
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.NewLocationStateGetDTOs(states))
}
