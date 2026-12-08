package handlers

import (
	"net/http"

	"github.com/gpt-backend/dto"
	"github.com/gpt-backend/services"
)

type relationHandler struct {
	relationService services.RelationService
}

func (h *relationHandler) createHandler(w http.ResponseWriter, r *http.Request) {
	var request dto.RelationCreate
	if !decodeJSON(w, r, &request) {
		return
	}

	relation := request.ToModel()
	if err := h.relationService.CreateOne(relation); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func (h *relationHandler) getOneByIdHandler(w http.ResponseWriter, r *http.Request) {
	id, ok := requestID(w, r)
	if !ok {
		return
	}

	relation, err := h.relationService.GetOneById(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, dto.NewRelationResponse(relation))
}

func (h *relationHandler) updateHandler(w http.ResponseWriter, r *http.Request) {
	id, ok := requestID(w, r)
	if !ok {
		return
	}

	var request dto.RelationUpdate
	if !decodeJSON(w, r, &request) {
		return
	}

	relation, err := h.relationService.GetOneById(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	request.ApplyToModel(relation)

	if err := h.relationService.UpdateOne(relation); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *relationHandler) deleteOneByIdHandler(w http.ResponseWriter, r *http.Request) {
	id, ok := requestID(w, r)
	if !ok {
		return
	}

	if _, err := h.relationService.GetOneById(id); err != nil {
		writeServiceError(w, err)
		return
	}
	if err := h.relationService.DeleteOneById(id); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func newRelationHandler(relationService services.RelationService) *relationHandler {
	return &relationHandler{
		relationService: relationService,
	}
}
