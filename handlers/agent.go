package handlers

import (
	"net/http"

	"github.com/gpt-backend/dto"
	"github.com/gpt-backend/models"
	"github.com/gpt-backend/services"
)

type AgentHandler struct {
	service *services.AgentService
}

func NewAgentHandler(service *services.AgentService) *AgentHandler {
	return &AgentHandler{service: service}
}

// CreateHandler godoc
// @Summary Create agents
// @Tags agents
// @Accept json
// @Param request body []dto.AgentPostDTO true "Agents to create"
// @Success 201 "Created"
// @Failure 400 "Malformed JSON or insert failure"
// @Router /agent [post]
func (h *AgentHandler) CreateHandler(w http.ResponseWriter, r *http.Request) {
	var request []dto.AgentPostDTO
	if !decodeJSON(w, r, &request) {
		return
	}

	agents := make([]*models.Agent, 0, len(request))
	for _, item := range request {
		agents = append(agents, item.ToModel())
	}
	if err := h.service.CreateMany(r.Context(), agents); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

// GetAllHandler godoc
// @Summary List agents
// @Tags agents
// @Produce json
// @Success 200 {array} dto.AgentGetDTO
// @Failure 500 "Internal server error"
// @Router /agent [get]
func (h *AgentHandler) GetAllHandler(w http.ResponseWriter, r *http.Request) {
	agents, err := h.service.GetAll(r.Context())
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dto.NewAgentGetDTOs(agents))
}
