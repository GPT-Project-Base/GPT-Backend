package handlers

import (
	"net/http"

	"github.com/gpt-backend/dto"
	"github.com/gpt-backend/models"
	"github.com/gpt-backend/services"
)

type LocationHandler struct {
	service *services.LocationService
}

func NewLocationHandler(service *services.LocationService) *LocationHandler {
	return &LocationHandler{service: service}
}

// CreateHandler godoc
// @Summary Create locations
// @Tags locations
// @Accept json
// @Param request body []dto.LocationPostDTO true "Locations to create"
// @Success 201 "Created"
// @Failure 400 "Malformed JSON or insert failure"
// @Router /location [post]
func (h *LocationHandler) CreateHandler(w http.ResponseWriter, r *http.Request) {
	var request []dto.LocationPostDTO
	if !decodeJSON(w, r, &request) {
		return
	}

	locations := make([]*models.Location, 0, len(request))
	for _, item := range request {
		locations = append(locations, item.ToModel())
	}
	if err := h.service.CreateMany(r.Context(), locations); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

// GetAllHandler godoc
// @Summary List locations
// @Tags locations
// @Produce json
// @Success 200 {array} dto.LocationGetDTO
// @Failure 500 "Internal server error"
// @Router /location [get]
func (h *LocationHandler) GetAllHandler(w http.ResponseWriter, r *http.Request) {
	locations, err := h.service.GetAll(r.Context())
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.NewLocationGetDTOs(locations))
}
