package handlers

import (
	"net/http"

	"github.com/gpt-backend/dto"
	"github.com/gpt-backend/services"
)

type EventHandler struct {
	service *services.EventService
}

func NewEventHandler(service *services.EventService) *EventHandler {
	return &EventHandler{service: service}
}

// CreateHandler godoc
// @Summary Create an event
// @Tags events
// @Accept json
// @Param request body dto.EventPostDTO true "Event to create"
// @Success 201 "Created"
// @Failure 400 "Malformed JSON or insert failure"
// @Router /event [post]
func (h *EventHandler) CreateHandler(w http.ResponseWriter, r *http.Request) {
	var request dto.EventPostDTO
	if !decodeJSON(w, r, &request) {
		return
	}

	if err := h.service.CreateOne(r.Context(), request.ToModel()); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

// GetByLayerHandler godoc
// @Summary Get the most recent event for a layer
// @Tags events
// @Produce json
// @Param layername path string true "Layer name"
// @Success 200 {object} dto.EventGetDTO
// @Failure 400 "Invalid layer name"
// @Failure 404 "Event not found"
// @Failure 500 "Internal server error"
// @Router /event/{layername} [get]
func (h *EventHandler) GetByLayerHandler(w http.ResponseWriter, r *http.Request) {
	layer := r.PathValue("layername")
	if layer == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	event, err := h.service.GetLatestByLayer(r.Context(), layer)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.NewEventGetDTO(event))
}
