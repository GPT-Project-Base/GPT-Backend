package handlers

import (
	"net/http"

	"github.com/gpt-backend/dto"
	"github.com/gpt-backend/services"
)

type AgentHandler struct {
	service services.AgentService
}

func (h *AgentHandler) createHandler(w http.ResponseWriter, r *http.Request) {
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

func (h *AgentHandler) getOneByIdHandler(w http.ResponseWriter, r *http.Request) {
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

func (h *AgentHandler) updateHandler(w http.ResponseWriter, r *http.Request) {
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

func (h *AgentHandler) deleteOneByIdHandler(w http.ResponseWriter, r *http.Request) {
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
