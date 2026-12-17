package repositories

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/gpt-backend/models"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	dsn := fmt.Sprintf("file:%s?mode=memory&cache=shared", strings.ReplaceAll(t.Name(), "/", "_"))
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	if err := db.AutoMigrate(
		&models.Project{},
		&models.Agent{},
		&models.Location{},
		&models.Opinion{},
		&models.LocationState{},
		&models.OpinionState{},
		&models.RelationState{},
		&models.Event{},
	); err != nil {
		t.Fatalf("migrate test database: %v", err)
	}
	return db
}

func TestSimpleRepositoriesInsertAndList(t *testing.T) {
	ctx := context.Background()
	db := newTestDB(t)

	agentRepo := NewAgentRepo(db)
	agents := []*models.Agent{
		{Model: gorm.Model{ID: 10}, Name: "one", Susceptibility: 0.2, Willingness: 0.3},
		{Model: gorm.Model{ID: 20}, Name: "two", Susceptibility: 0.4, Willingness: 0.5},
	}
	if err := agentRepo.InsertMany(ctx, agents); err != nil {
		t.Fatalf("insert agents: %v", err)
	}
	gotAgents, err := agentRepo.GetAll(ctx)
	if err != nil {
		t.Fatalf("get agents: %v", err)
	}
	if len(gotAgents) != 2 || gotAgents[0].ID != 10 || gotAgents[1].ID != 20 {
		t.Fatalf("agents = %+v", gotAgents)
	}

	locationRepo := NewLocationRepo(db)
	locations := []*models.Location{
		{Model: gorm.Model{ID: 30}, Links: []uint{1, 2}},
		{Model: gorm.Model{ID: 40}, Links: []uint{}},
	}
	if err := locationRepo.InsertMany(ctx, locations); err != nil {
		t.Fatalf("insert locations: %v", err)
	}
	gotLocations, err := locationRepo.GetAll(ctx)
	if err != nil {
		t.Fatalf("get locations: %v", err)
	}
	if len(gotLocations) != 2 || !reflect.DeepEqual(gotLocations[0].Links, []uint{1, 2}) {
		t.Fatalf("locations = %+v", gotLocations)
	}

	opinionRepo := NewOpinionRepo(db)
	opinions := []*models.Opinion{{Model: gorm.Model{ID: 50}, Topic: "topic"}}
	if err := opinionRepo.InsertMany(ctx, opinions); err != nil {
		t.Fatalf("insert opinions: %v", err)
	}
	gotOpinions, err := opinionRepo.GetAll(ctx)
	if err != nil {
		t.Fatalf("get opinions: %v", err)
	}
	if len(gotOpinions) != 1 || gotOpinions[0].Topic != "topic" {
		t.Fatalf("opinions = %+v", gotOpinions)
	}
}

func TestStateRepositories(t *testing.T) {
	ctx := context.Background()
	db := newTestDB(t)

	if err := NewAgentRepo(db).InsertMany(ctx, []*models.Agent{
		{Model: gorm.Model{ID: 1}, Name: "a"},
		{Model: gorm.Model{ID: 2}, Name: "b"},
	}); err != nil {
		t.Fatalf("insert agents: %v", err)
	}
	if err := NewLocationRepo(db).InsertMany(ctx, []*models.Location{{Model: gorm.Model{ID: 3}, Links: []uint{1}}}); err != nil {
		t.Fatalf("insert locations: %v", err)
	}
	if err := NewOpinionRepo(db).InsertMany(ctx, []*models.Opinion{{Model: gorm.Model{ID: 4}, Topic: "t"}}); err != nil {
		t.Fatalf("insert opinions: %v", err)
	}

	locationStates := []*models.LocationState{{AgentID: 1, LocationID: 3, Frame: 1}}
	if err := NewLocationStateRepo(db).InsertMany(ctx, locationStates); err != nil {
		t.Fatalf("insert location states: %v", err)
	}
	gotLocationStates, err := NewLocationStateRepo(db).GetAll(ctx)
	if err != nil || len(gotLocationStates) != 1 || gotLocationStates[0].AgentID != 1 || gotLocationStates[0].LocationID != 3 {
		t.Fatalf("location states = %+v, err = %v", gotLocationStates, err)
	}

	opinionStates := []*models.OpinionState{{AgentID: 1, OpinionID: 4, Value: 0.5, Confidence: 0.7, Frame: 2}}
	if err := NewOpinionStateRepo(db).InsertMany(ctx, opinionStates); err != nil {
		t.Fatalf("insert opinion states: %v", err)
	}
	gotOpinionStates, err := NewOpinionStateRepo(db).GetAll(ctx)
	if err != nil || len(gotOpinionStates) != 1 || gotOpinionStates[0].OpinionID != 4 || gotOpinionStates[0].Value != 0.5 {
		t.Fatalf("opinion states = %+v, err = %v", gotOpinionStates, err)
	}

	relationStates := []*models.RelationState{{ObserverID: 1, ObserveeID: 2, Frame: 3, Familiarity: 0.4, Judgement: 0.8}}
	if err := NewRelationStateRepo(db).InsertMany(ctx, relationStates); err != nil {
		t.Fatalf("insert relation states: %v", err)
	}
	gotRelationStates, err := NewRelationStateRepo(db).GetAll(ctx)
	if err != nil || len(gotRelationStates) != 1 || gotRelationStates[0].ObserverID != 1 || gotRelationStates[0].ObserveeID != 2 || gotRelationStates[0].Judgement != 0.8 {
		t.Fatalf("relation states = %+v, err = %v", gotRelationStates, err)
	}
}

func TestEventRepo(t *testing.T) {
	ctx := context.Background()
	db := newTestDB(t)
	repo := NewEventRepo(db)

	first := &models.Event{Layer: "layer", Status: "first"}
	second := &models.Event{Layer: "layer", Status: "second"}
	if err := repo.InsertOne(ctx, first); err != nil {
		t.Fatalf("insert first event: %v", err)
	}
	if err := repo.InsertOne(ctx, second); err != nil {
		t.Fatalf("insert second event: %v", err)
	}

	got, err := repo.GetLatestByLayer(ctx, "layer")
	if err != nil {
		t.Fatalf("get event: %v", err)
	}
	if got.ID != second.ID || got.Status != "second" {
		t.Fatalf("event = %+v, want latest event", got)
	}
	if _, err := repo.GetLatestByLayer(ctx, "missing"); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("missing event error = %v, want ErrRecordNotFound", err)
	}
}

func TestProjectRepo(t *testing.T) {
	ctx := context.Background()
	db := newTestDB(t)
	repo := NewProjectRepo(db)

	project := &models.Project{Name: "project", Seed: 7, MaxFrames: 8}
	opinions := []*models.Opinion{{Model: gorm.Model{ID: 1}, Topic: "topic"}}
	locations := []*models.Location{{Model: gorm.Model{ID: 2}, Links: []uint{3}}}
	agents := []*models.Agent{{Model: gorm.Model{ID: 4}, Name: "observer"}, {Model: gorm.Model{ID: 5}, Name: "observee"}}
	relations := []*models.RelationState{{ObserverID: 4, ObserveeID: 5, Frame: 1, Familiarity: 0.2, Judgement: 0.3}}
	initOpinionStates := []*models.OpinionState{{AgentID: 4, OpinionID: 1, Value: 0.5, Confidence: 0.6, Frame: 1}}
	initLocationStates := []*models.LocationState{{AgentID: 4, LocationID: 2, Frame: 1}}
	if err := repo.InsertInit(ctx, project, opinions, initOpinionStates, locations, initLocationStates, agents, relations); err != nil {
		t.Fatalf("insert project init: %v", err)
	}

	gotProject, err := repo.GetFirst(ctx)
	if err != nil {
		t.Fatalf("get project: %v", err)
	}
	if gotProject.Name != "project" || gotProject.Seed != 7 || gotProject.MaxFrames != 8 {
		t.Fatalf("project = %+v", gotProject)
	}

	relationStates := []*models.RelationState{{ObserverID: 4, ObserveeID: 5, Frame: 2}}
	stateOpinionStates := []*models.OpinionState{{AgentID: 4, OpinionID: 1, Value: 0.9, Confidence: 0.8, Frame: 2}}
	locationStates := []*models.LocationState{{AgentID: 4, LocationID: 2, Frame: 2}}
	if err := repo.InsertState(ctx, relationStates, stateOpinionStates, locationStates); err != nil {
		t.Fatalf("insert project state: %v", err)
	}
	if got, err := NewRelationStateRepo(db).GetAll(ctx); err != nil || len(got) != 2 {
		t.Fatalf("relation states = %+v, err = %v", got, err)
	}
	if got, err := NewOpinionStateRepo(db).GetAll(ctx); err != nil || len(got) != 2 {
		t.Fatalf("opinion states = %+v, err = %v", got, err)
	}
	if got, err := NewLocationStateRepo(db).GetAll(ctx); err != nil || len(got) != 2 {
		t.Fatalf("location states = %+v, err = %v", got, err)
	}
}

func TestProjectRepoRollsBackOnInsertFailure(t *testing.T) {
	ctx := context.Background()
	db := newTestDB(t)
	repo := NewProjectRepo(db)

	project := &models.Project{Name: "rolled-back"}
	agents := []*models.Agent{
		{Model: gorm.Model{ID: 99}, Name: "duplicate"},
		{Model: gorm.Model{ID: 99}, Name: "duplicate"},
	}
	if err := repo.InsertInit(ctx, project, nil, nil, nil, nil, agents, nil); err == nil {
		t.Fatal("insert project init succeeded, want duplicate key error")
	}
	if _, err := repo.GetFirst(ctx); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("project after rollback error = %v, want ErrRecordNotFound", err)
	}
	gotAgents, err := NewAgentRepo(db).GetAll(ctx)
	if err != nil {
		t.Fatalf("get agents after rollback: %v", err)
	}
	if len(gotAgents) != 0 {
		t.Fatalf("agents after rollback = %+v, want none", gotAgents)
	}
}
