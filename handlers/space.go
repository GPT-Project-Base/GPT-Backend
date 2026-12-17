package handlers

import (
	"net/http"

	"github.com/gpt-backend/dto"
	"github.com/gpt-backend/services"
)

type SpaceHandler struct {
	spaceService services.SpaceService
}

// CreateHandler godoc
// @Summary Create a space
// @Tags spaces
// @Accept json
// @Param request body dto.SpaceCreate true "Space to create"
// @Success 201 "Created"
// @Failure 400 "Malformed JSON"
// @Failure 500 "Internal server error"
// @Router /space [post]
func (h *SpaceHandler) CreateHandler(w http.ResponseWriter, r *http.Request) {
	var request dto.SpaceCreate
	if !decodeJSON(w, r, &request) {
		return
	}

	space := request.ToModel()
	if err := h.spaceService.CreateOne(space); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

// GetOneByIdHandler godoc
// @Summary Get a space by ID
// @Tags spaces
// @Produce json
// @Param id path int true "Space ID" minimum(1)
// @Success 200 {object} dto.SpaceResponse
// @Failure 400 "Invalid ID"
// @Failure 404 "Space not found"
// @Failure 500 "Internal server error"
// @Router /space/{id} [get]
func (h *SpaceHandler) GetOneByIdHandler(w http.ResponseWriter, r *http.Request) {
	id, ok := requestID(w, r)
	if !ok {
		return
	}

	space, err := h.spaceService.GetOneById(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, dto.NewSpaceResponse(space))
}

// UpdateHandler godoc
// @Summary Partially update a space
// @Tags spaces
// @Accept json
// @Param id path int true "Space ID" minimum(1)
// @Param request body dto.SpaceUpdate true "Fields to update"
// @Success 204 "No Content"
// @Failure 400 "Invalid ID or malformed JSON"
// @Failure 404 "Space not found"
// @Failure 500 "Internal server error"
// @Router /space/{id} [patch]
func (h *SpaceHandler) UpdateHandler(w http.ResponseWriter, r *http.Request) {
	id, ok := requestID(w, r)
	if !ok {
		return
	}

	var request dto.SpaceUpdate
	if !decodeJSON(w, r, &request) {
		return
	}

	space, err := h.spaceService.GetOneById(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	request.ApplyToModel(space)

	if err := h.spaceService.UpdateOne(space); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// DeleteOneByIdHandler godoc
// @Summary Delete a space
// @Tags spaces
// @Param id path int true "Space ID" minimum(1)
// @Success 204 "No Content"
// @Failure 400 "Invalid ID"
// @Failure 404 "Space not found"
// @Failure 500 "Internal server error"
// @Router /space/{id} [delete]
func (h *SpaceHandler) DeleteOneByIdHandler(w http.ResponseWriter, r *http.Request) {
	id, ok := requestID(w, r)
	if !ok {
		return
	}

	if _, err := h.spaceService.GetOneById(id); err != nil {
		writeServiceError(w, err)
		return
	}
	if err := h.spaceService.DeleteOneById(id); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func NewSpaceHandler(spaceService services.SpaceService) *SpaceHandler {
	return &SpaceHandler{
		spaceService: spaceService,
	}
}
