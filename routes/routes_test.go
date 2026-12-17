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

type routeSuite struct {
	entity      any
	basePath    string
	register    func(*http.ServeMux, *gorm.DB)
	createBody  string
	updateBody  string
	createdJSON string
	updatedJSON string
}

func newRouteTestDB(t *testing.T, entity any) *gorm.DB {
	t.Helper()

	dsn := fmt.Sprintf("file:%s?mode=memory&cache=shared", strings.ReplaceAll(t.Name(), "/", "_"))
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	if err := db.AutoMigrate(entity); err != nil {
		t.Fatalf("migrate test database: %v", err)
	}
	return db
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

func runRouteSuite(t *testing.T, suite routeSuite) {
	t.Helper()

	db := newRouteTestDB(t, suite.entity)
	mux := http.NewServeMux()
	suite.register(mux, db)
	resourcePath := suite.basePath + "/1"

	assertRouteStatus(t, performRouteRequest(mux, http.MethodPost, suite.basePath, suite.createBody), http.StatusCreated)
	assertRouteJSON(t, performRouteRequest(mux, http.MethodGet, resourcePath, ""), suite.createdJSON)
	assertRouteStatus(t, performRouteRequest(mux, http.MethodPatch, resourcePath, suite.updateBody), http.StatusNoContent)
	assertRouteJSON(t, performRouteRequest(mux, http.MethodGet, resourcePath, ""), suite.updatedJSON)
	assertRouteStatus(t, performRouteRequest(mux, http.MethodDelete, resourcePath, ""), http.StatusNoContent)
	assertRouteStatus(t, performRouteRequest(mux, http.MethodGet, resourcePath, ""), http.StatusNotFound)
	assertRouteStatus(t, performRouteRequest(mux, http.MethodPut, resourcePath, ""), http.StatusMethodNotAllowed)
}

func TestAgentRoutes(t *testing.T) {
	runRouteSuite(t, routeSuite{
		entity:   &models.Agent{},
		basePath: "/agent",
		register: func(mux *http.ServeMux, db *gorm.DB) {
			repo := repositories.NewAgentRepo(db)
			service := services.NewAgentService(*repo)
			RegisterAgentMux(mux, handlers.NewAgentHandler(*service))
		},
		createBody:  `{"name":"before","startPos":7,"willingness":1,"susceptibility":2,"opinions":[3,4],"confidence":[5,6]}`,
		updateBody:  `{"name":"after","startPos":0,"willingness":0,"opinions":[7],"confidence":[]}`,
		createdJSON: `{"id":1,"name":"before","startPos":7,"willingness":1,"susceptibility":2,"opinions":[3,4],"confidence":[5,6]}`,
		updatedJSON: `{"id":1,"name":"after","startPos":0,"willingness":0,"susceptibility":2,"opinions":[7],"confidence":[]}`,
	})
}

func TestFrameRoutes(t *testing.T) {
	runRouteSuite(t, routeSuite{
		entity:   &models.Frame{},
		basePath: "/frame",
		register: func(mux *http.ServeMux, db *gorm.DB) {
			repo := repositories.NewFrameRepo(db)
			service := services.NewFrameService(*repo)
			RegisterFrameMux(mux, handlers.NewFrameHandler(*service))
		},
		createBody:  `{"agent":1,"space":2,"interaction":3,"frame":4}`,
		updateBody:  `{"agent":5,"interaction":0}`,
		createdJSON: `{"id":1,"agent":1,"space":2,"interaction":3,"frame":4}`,
		updatedJSON: `{"id":1,"agent":5,"space":2,"interaction":0,"frame":4}`,
	})
}

func TestOpinionRoutes(t *testing.T) {
	runRouteSuite(t, routeSuite{
		entity:   &models.Opinion{},
		basePath: "/opinion",
		register: func(mux *http.ServeMux, db *gorm.DB) {
			repo := repositories.NewOpinionRepo(db)
			service := services.NewOpinionService(*repo)
			RegisterOpinionMux(mux, handlers.NewOpinionHandler(*service))
		},
		createBody:  `{"topic":"before"}`,
		updateBody:  `{"topic":""}`,
		createdJSON: `{"id":1,"topic":"before"}`,
		updatedJSON: `{"id":1,"topic":""}`,
	})
}

func TestRelationRoutes(t *testing.T) {
	runRouteSuite(t, routeSuite{
		entity:   &models.Relation{},
		basePath: "/relation",
		register: func(mux *http.ServeMux, db *gorm.DB) {
			repo := repositories.NewRelationRepo(db)
			service := services.NewRelationService(*repo)
			RegisterRelationMux(mux, handlers.NewRelationHandler(*service))
		},
		createBody:  `{"observer":1,"observee":2,"familiarity":3,"judgment":4}`,
		updateBody:  `{"observer":5,"familiarity":0}`,
		createdJSON: `{"id":1,"observer":1,"observee":2,"familiarity":3,"judgment":4}`,
		updatedJSON: `{"id":1,"observer":5,"observee":2,"familiarity":0,"judgment":4}`,
	})
}

func TestSpaceRoutes(t *testing.T) {
	runRouteSuite(t, routeSuite{
		entity:   &models.Space{},
		basePath: "/space",
		register: func(mux *http.ServeMux, db *gorm.DB) {
			repo := repositories.NewSpaceRepo(db)
			service := services.NewSpaceService(*repo)
			RegisterSpaceMux(mux, handlers.NewSpaceHandler(*service))
		},
		createBody:  `{"links":[1,2]}`,
		updateBody:  `{"links":[]}`,
		createdJSON: `{"id":1,"links":[1,2]}`,
		updatedJSON: `{"id":1,"links":[]}`,
	})
}
