package handlers

import (
	"net/http"

	"github.com/gpt-backend/dto"
	"github.com/gpt-backend/services"
)

type frameHandler struct {
	frameService services.FrameService
}

func (h *frameHandler) createHandler(w http.ResponseWriter, r *http.Request) {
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

func (h *frameHandler) getOneByIdHandler(w http.ResponseWriter, r *http.Request) {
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

func (h *frameHandler) updateHandler(w http.ResponseWriter, r *http.Request) {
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

func (h *frameHandler) deleteOneByIdHandler(w http.ResponseWriter, r *http.Request) {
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

func newFrameHandler(frameService services.FrameService) *frameHandler {
	return &frameHandler{
		frameService: frameService,
	}
}
