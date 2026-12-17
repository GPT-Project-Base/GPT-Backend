package handlers

import (
	"net/http"

	"github.com/gpt-backend/dto"
	"github.com/gpt-backend/services"
)

type LocationHandler struct {
	locationService services.LocationService
}

// CreateHandler godoc
// @Summary Create a location
// @Tags locations
// @Accept json
// @Param request body dto.LocationCreate true "Location to create"
// @Success 201 "Created"
// @Failure 400 "Malformed JSON"
// @Failure 500 "Internal server error"
// @Router /location [post]
func (h *LocationHandler) CreateHandler(w http.ResponseWriter, r *http.Request) {
	var request dto.LocationCreate
	if !decodeJSON(w, r, &request) {
		return
	}

	location := request.ToModel()
	if err := h.locationService.CreateOne(location); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

// GetOneByIdHandler godoc
// @Summary Get a location by ID
// @Tags locations
// @Produce json
// @Param id path int true "Location ID" minimum(1)
// @Success 200 {object} dto.LocationResponse
// @Failure 400 "Invalid ID"
// @Failure 404 "Location not found"
// @Failure 500 "Internal server error"
// @Router /location/{id} [get]
func (h *LocationHandler) GetOneByIdHandler(w http.ResponseWriter, r *http.Request) {
	id, ok := requestID(w, r)
	if !ok {
		return
	}

	location, err := h.locationService.GetOneById(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, dto.NewLocationResponse(location))
}

// UpdateHandler godoc
// @Summary Partially update a location
// @Tags locations
// @Accept json
// @Param id path int true "Location ID" minimum(1)
// @Param request body dto.LocationUpdate true "Fields to update"
// @Success 204 "No Content"
// @Failure 400 "Invalid ID or malformed JSON"
// @Failure 404 "Location not found"
// @Failure 500 "Internal server error"
// @Router /location/{id} [patch]
func (h *LocationHandler) UpdateHandler(w http.ResponseWriter, r *http.Request) {
	id, ok := requestID(w, r)
	if !ok {
		return
	}

	var request dto.LocationUpdate
	if !decodeJSON(w, r, &request) {
		return
	}

	location, err := h.locationService.GetOneById(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	request.ApplyToModel(location)

	if err := h.locationService.UpdateOne(location); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// DeleteOneByIdHandler godoc
// @Summary Delete a location
// @Tags locations
// @Param id path int true "Location ID" minimum(1)
// @Success 204 "No Content"
// @Failure 400 "Invalid ID"
// @Failure 404 "Location not found"
// @Failure 500 "Internal server error"
// @Router /location/{id} [delete]
func (h *LocationHandler) DeleteOneByIdHandler(w http.ResponseWriter, r *http.Request) {
	id, ok := requestID(w, r)
	if !ok {
		return
	}

	if _, err := h.locationService.GetOneById(id); err != nil {
		writeServiceError(w, err)
		return
	}
	if err := h.locationService.DeleteOneById(id); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func NewLocationHandler(locationService services.LocationService) *LocationHandler {
	return &LocationHandler{
		locationService: locationService,
	}
}
