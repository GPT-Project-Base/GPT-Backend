package handlers

import (
	"net/http"

	"github.com/gpt-backend/dto"
	"github.com/gpt-backend/models"
	"github.com/gpt-backend/services"
)

type OpinionHandler struct {
	service *services.OpinionService
}

func NewOpinionHandler(service *services.OpinionService) *OpinionHandler {
	return &OpinionHandler{service: service}
}

// CreateHandler godoc
// @Summary Create opinions
// @Tags opinions
// @Accept json
// @Param request body []dto.OpinionPostDTO true "Opinions to create"
// @Success 201 "Created"
// @Failure 400 "Malformed JSON or insert failure"
// @Router /opinion [post]
func (h *OpinionHandler) CreateHandler(w http.ResponseWriter, r *http.Request) {
	var request []dto.OpinionPostDTO
	if !decodeJSON(w, r, &request) {
		return
	}

	opinions := make([]*models.Opinion, 0, len(request))
	for _, item := range request {
		opinions = append(opinions, item.ToModel())
	}
	if err := h.service.CreateMany(r.Context(), opinions); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

// GetAllHandler godoc
// @Summary List opinions
// @Tags opinions
// @Produce json
// @Success 200 {array} dto.OpinionGetDTO
// @Failure 500 "Internal server error"
// @Router /opinion [get]
func (h *OpinionHandler) GetAllHandler(w http.ResponseWriter, r *http.Request) {
	opinions, err := h.service.GetAll(r.Context())
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.NewOpinionGetDTOs(opinions))
}
