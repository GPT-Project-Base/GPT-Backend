package routes

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/gpt-backend/handlers"
	"github.com/gpt-backend/models"
	"github.com/gpt-backend/repositories"
	"github.com/gpt-backend/services"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func newRouteTestMux(t *testing.T) *http.ServeMux {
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

	mux := http.NewServeMux()
	projectRepo := repositories.NewProjectRepo(db)
	agentRepo := repositories.NewAgentRepo(db)
	locationRepo := repositories.NewLocationRepo(db)
	opinionRepo := repositories.NewOpinionRepo(db)
	locationStateRepo := repositories.NewLocationStateRepo(db)
	opinionStateRepo := repositories.NewOpinionStateRepo(db)
	relationStateRepo := repositories.NewRelationStateRepo(db)
	eventRepo := repositories.NewEventRepo(db)

	RegisterProjectMux(mux, handlers.NewProjectHandler(services.NewProjectService(
		projectRepo, opinionRepo, locationRepo, agentRepo, relationStateRepo, opinionStateRepo, locationStateRepo,
	)))
	RegisterAgentMux(mux, handlers.NewAgentHandler(services.NewAgentService(agentRepo)))
	RegisterLocationMux(mux, handlers.NewLocationHandler(services.NewLocationService(locationRepo)))
	RegisterLocationStateMux(mux, handlers.NewLocationStateHandler(services.NewLocationStateService(locationStateRepo)))
	RegisterOpinionMux(mux, handlers.NewOpinionHandler(services.NewOpinionService(opinionRepo)))
	RegisterOpinionStateMux(mux, handlers.NewOpinionStateHandler(services.NewOpinionStateService(opinionStateRepo)))
	RegisterRelationStateMux(mux, handlers.NewRelationStateHandler(services.NewRelationStateService(relationStateRepo)))
	RegisterEventMux(mux, handlers.NewEventHandler(services.NewEventService(eventRepo)))
	return mux
}

func performRouteRequest(mux *http.ServeMux, method, path, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	return response
}

func assertRouteStatus(t *testing.T, response *httptest.ResponseRecorder, status int) {
	t.Helper()
	if response.Code != status {
		t.Fatalf("status = %d, want %d; body = %q", response.Code, status, response.Body.String())
	}
}

func assertRouteJSON(t *testing.T, response *httptest.ResponseRecorder, expected string) {
	t.Helper()
	assertRouteStatus(t, response, http.StatusOK)
	if contentType := response.Header().Get("Content-Type"); contentType != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json", contentType)
	}
	var got any
	if err := json.Unmarshal(response.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response JSON: %v", err)
	}
	var want any
	if err := json.Unmarshal([]byte(expected), &want); err != nil {
		t.Fatalf("decode expected JSON: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("JSON response = %s, want %s", response.Body.String(), expected)
	}
}

func TestRoutes(t *testing.T) {
	mux := newRouteTestMux(t)

	// Empty collection endpoints.
	for _, path := range []string{"/agent", "/location", "/location/state", "/opinion", "/opinion/state", "/relation"} {
		assertRouteJSON(t, performRouteRequest(mux, http.MethodGet, path, ""), `[]`)
	}
	assertRouteStatus(t, performRouteRequest(mux, http.MethodGet, "/project", ""), http.StatusNotFound)
	assertRouteStatus(t, performRouteRequest(mux, http.MethodGet, "/project/state", ""), http.StatusNotFound)
	assertRouteStatus(t, performRouteRequest(mux, http.MethodGet, "/event/missing", ""), http.StatusNotFound)

	// Project and state routes.
	projectBody := `{"name":"project","seed":1,"max_frames":2,"agents":[{"agent_id":3,"name":"observer"},{"agent_id":4,"name":"observee"}],"opinions":[{"opinion_id":1,"topic":"topic"}],"opinion_states":[{"agent_id":3,"opinion_id":1,"value":0.5,"confidence":0.6,"frame":1}],"locations":[{"location_id":2,"links":[]}],"location_states":[{"agent_id":3,"location_id":2,"frame":1}],"relation_states":[{"observer_id":3,"observee_id":4,"frame":1}]}`
	assertRouteStatus(t, performRouteRequest(mux, http.MethodPost, "/project", projectBody), http.StatusCreated)
	assertRouteJSON(t, performRouteRequest(mux, http.MethodGet, "/project", ""), `{"name":"project","seed":1,"max_frames":2,"agents":[{"id":3,"name":"observer","susceptibility":0,"willingness":0},{"id":4,"name":"observee","susceptibility":0,"willingness":0}],"opinions":[{"id":1,"topic":"topic"}],"opinion_states":[{"id":1,"agent_id":3,"opinion_id":1,"value":0.5,"confidence":0.6,"frame":1}],"locations":[{"id":2,"links":[]}],"location_states":[{"id":1,"agent_id":3,"location_id":2,"frame":1}],"relation_states":[{"id":1,"observer_id":3,"observee_id":4,"frame":1,"familiarity":0,"judgement":0}]}`)
	stateBody := `{"relation_states":[],"opinion_states":[{"agent_id":3,"opinion_id":1,"value":0.5,"confidence":0.6,"frame":1}],"location_states":[{"agent_id":3,"location_id":2,"frame":1}]}`
	assertRouteStatus(t, performRouteRequest(mux, http.MethodPost, "/project/state", stateBody), http.StatusCreated)
	assertRouteJSON(t, performRouteRequest(mux, http.MethodGet, "/project/state", ""), `{"relation_states":[{"id":1,"observer_id":3,"observee_id":4,"frame":1,"familiarity":0,"judgement":0}],"opinion_states":[{"id":1,"agent_id":3,"opinion_id":1,"value":0.5,"confidence":0.6,"frame":1},{"id":2,"agent_id":3,"opinion_id":1,"value":0.5,"confidence":0.6,"frame":1}],"location_states":[{"id":1,"agent_id":3,"location_id":2,"frame":1},{"id":2,"agent_id":3,"location_id":2,"frame":1}]}`)

	// Event routes.
	assertRouteStatus(t, performRouteRequest(mux, http.MethodGet, "/event/missing", ""), http.StatusNotFound)
	assertRouteStatus(t, performRouteRequest(mux, http.MethodPost, "/event", `{"layer":"layer","status":"ready"}`), http.StatusCreated)
	assertRouteStatus(t, performRouteRequest(mux, http.MethodPost, "/event", `{"layer":"layer","status":"DONE"}`), http.StatusCreated)
	assertRouteJSON(t, performRouteRequest(mux, http.MethodGet, "/event/layer", ""), `{"id":2,"layer":"layer","status":"DONE"}`)
	assertRouteStatus(t, performRouteRequest(mux, http.MethodPatch, "/event", `{"layer":"layer","status":"ready"}`), http.StatusMethodNotAllowed)

	assertRouteStatus(t, performRouteRequest(mux, http.MethodPost, "/agent", `[{"agent_id":5,"name":"extra"}]`), http.StatusCreated)
	assertRouteJSON(t, performRouteRequest(mux, http.MethodGet, "/agent", ""), `[{"id":3,"name":"observer","susceptibility":0,"willingness":0},{"id":4,"name":"observee","susceptibility":0,"willingness":0},{"id":5,"name":"extra","susceptibility":0,"willingness":0}]`)

	assertRouteStatus(t, performRouteRequest(mux, http.MethodPut, "/agent", ""), http.StatusMethodNotAllowed)
}
