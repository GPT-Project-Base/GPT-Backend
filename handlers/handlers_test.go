package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/gpt-backend/models"
	"github.com/gpt-backend/repositories"
	"github.com/gpt-backend/services"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func newHandlerTestDB(t *testing.T) *gorm.DB {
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

func performHandlerRequest(handler http.HandlerFunc, method, body string, pathValues map[string]string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, "/", strings.NewReader(body))
	for key, value := range pathValues {
		request.SetPathValue(key, value)
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

func assertHandlerEmpty(t *testing.T, response *httptest.ResponseRecorder, status int) {
	t.Helper()
	if response.Code != status {
		t.Fatalf("status = %d, want %d; body = %q", response.Code, status, response.Body.String())
	}
	if response.Body.Len() != 0 {
		t.Fatalf("body = %q, want empty", response.Body.String())
	}
}

func assertHandlerJSON(t *testing.T, response *httptest.ResponseRecorder, expected string) {
	t.Helper()
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body = %q", response.Code, http.StatusOK, response.Body.String())
	}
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

func TestCollectionHandlers(t *testing.T) {
	tests := []struct {
		name        string
		newHandlers func(*gorm.DB) (http.HandlerFunc, http.HandlerFunc)
		postBody    string
		duplicate   string
		expected    string
	}{
		{
			name: "agent",
			newHandlers: func(db *gorm.DB) (http.HandlerFunc, http.HandlerFunc) {
				h := NewAgentHandler(services.NewAgentService(repositories.NewAgentRepo(db)))
				return h.CreateHandler, h.GetAllHandler
			},
			postBody:  `[{"agent_id":10,"name":"n","susceptibility":0.5,"willingness":0.25}]`,
			duplicate: `[{"agent_id":10,"name":"dup"}]`,
			expected:  `[{"id":10,"name":"n","susceptibility":0.5,"willingness":0.25}]`,
		},
		{
			name: "location",
			newHandlers: func(db *gorm.DB) (http.HandlerFunc, http.HandlerFunc) {
				h := NewLocationHandler(services.NewLocationService(repositories.NewLocationRepo(db)))
				return h.CreateHandler, h.GetAllHandler
			},
			postBody:  `[{"location_id":11,"links":[1,2]}]`,
			duplicate: `[{"location_id":11,"links":[]}]`,
			expected:  `[{"id":11,"links":[1,2]}]`,
		},
		{
			name: "opinion",
			newHandlers: func(db *gorm.DB) (http.HandlerFunc, http.HandlerFunc) {
				h := NewOpinionHandler(services.NewOpinionService(repositories.NewOpinionRepo(db)))
				return h.CreateHandler, h.GetAllHandler
			},
			postBody:  `[{"opinion_id":12,"topic":"topic"}]`,
			duplicate: `[{"opinion_id":12,"topic":"dup"}]`,
			expected:  `[{"id":12,"topic":"topic"}]`,
		},
		{
			name: "location state",
			newHandlers: func(db *gorm.DB) (http.HandlerFunc, http.HandlerFunc) {
				h := NewLocationStateHandler(services.NewLocationStateService(repositories.NewLocationStateRepo(db)))
				return h.CreateHandler, h.GetAllHandler
			},
			postBody:  `[{"agent_id":1,"location_id":2,"frame":3}]`,
			duplicate: `[{"agent_id":1,"location_id":2,"frame":4}]`,
			expected:  `[{"id":1,"agent_id":1,"location_id":2,"frame":3}]`,
		},
		{
			name: "opinion state",
			newHandlers: func(db *gorm.DB) (http.HandlerFunc, http.HandlerFunc) {
				h := NewOpinionStateHandler(services.NewOpinionStateService(repositories.NewOpinionStateRepo(db)))
				return h.CreateHandler, h.GetAllHandler
			},
			postBody:  `[{"agent_id":1,"opinion_id":2,"value":0.5,"confidence":0.75,"frame":3}]`,
			duplicate: `[{"agent_id":1,"opinion_id":2}]`,
			expected:  `[{"id":1,"agent_id":1,"opinion_id":2,"value":0.5,"confidence":0.75,"frame":3}]`,
		},
		{
			name: "relation state",
			newHandlers: func(db *gorm.DB) (http.HandlerFunc, http.HandlerFunc) {
				h := NewRelationStateHandler(services.NewRelationStateService(repositories.NewRelationStateRepo(db)))
				return h.CreateHandler, h.GetAllHandler
			},
			postBody:  `[{"observer_id":1,"observee_id":2,"frame":3,"familiarity":0.5,"judgement":0.75}]`,
			duplicate: `[{"observer_id":1,"observee_id":2}]`,
			expected:  `[{"id":1,"observer_id":1,"observee_id":2,"frame":3,"familiarity":0.5,"judgement":0.75}]`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			db := newHandlerTestDB(t)
			create, getAll := test.newHandlers(db)

			assertHandlerJSON(t, performHandlerRequest(getAll, http.MethodGet, "", nil), `[]`)
			assertHandlerEmpty(t, performHandlerRequest(create, http.MethodPost, "{", nil), http.StatusBadRequest)
			assertHandlerEmpty(t, performHandlerRequest(create, http.MethodPost, test.postBody+`{}`, nil), http.StatusBadRequest)
			assertHandlerEmpty(t, performHandlerRequest(create, http.MethodPost, test.postBody, nil), http.StatusCreated)
			assertHandlerJSON(t, performHandlerRequest(getAll, http.MethodGet, "", nil), test.expected)

			if strings.Contains(test.name, "state") {
				assertHandlerEmpty(t, performHandlerRequest(create, http.MethodPost, test.duplicate, nil), http.StatusCreated)
			} else {
				assertHandlerEmpty(t, performHandlerRequest(create, http.MethodPost, test.duplicate, nil), http.StatusBadRequest)
			}
		})
	}
}

func TestEventHandlers(t *testing.T) {
	db := newHandlerTestDB(t)
	h := NewEventHandler(services.NewEventService(repositories.NewEventRepo(db)))

	assertHandlerEmpty(t, performHandlerRequest(h.CreateHandler, http.MethodPatch, "{", nil), http.StatusBadRequest)
	assertHandlerEmpty(t, performHandlerRequest(h.CreateHandler, http.MethodPatch, `{"layer":"layer","status":"first"}`, nil), http.StatusCreated)
	assertHandlerEmpty(t, performHandlerRequest(h.CreateHandler, http.MethodPatch, `{"layer":"layer","status":"second"}`, nil), http.StatusCreated)
	assertHandlerJSON(t, performHandlerRequest(h.GetByLayerHandler, http.MethodGet, "", map[string]string{"layername": "layer"}), `{"id":1,"layer":"layer","status":"first"}`)
	assertHandlerEmpty(t, performHandlerRequest(h.GetByLayerHandler, http.MethodGet, "", map[string]string{"layername": "missing"}), http.StatusNotFound)
	assertHandlerEmpty(t, performHandlerRequest(h.GetByLayerHandler, http.MethodGet, "", map[string]string{"layername": ""}), http.StatusBadRequest)
}

func TestProjectHandlers(t *testing.T) {
	db := newHandlerTestDB(t)
	h := NewProjectHandler(services.NewProjectService(
		repositories.NewProjectRepo(db),
		repositories.NewOpinionRepo(db),
		repositories.NewLocationRepo(db),
		repositories.NewAgentRepo(db),
		repositories.NewRelationStateRepo(db),
		repositories.NewOpinionStateRepo(db),
		repositories.NewLocationStateRepo(db),
	))

	assertHandlerEmpty(t, performHandlerRequest(h.GetProjectHandler, http.MethodGet, "", nil), http.StatusNotFound)
	assertHandlerEmpty(t, performHandlerRequest(h.GetProjectStateHandler, http.MethodGet, "", nil), http.StatusNotFound)
	assertHandlerEmpty(t, performHandlerRequest(h.CreateProjectHandler, http.MethodPost, "{", nil), http.StatusBadRequest)
	assertHandlerEmpty(t, performHandlerRequest(h.CreateProjectStateHandler, http.MethodPost, "{", nil), http.StatusBadRequest)

	projectBody := `{"name":"project","seed":7,"max_frames":8,"opinions":[{"opinion_id":1,"topic":"topic"}],"opinion_states":[{"agent_id":4,"opinion_id":1,"value":0.5,"confidence":0.6,"frame":1}],"locations":[{"location_id":2,"links":[3]}],"location_states":[{"agent_id":4,"location_id":2,"frame":1}],"agents":[{"agent_id":4,"name":"observer","susceptibility":0.1,"willingness":0.2},{"agent_id":5,"name":"observee"}],"relation_states":[{"observer_id":4,"observee_id":5,"frame":1,"familiarity":0.3,"judgement":0.4}]}`
	assertHandlerEmpty(t, performHandlerRequest(h.CreateProjectHandler, http.MethodPost, projectBody, nil), http.StatusCreated)
	assertHandlerJSON(t, performHandlerRequest(h.GetProjectHandler, http.MethodGet, "", nil), `{"name":"project","seed":7,"max_frames":8,"opinions":[{"id":1,"topic":"topic"}],"opinion_states":[{"id":1,"agent_id":4,"opinion_id":1,"value":0.5,"confidence":0.6,"frame":1}],"locations":[{"id":2,"links":[3]}],"location_states":[{"id":1,"agent_id":4,"location_id":2,"frame":1}],"agents":[{"id":4,"name":"observer","susceptibility":0.1,"willingness":0.2},{"id":5,"name":"observee","susceptibility":0,"willingness":0}],"relation_states":[{"id":1,"observer_id":4,"observee_id":5,"frame":1,"familiarity":0.3,"judgement":0.4}]}`)

	// The relation state created with the project is already visible in state data.
	assertHandlerJSON(t, performHandlerRequest(h.GetProjectStateHandler, http.MethodGet, "", nil), `{"relation_states":[{"id":1,"observer_id":4,"observee_id":5,"frame":1,"familiarity":0.3,"judgement":0.4}],"opinion_states":[{"id":1,"agent_id":4,"opinion_id":1,"value":0.5,"confidence":0.6,"frame":1}],"location_states":[{"id":1,"agent_id":4,"location_id":2,"frame":1}]}`)
	stateBody := `{"relation_states":[{"observer_id":4,"observee_id":5,"frame":2}],"opinion_states":[{"agent_id":4,"opinion_id":1,"value":0.5,"confidence":0.6,"frame":2}],"location_states":[{"agent_id":4,"location_id":2,"frame":2}]}`
	assertHandlerEmpty(t, performHandlerRequest(h.CreateProjectStateHandler, http.MethodPost, stateBody, nil), http.StatusCreated)
	assertHandlerJSON(t, performHandlerRequest(h.GetProjectStateHandler, http.MethodGet, "", nil), `{"relation_states":[{"id":1,"observer_id":4,"observee_id":5,"frame":1,"familiarity":0.3,"judgement":0.4},{"id":2,"observer_id":4,"observee_id":5,"frame":2,"familiarity":0,"judgement":0}],"opinion_states":[{"id":1,"agent_id":4,"opinion_id":1,"value":0.5,"confidence":0.6,"frame":1},{"id":2,"agent_id":4,"opinion_id":1,"value":0.5,"confidence":0.6,"frame":2}],"location_states":[{"id":1,"agent_id":4,"location_id":2,"frame":1},{"id":2,"agent_id":4,"location_id":2,"frame":2}]}`)

	badBody := `{"name":"bad","agents":[{"agent_id":9,"name":"dup"},{"agent_id":9,"name":"dup"}]}`
	assertHandlerEmpty(t, performHandlerRequest(h.CreateProjectHandler, http.MethodPost, badBody, nil), http.StatusBadRequest)
	// The original project is still the first project; the failed insert was rolled back.
	assertHandlerJSON(t, performHandlerRequest(h.GetProjectHandler, http.MethodGet, "", nil), `{"name":"project","seed":7,"max_frames":8,"opinions":[{"id":1,"topic":"topic"}],"opinion_states":[{"id":1,"agent_id":4,"opinion_id":1,"value":0.5,"confidence":0.6,"frame":1},{"id":2,"agent_id":4,"opinion_id":1,"value":0.5,"confidence":0.6,"frame":2}],"locations":[{"id":2,"links":[3]}],"location_states":[{"id":1,"agent_id":4,"location_id":2,"frame":1},{"id":2,"agent_id":4,"location_id":2,"frame":2}],"agents":[{"id":4,"name":"observer","susceptibility":0.1,"willingness":0.2},{"id":5,"name":"observee","susceptibility":0,"willingness":0}],"relation_states":[{"id":1,"observer_id":4,"observee_id":5,"frame":1,"familiarity":0.3,"judgement":0.4},{"id":2,"observer_id":4,"observee_id":5,"frame":2,"familiarity":0,"judgement":0}]}`)
}
