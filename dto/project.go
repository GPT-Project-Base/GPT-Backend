package dto

import "github.com/gpt-backend/models"

type ProjectInitGetDTO struct {
	Name           string                `json:"name"`
	Seed           int64                 `json:"seed"`
	MaxFrames      uint                  `json:"max_frames"`
	Opinions       []OpinionGetDTO       `json:"opinions"`
	OpinionStates  []OpinionStateGetDTO  `json:"opinion_states"`
	Locations      []LocationGetDTO      `json:"locations"`
	LocationStates []LocationStateGetDTO `json:"location_states"`
	Agents         []AgentGetDTO         `json:"agents"`
	RelationStates []RelationStateGetDTO `json:"relation_states"`
}

type ProjectInitPostDTO struct {
	Name           string                 `json:"name"`
	Seed           int64                  `json:"seed"`
	MaxFrames      uint                   `json:"max_frames"`
	Opinions       []OpinionPostDTO       `json:"opinions"`
	OpinionStates  []OpinionStatePostDTO  `json:"opinion_states"`
	Locations      []LocationPostDTO      `json:"locations"`
	LocationStates []LocationStatePostDTO `json:"location_states"`
	Agents         []AgentPostDTO         `json:"agents"`
	RelationStates []RelationStatePostDTO `json:"relation_states"`
}

type ProjectStateGetDTO struct {
	RelationStates []RelationStateGetDTO `json:"relation_states"`
	OpinionStates  []OpinionStateGetDTO  `json:"opinion_states"`
	LocationStates []LocationStateGetDTO `json:"location_states"`
}

type ProjectStatePostDTO struct {
	RelationStates []RelationStatePostDTO `json:"relation_states"`
	OpinionStates  []OpinionStatePostDTO  `json:"opinion_states"`
	LocationStates []LocationStatePostDTO `json:"location_states"`
}

func NewProjectInitGetDTO(
	project *models.Project,
	opinions []models.Opinion,
	opinionStates []models.OpinionState,
	locations []models.Location,
	locationStates []models.LocationState,
	agents []models.Agent,
	relationStates []models.RelationState,
) *ProjectInitGetDTO {
	return &ProjectInitGetDTO{
		Name:           project.Name,
		Seed:           project.Seed,
		MaxFrames:      project.MaxFrames,
		Opinions:       NewOpinionGetDTOs(opinions),
		OpinionStates:  NewOpinionStateGetDTOs(opinionStates),
		Locations:      NewLocationGetDTOs(locations),
		LocationStates: NewLocationStateGetDTOs(locationStates),
		Agents:         NewAgentGetDTOs(agents),
		RelationStates: NewRelationStateGetDTOs(relationStates),
	}
}

func (d ProjectInitPostDTO) ToModels() (
	*models.Project,
	[]*models.Opinion,
	[]*models.OpinionState,
	[]*models.Location,
	[]*models.LocationState,
	[]*models.Agent,
	[]*models.RelationState,
) {
	project := &models.Project{
		Name:      d.Name,
		Seed:      d.Seed,
		MaxFrames: d.MaxFrames,
	}
	opinions := make([]*models.Opinion, 0, len(d.Opinions))
	for _, item := range d.Opinions {
		opinions = append(opinions, item.ToModel())
	}
	opinionStates := make([]*models.OpinionState, 0, len(d.OpinionStates))
	for _, item := range d.OpinionStates {
		opinionStates = append(opinionStates, item.ToModel())
	}
	locations := make([]*models.Location, 0, len(d.Locations))
	for _, item := range d.Locations {
		locations = append(locations, item.ToModel())
	}
	locationStates := make([]*models.LocationState, 0, len(d.LocationStates))
	for _, item := range d.LocationStates {
		locationStates = append(locationStates, item.ToModel())
	}
	agents := make([]*models.Agent, 0, len(d.Agents))
	for _, item := range d.Agents {
		agents = append(agents, item.ToModel())
	}
	relationStates := make([]*models.RelationState, 0, len(d.RelationStates))
	for _, item := range d.RelationStates {
		relationStates = append(relationStates, item.ToModel())
	}
	return project, opinions, opinionStates, locations, locationStates, agents, relationStates
}

func NewProjectStateGetDTO(
	relations []models.RelationState,
	opinionStates []models.OpinionState,
	locationStates []models.LocationState,
) *ProjectStateGetDTO {
	return &ProjectStateGetDTO{
		RelationStates: NewRelationStateGetDTOs(relations),
		OpinionStates:  NewOpinionStateGetDTOs(opinionStates),
		LocationStates: NewLocationStateGetDTOs(locationStates),
	}
}

func (d ProjectStatePostDTO) ToModels() (
	[]*models.RelationState,
	[]*models.OpinionState,
	[]*models.LocationState,
) {
	relations := make([]*models.RelationState, 0, len(d.RelationStates))
	for _, item := range d.RelationStates {
		relations = append(relations, item.ToModel())
	}
	opinionStates := make([]*models.OpinionState, 0, len(d.OpinionStates))
	for _, item := range d.OpinionStates {
		opinionStates = append(opinionStates, item.ToModel())
	}
	locationStates := make([]*models.LocationState, 0, len(d.LocationStates))
	for _, item := range d.LocationStates {
		locationStates = append(locationStates, item.ToModel())
	}
	return relations, opinionStates, locationStates
}
