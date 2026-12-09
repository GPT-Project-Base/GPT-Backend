package handlers

import (
	"net/http"

	"github.com/gpt-backend/dto"
	"github.com/gpt-backend/services"
)

type SpaceHandler struct {
	spaceService services.SpaceService
}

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
