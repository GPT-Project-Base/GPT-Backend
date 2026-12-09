package handlers

import (
	"net/http"

	"github.com/gpt-backend/dto"
	"github.com/gpt-backend/services"
)

type RelationHandler struct {
	relationService services.RelationService
}

func (h *RelationHandler) CreateHandler(w http.ResponseWriter, r *http.Request) {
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

func (h *RelationHandler) GetOneByIdHandler(w http.ResponseWriter, r *http.Request) {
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

func (h *RelationHandler) UpdateHandler(w http.ResponseWriter, r *http.Request) {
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

func (h *RelationHandler) DeleteOneByIdHandler(w http.ResponseWriter, r *http.Request) {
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

func NewRelationHandler(relationService services.RelationService) *RelationHandler {
	return &RelationHandler{
		relationService: relationService,
	}
}
