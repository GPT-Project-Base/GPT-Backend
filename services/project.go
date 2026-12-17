package services

import (
	"context"

	"github.com/gpt-backend/models"
	"github.com/gpt-backend/repositories"
	"gorm.io/gorm"
)

type ProjectInit struct {
	Project        *models.Project
	Opinions       []models.Opinion
	OpinionStates  []models.OpinionState
	Locations      []models.Location
	LocationStates []models.LocationState
	Agents         []models.Agent
	RelationStates []models.RelationState
}

type ProjectState struct {
	Relations      []models.RelationState
	OpinionStates  []models.OpinionState
	LocationStates []models.LocationState
}

type ProjectService struct {
	projectRepo       *repositories.ProjectRepo
	opinionRepo       *repositories.OpinionRepo
	locationRepo      *repositories.LocationRepo
	agentRepo         *repositories.AgentRepo
	relationStateRepo *repositories.RelationStateRepo
	opinionStateRepo  *repositories.OpinionStateRepo
	locationStateRepo *repositories.LocationStateRepo
}

func NewProjectService(
	projectRepo *repositories.ProjectRepo,
	opinionRepo *repositories.OpinionRepo,
	locationRepo *repositories.LocationRepo,
	agentRepo *repositories.AgentRepo,
	relationStateRepo *repositories.RelationStateRepo,
	opinionStateRepo *repositories.OpinionStateRepo,
	locationStateRepo *repositories.LocationStateRepo,
) *ProjectService {
	return &ProjectService{
		projectRepo:       projectRepo,
		opinionRepo:       opinionRepo,
		locationRepo:      locationRepo,
		agentRepo:         agentRepo,
		relationStateRepo: relationStateRepo,
		opinionStateRepo:  opinionStateRepo,
		locationStateRepo: locationStateRepo,
	}
}

func (s *ProjectService) CreateInit(
	ctx context.Context,
	project *models.Project,
	opinions []*models.Opinion,
	opinionStates []*models.OpinionState,
	locations []*models.Location,
	locationStates []*models.LocationState,
	agents []*models.Agent,
	relationStates []*models.RelationState,
) error {
	return s.projectRepo.InsertInit(ctx, project, opinions, opinionStates, locations, locationStates, agents, relationStates)
}

func (s *ProjectService) CreateState(
	ctx context.Context,
	relations []*models.RelationState,
	opinionStates []*models.OpinionState,
	locationStates []*models.LocationState,
) error {
	return s.projectRepo.InsertState(ctx, relations, opinionStates, locationStates)
}

func (s *ProjectService) GetInit(ctx context.Context) (*ProjectInit, error) {
	project, err := s.projectRepo.GetFirst(ctx)
	if err != nil {
		return nil, err
	}
	opinions, err := s.opinionRepo.GetAll(ctx)
	if err != nil {
		return nil, err
	}
	opinionStates, err := s.opinionStateRepo.GetAll(ctx)
	if err != nil {
		return nil, err
	}
	locations, err := s.locationRepo.GetAll(ctx)
	if err != nil {
		return nil, err
	}
	locationStates, err := s.locationStateRepo.GetAll(ctx)
	if err != nil {
		return nil, err
	}
	agents, err := s.agentRepo.GetAll(ctx)
	if err != nil {
		return nil, err
	}
	relationStates, err := s.relationStateRepo.GetAll(ctx)
	if err != nil {
		return nil, err
	}
	return &ProjectInit{
		Project:        project,
		Opinions:       opinions,
		OpinionStates:  opinionStates,
		Locations:      locations,
		LocationStates: locationStates,
		Agents:         agents,
		RelationStates: relationStates,
	}, nil
}

func (s *ProjectService) GetState(ctx context.Context) (*ProjectState, error) {
	relations, err := s.relationStateRepo.GetAll(ctx)
	if err != nil {
		return nil, err
	}
	opinionStates, err := s.opinionStateRepo.GetAll(ctx)
	if err != nil {
		return nil, err
	}
	locationStates, err := s.locationStateRepo.GetAll(ctx)
	if err != nil {
		return nil, err
	}
	if len(relations) == 0 && len(opinionStates) == 0 && len(locationStates) == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &ProjectState{
		Relations:      relations,
		OpinionStates:  opinionStates,
		LocationStates: locationStates,
	}, nil
}
