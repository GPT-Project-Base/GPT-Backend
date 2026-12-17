package handlers

import (
	"net/http"

	"github.com/gpt-backend/dto"
	"github.com/gpt-backend/services"
)

type ProjectHandler struct {
	service *services.ProjectService
}

func NewProjectHandler(service *services.ProjectService) *ProjectHandler {
	return &ProjectHandler{service: service}
}

// CreateProjectHandler godoc
// @Summary Create a project with initial data
// @Tags projects
// @Accept json
// @Param request body dto.ProjectInitPostDTO true "Project and initial data"
// @Success 201 "Created"
// @Failure 400 "Malformed JSON or insert failure"
// @Router /project [post]
func (h *ProjectHandler) CreateProjectHandler(w http.ResponseWriter, r *http.Request) {
	var request dto.ProjectInitPostDTO
	if !decodeJSON(w, r, &request) {
		return
	}

	project, opinions, opinionStates, locations, locationStates, agents, relationStates := request.ToModels()
	if err := h.service.CreateInit(r.Context(), project, opinions, opinionStates, locations, locationStates, agents, relationStates); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

// GetProjectHandler godoc
// @Summary Get the first project with initial data
// @Tags projects
// @Produce json
// @Success 200 {object} dto.ProjectInitGetDTO
// @Failure 404 "Project not found"
// @Failure 500 "Internal server error"
// @Router /project [get]
func (h *ProjectHandler) GetProjectHandler(w http.ResponseWriter, r *http.Request) {
	initData, err := h.service.GetInit(r.Context())
	if err != nil {
		writeServiceError(w, err)
		return
	}
	dtoValue := dto.NewProjectInitGetDTO(
		initData.Project,
		initData.Opinions,
		initData.OpinionStates,
		initData.Locations,
		initData.LocationStates,
		initData.Agents,
		initData.RelationStates,
	)
	writeJSON(w, http.StatusOK, dtoValue)
}

// CreateProjectStateHandler godoc
// @Summary Create project state data
// @Tags projects
// @Accept json
// @Param request body dto.ProjectStatePostDTO true "State data"
// @Success 201 "Created"
// @Failure 400 "Malformed JSON or insert failure"
// @Router /project/state [post]
func (h *ProjectHandler) CreateProjectStateHandler(w http.ResponseWriter, r *http.Request) {
	var request dto.ProjectStatePostDTO
	if !decodeJSON(w, r, &request) {
		return
	}

	relations, opinionStates, locationStates := request.ToModels()
	if err := h.service.CreateState(r.Context(), relations, opinionStates, locationStates); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

// GetProjectStateHandler godoc
// @Summary Get project state data
// @Tags projects
// @Produce json
// @Success 200 {object} dto.ProjectStateGetDTO
// @Failure 404 "State not found"
// @Failure 500 "Internal server error"
// @Router /project/state [get]
func (h *ProjectHandler) GetProjectStateHandler(w http.ResponseWriter, r *http.Request) {
	state, err := h.service.GetState(r.Context())
	if err != nil {
		writeServiceError(w, err)
		return
	}
	dtoValue := dto.NewProjectStateGetDTO(
		state.Relations,
		state.OpinionStates,
		state.LocationStates,
	)
	writeJSON(w, http.StatusOK, dtoValue)
}
