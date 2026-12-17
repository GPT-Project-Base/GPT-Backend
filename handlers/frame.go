package handlers

import (
	"net/http"

	"github.com/gpt-backend/dto"
	"github.com/gpt-backend/services"
)

type FrameHandler struct {
	frameService services.FrameService
}

// CreateHandler godoc
// @Summary Create a frame
// @Tags frames
// @Accept json
// @Param request body dto.FrameCreate true "Frame to create"
// @Success 201 "Created"
// @Failure 400 "Malformed JSON"
// @Failure 500 "Internal server error"
// @Router /frame [post]
func (h *FrameHandler) CreateHandler(w http.ResponseWriter, r *http.Request) {
	var request dto.FrameCreate
	if !decodeJSON(w, r, &request) {
		return
	}

	frame := request.ToModel()
	if err := h.frameService.CreateOne(frame); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

// GetOneByIdHandler godoc
// @Summary Get a frame by ID
// @Tags frames
// @Produce json
// @Param id path int true "Frame ID" minimum(1)
// @Success 200 {object} dto.FrameResponse
// @Failure 400 "Invalid ID"
// @Failure 404 "Frame not found"
// @Failure 500 "Internal server error"
// @Router /frame/{id} [get]
func (h *FrameHandler) GetOneByIdHandler(w http.ResponseWriter, r *http.Request) {
	id, ok := requestID(w, r)
	if !ok {
		return
	}

	frame, err := h.frameService.GetOneById(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, dto.NewFrameResponse(frame))
}

// UpdateHandler godoc
// @Summary Partially update a frame
// @Tags frames
// @Accept json
// @Param id path int true "Frame ID" minimum(1)
// @Param request body dto.FrameUpdate true "Fields to update"
// @Success 204 "No Content"
// @Failure 400 "Invalid ID or malformed JSON"
// @Failure 404 "Frame not found"
// @Failure 500 "Internal server error"
// @Router /frame/{id} [patch]
func (h *FrameHandler) UpdateHandler(w http.ResponseWriter, r *http.Request) {
	id, ok := requestID(w, r)
	if !ok {
		return
	}

	var request dto.FrameUpdate
	if !decodeJSON(w, r, &request) {
		return
	}

	frame, err := h.frameService.GetOneById(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	request.ApplyToModel(frame)

	if err := h.frameService.UpdateOne(frame); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// DeleteOneByIdHandler godoc
// @Summary Delete a frame
// @Tags frames
// @Param id path int true "Frame ID" minimum(1)
// @Success 204 "No Content"
// @Failure 400 "Invalid ID"
// @Failure 404 "Frame not found"
// @Failure 500 "Internal server error"
// @Router /frame/{id} [delete]
func (h *FrameHandler) DeleteOneByIdHandler(w http.ResponseWriter, r *http.Request) {
	id, ok := requestID(w, r)
	if !ok {
		return
	}

	if _, err := h.frameService.GetOneById(id); err != nil {
		writeServiceError(w, err)
		return
	}
	if err := h.frameService.DeleteOneById(id); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func NewFrameHandler(frameService services.FrameService) *FrameHandler {
	return &FrameHandler{
		frameService: frameService,
	}
}
