package handlers

import (
	"net/http"

	"github.com/gpt-backend/dto"
	"github.com/gpt-backend/services"
)

type OpinionHandler struct {
	opinionService services.OpinionService
}

// CreateHandler godoc
// @Summary Create an opinion
// @Tags opinions
// @Accept json
// @Param request body dto.OpinionCreate true "Opinion to create"
// @Success 201 "Created"
// @Failure 400 "Malformed JSON"
// @Failure 500 "Internal server error"
// @Router /opinion [post]
func (h *OpinionHandler) CreateHandler(w http.ResponseWriter, r *http.Request) {
	var request dto.OpinionCreate
	if !decodeJSON(w, r, &request) {
		return
	}

	opinion := request.ToModel()
	if err := h.opinionService.CreateOne(opinion); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

// GetOneByIdHandler godoc
// @Summary Get an opinion by ID
// @Tags opinions
// @Produce json
// @Param id path int true "Opinion ID" minimum(1)
// @Success 200 {object} dto.OpinionResponse
// @Failure 400 "Invalid ID"
// @Failure 404 "Opinion not found"
// @Failure 500 "Internal server error"
// @Router /opinion/{id} [get]
func (h *OpinionHandler) GetOneByIdHandler(w http.ResponseWriter, r *http.Request) {
	id, ok := requestID(w, r)
	if !ok {
		return
	}

	opinion, err := h.opinionService.GetOneById(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, dto.NewOpinionResponse(opinion))
}

// UpdateHandler godoc
// @Summary Partially update an opinion
// @Tags opinions
// @Accept json
// @Param id path int true "Opinion ID" minimum(1)
// @Param request body dto.OpinionUpdate true "Fields to update"
// @Success 204 "No Content"
// @Failure 400 "Invalid ID or malformed JSON"
// @Failure 404 "Opinion not found"
// @Failure 500 "Internal server error"
// @Router /opinion/{id} [patch]
func (h *OpinionHandler) UpdateHandler(w http.ResponseWriter, r *http.Request) {
	id, ok := requestID(w, r)
	if !ok {
		return
	}

	var request dto.OpinionUpdate
	if !decodeJSON(w, r, &request) {
		return
	}

	opinion, err := h.opinionService.GetOneById(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	request.ApplyToModel(opinion)

	if err := h.opinionService.UpdateOne(opinion); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// DeleteOneByIdHandler godoc
// @Summary Delete an opinion
// @Tags opinions
// @Param id path int true "Opinion ID" minimum(1)
// @Success 204 "No Content"
// @Failure 400 "Invalid ID"
// @Failure 404 "Opinion not found"
// @Failure 500 "Internal server error"
// @Router /opinion/{id} [delete]
func (h *OpinionHandler) DeleteOneByIdHandler(w http.ResponseWriter, r *http.Request) {
	id, ok := requestID(w, r)
	if !ok {
		return
	}

	if _, err := h.opinionService.GetOneById(id); err != nil {
		writeServiceError(w, err)
		return
	}
	if err := h.opinionService.DeleteOneById(id); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func NewOpinionHandler(opinionService services.OpinionService) *OpinionHandler {
	return &OpinionHandler{
		opinionService: opinionService,
	}
}
