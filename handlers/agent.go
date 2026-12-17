package handlers

import (
	"net/http"

	"github.com/gpt-backend/dto"
	"github.com/gpt-backend/services"
)

type AgentHandler struct {
	service services.AgentService
}

// CreateHandler godoc
// @Summary Create an agent
// @Tags agents
// @Accept json
// @Param request body dto.AgentCreate true "Agent to create"
// @Success 201 "Created"
// @Failure 400 "Malformed JSON"
// @Failure 500 "Internal server error"
// @Router /agent [post]
func (h *AgentHandler) CreateHandler(w http.ResponseWriter, r *http.Request) {
	var request dto.AgentCreate
	if !decodeJSON(w, r, &request) {
		return
	}

	agent := request.ToModel()
	if err := h.service.CreateOne(agent); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

// GetOneByIdHandler godoc
// @Summary Get an agent by ID
// @Tags agents
// @Produce json
// @Param id path int true "Agent ID" minimum(1)
// @Success 200 {object} dto.AgentResponse
// @Failure 400 "Invalid ID"
// @Failure 404 "Agent not found"
// @Failure 500 "Internal server error"
// @Router /agent/{id} [get]
func (h *AgentHandler) GetOneByIdHandler(w http.ResponseWriter, r *http.Request) {
	id, ok := requestID(w, r)
	if !ok {
		return
	}

	agent, err := h.service.GetOneById(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, dto.NewAgentResponse(agent))
}

// UpdateHandler godoc
// @Summary Partially update an agent
// @Tags agents
// @Accept json
// @Param id path int true "Agent ID" minimum(1)
// @Param request body dto.AgentUpdate true "Fields to update"
// @Success 204 "No Content"
// @Failure 400 "Invalid ID or malformed JSON"
// @Failure 404 "Agent not found"
// @Failure 500 "Internal server error"
// @Router /agent/{id} [patch]
func (h *AgentHandler) UpdateHandler(w http.ResponseWriter, r *http.Request) {
	id, ok := requestID(w, r)
	if !ok {
		return
	}

	var request dto.AgentUpdate
	if !decodeJSON(w, r, &request) {
		return
	}

	agent, err := h.service.GetOneById(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	request.ApplyToModel(agent)

	if err := h.service.UpdateOne(agent); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// DeleteOneByIdHandler godoc
// @Summary Delete an agent
// @Tags agents
// @Param id path int true "Agent ID" minimum(1)
// @Success 204 "No Content"
// @Failure 400 "Invalid ID"
// @Failure 404 "Agent not found"
// @Failure 500 "Internal server error"
// @Router /agent/{id} [delete]
func (h *AgentHandler) DeleteOneByIdHandler(w http.ResponseWriter, r *http.Request) {
	id, ok := requestID(w, r)
	if !ok {
		return
	}

	if _, err := h.service.GetOneById(id); err != nil {
		writeServiceError(w, err)
		return
	}
	if err := h.service.DeleteOneById(id); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func NewAgentHandler(agentService services.AgentService) *AgentHandler {
	return &AgentHandler{
		service: agentService,
	}
}
