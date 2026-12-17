package handlers

import (
	"net/http"

	"github.com/gpt-backend/dto"
	"github.com/gpt-backend/services"
)

type RelationHandler struct {
	relationService services.RelationService
}

// CreateHandler godoc
// @Summary Create a relation
// @Tags relations
// @Accept json
// @Param request body dto.RelationCreate true "Relation to create"
// @Success 201 "Created"
// @Failure 400 "Malformed JSON"
// @Failure 500 "Internal server error"
// @Router /relation [post]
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

// GetOneByIdHandler godoc
// @Summary Get a relation by ID
// @Tags relations
// @Produce json
// @Param id path int true "Relation ID" minimum(1)
// @Success 200 {object} dto.RelationResponse
// @Failure 400 "Invalid ID"
// @Failure 404 "Relation not found"
// @Failure 500 "Internal server error"
// @Router /relation/{id} [get]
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

// UpdateHandler godoc
// @Summary Partially update a relation
// @Tags relations
// @Accept json
// @Param id path int true "Relation ID" minimum(1)
// @Param request body dto.RelationUpdate true "Fields to update"
// @Success 204 "No Content"
// @Failure 400 "Invalid ID or malformed JSON"
// @Failure 404 "Relation not found"
// @Failure 500 "Internal server error"
// @Router /relation/{id} [patch]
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

// DeleteOneByIdHandler godoc
// @Summary Delete a relation
// @Tags relations
// @Param id path int true "Relation ID" minimum(1)
// @Success 204 "No Content"
// @Failure 400 "Invalid ID"
// @Failure 404 "Relation not found"
// @Failure 500 "Internal server error"
// @Router /relation/{id} [delete]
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
