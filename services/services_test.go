package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/gpt-backend/models"
	"github.com/gpt-backend/repositories"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func newServiceTestDB(t *testing.T) *gorm.DB {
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

func TestSimpleServices(t *testing.T) {
	ctx := context.Background()
	db := newServiceTestDB(t)

	agentService := NewAgentService(repositories.NewAgentRepo(db))
	if err := agentService.CreateMany(ctx, []*models.Agent{{Model: gorm.Model{ID: 1}, Name: "agent"}}); err != nil {
		t.Fatalf("create agents: %v", err)
	}
	agents, err := agentService.GetAll(ctx)
	if err != nil || len(agents) != 1 || agents[0].Name != "agent" {
		t.Fatalf("agents = %+v, err = %v", agents, err)
	}

	locationService := NewLocationService(repositories.NewLocationRepo(db))
	if err := locationService.CreateMany(ctx, []*models.Location{{Model: gorm.Model{ID: 2}, Links: []uint{1}}}); err != nil {
		t.Fatalf("create locations: %v", err)
	}
	locations, err := locationService.GetAll(ctx)
	if err != nil || len(locations) != 1 {
		t.Fatalf("locations = %+v, err = %v", locations, err)
	}

	opinionService := NewOpinionService(repositories.NewOpinionRepo(db))
	if err := opinionService.CreateMany(ctx, []*models.Opinion{{Model: gorm.Model{ID: 3}, Topic: "topic"}}); err != nil {
		t.Fatalf("create opinions: %v", err)
	}
	opinions, err := opinionService.GetAll(ctx)
	if err != nil || len(opinions) != 1 {
		t.Fatalf("opinions = %+v, err = %v", opinions, err)
	}

	locationStateService := NewLocationStateService(repositories.NewLocationStateRepo(db))
	if err := locationStateService.CreateMany(ctx, []*models.LocationState{{AgentID: 1, LocationID: 2, Frame: 1}}); err != nil {
		t.Fatalf("create location states: %v", err)
	}
	locationStates, err := locationStateService.GetAll(ctx)
	if err != nil || len(locationStates) != 1 {
		t.Fatalf("location states = %+v, err = %v", locationStates, err)
	}

	opinionStateService := NewOpinionStateService(repositories.NewOpinionStateRepo(db))
	if err := opinionStateService.CreateMany(ctx, []*models.OpinionState{{AgentID: 1, OpinionID: 3, Value: 0.5}}); err != nil {
		t.Fatalf("create opinion states: %v", err)
	}
	opinionStates, err := opinionStateService.GetAll(ctx)
	if err != nil || len(opinionStates) != 1 {
		t.Fatalf("opinion states = %+v, err = %v", opinionStates, err)
	}

	relationStateService := NewRelationStateService(repositories.NewRelationStateRepo(db))
	if err := relationStateService.CreateMany(ctx, []*models.RelationState{{ObserverID: 1, ObserveeID: 1, Judgement: 0.4}}); err != nil {
		t.Fatalf("create relation states: %v", err)
	}
	relationStates, err := relationStateService.GetAll(ctx)
	if err != nil || len(relationStates) != 1 {
		t.Fatalf("relation states = %+v, err = %v", relationStates, err)
	}
}

func TestEventService(t *testing.T) {
	ctx := context.Background()
	db := newServiceTestDB(t)
	service := NewEventService(repositories.NewEventRepo(db))

	if err := service.CreateOne(ctx, &models.Event{Layer: "layer", Status: "first"}); err != nil {
		t.Fatalf("create event: %v", err)
	}
	event, err := service.GetFirstByLayer(ctx, "layer")
	if err != nil || event.Status != "first" {
		t.Fatalf("event = %+v, err = %v", event, err)
	}
	if _, err := service.GetFirstByLayer(ctx, "missing"); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("missing event error = %v, want ErrRecordNotFound", err)
	}

	if err := service.SeedStartupEvents(ctx); err != nil {
		t.Fatalf("seed startup events: %v", err)
	}
	for _, layer := range []string{"engine", "visualizer"} {
		event, err := service.GetFirstByLayer(ctx, layer)
		if err != nil || event.Status != "NOT DONE" {
			t.Fatalf("%s event = %+v, err = %v", layer, event, err)
		}
	}
	if err := service.SeedStartupEvents(ctx); err != nil {
		t.Fatalf("seed startup events again: %v", err)
	}
	var seedCount int64
	if err := db.Model(&models.Event{}).Where("layer IN ?", []string{"engine", "visualizer"}).Count(&seedCount).Error; err != nil {
		t.Fatalf("count startup events: %v", err)
	}
	if seedCount != 2 {
		t.Fatalf("startup event count = %d, want 2", seedCount)
	}
}

func TestProjectService(t *testing.T) {
	ctx := context.Background()
	db := newServiceTestDB(t)
	service := NewProjectService(
		repositories.NewProjectRepo(db),
		repositories.NewOpinionRepo(db),
		repositories.NewLocationRepo(db),
		repositories.NewAgentRepo(db),
		repositories.NewRelationStateRepo(db),
		repositories.NewOpinionStateRepo(db),
		repositories.NewLocationStateRepo(db),
	)

	if _, err := service.GetInit(ctx); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("empty project error = %v, want ErrRecordNotFound", err)
	}
	if _, err := service.GetState(ctx); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("empty state error = %v, want ErrRecordNotFound", err)
	}

	project := &models.Project{Name: "project", Seed: 1, MaxFrames: 2}
	opinions := []*models.Opinion{{Model: gorm.Model{ID: 3}, Topic: "topic"}}
	locations := []*models.Location{{Model: gorm.Model{ID: 4}, Links: []uint{1}}}
	agents := []*models.Agent{{Model: gorm.Model{ID: 5}, Name: "a"}, {Model: gorm.Model{ID: 6}, Name: "b"}}
	relations := []*models.RelationState{{ObserverID: 5, ObserveeID: 6, Frame: 1}}
	opinionStates := []*models.OpinionState{{AgentID: 5, OpinionID: 3, Frame: 1}}
	locationStates := []*models.LocationState{{AgentID: 5, LocationID: 4, Frame: 1}}
	if err := service.CreateInit(ctx, project, opinions, opinionStates, locations, locationStates, agents, relations); err != nil {
		t.Fatalf("create project init: %v", err)
	}

	initData, err := service.GetInit(ctx)
	if err != nil {
		t.Fatalf("get project init: %v", err)
	}
	if initData.Project.Name != "project" || len(initData.Opinions) != 1 || len(initData.OpinionStates) != 1 || len(initData.Locations) != 1 || len(initData.LocationStates) != 1 || len(initData.Agents) != 2 || len(initData.RelationStates) != 1 {
		t.Fatalf("project init = %+v", initData)
	}

	if err := service.CreateState(
		ctx,
		[]*models.RelationState{{ObserverID: 5, ObserveeID: 6, Frame: 2}},
		[]*models.OpinionState{{AgentID: 5, OpinionID: 3, Frame: 2}},
		[]*models.LocationState{{AgentID: 5, LocationID: 4, Frame: 2}},
	); err != nil {
		t.Fatalf("create project state: %v", err)
	}
	state, err := service.GetState(ctx)
	if err != nil {
		t.Fatalf("get project state: %v", err)
	}
	if len(state.Relations) != 2 || len(state.OpinionStates) != 2 || len(state.LocationStates) != 2 {
		t.Fatalf("project state = %+v", state)
	}
}
