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

type handlerSet struct {
	create http.HandlerFunc
	update http.HandlerFunc
	get    http.HandlerFunc
	delete http.HandlerFunc
}

type handlerSuite struct {
	entity      any
	newHandlers func(*gorm.DB) handlerSet
	createBody  string
	updateBody  string
	createdJSON string
	updatedJSON string
}

func newHandlerTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	dsn := fmt.Sprintf("file:%s?mode=memory&cache=shared", strings.ReplaceAll(t.Name(), "/", "_"))
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	return db
}

func performRequest(handler http.HandlerFunc, method, body, id string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, "/", strings.NewReader(body))
	if id != "" {
		request.SetPathValue("id", id)
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

func assertEmptyResponse(t *testing.T, response *httptest.ResponseRecorder, status int) {
	t.Helper()
	if response.Code != status {
		t.Fatalf("status = %d, want %d", response.Code, status)
	}
	if response.Body.Len() != 0 {
		t.Fatalf("body = %q, want empty body", response.Body.String())
	}
}

func assertJSONResponse(t *testing.T, response *httptest.ResponseRecorder, status int, expected string) {
	t.Helper()
	if response.Code != status {
		t.Fatalf("status = %d, want %d", response.Code, status)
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

func runHandlerSuite(t *testing.T, suite handlerSuite) {
	t.Helper()

	t.Run("request validation and missing resources", func(t *testing.T) {
		db := newHandlerTestDB(t)
		if err := db.AutoMigrate(suite.entity); err != nil {
			t.Fatalf("migrate test database: %v", err)
		}
		handlers := suite.newHandlers(db)

		assertEmptyResponse(t, performRequest(handlers.create, http.MethodPost, "{", ""), http.StatusBadRequest)
		assertEmptyResponse(t, performRequest(handlers.create, http.MethodPost, suite.createBody+`{}`, ""), http.StatusBadRequest)
		assertEmptyResponse(t, performRequest(handlers.get, http.MethodGet, "", ""), http.StatusBadRequest)
		assertEmptyResponse(t, performRequest(handlers.get, http.MethodGet, "", "invalid"), http.StatusBadRequest)
		assertEmptyResponse(t, performRequest(handlers.get, http.MethodGet, "", "0"), http.StatusBadRequest)
		assertEmptyResponse(t, performRequest(handlers.get, http.MethodGet, "", "1"), http.StatusNotFound)
		assertEmptyResponse(t, performRequest(handlers.update, http.MethodPatch, suite.updateBody, ""), http.StatusBadRequest)
		assertEmptyResponse(t, performRequest(handlers.update, http.MethodPatch, "{", "1"), http.StatusBadRequest)
		assertEmptyResponse(t, performRequest(handlers.update, http.MethodPatch, suite.updateBody, "1"), http.StatusNotFound)
		assertEmptyResponse(t, performRequest(handlers.delete, http.MethodDelete, "", "1"), http.StatusNotFound)
	})

	t.Run("CRUD", func(t *testing.T) {
		db := newHandlerTestDB(t)
		if err := db.AutoMigrate(suite.entity); err != nil {
			t.Fatalf("migrate test database: %v", err)
		}
		handlers := suite.newHandlers(db)

		assertEmptyResponse(t, performRequest(handlers.create, http.MethodPost, suite.createBody, ""), http.StatusCreated)
		assertJSONResponse(t, performRequest(handlers.get, http.MethodGet, "", "1"), http.StatusOK, suite.createdJSON)
		assertEmptyResponse(t, performRequest(handlers.update, http.MethodPatch, suite.updateBody, "1"), http.StatusNoContent)
		assertJSONResponse(t, performRequest(handlers.get, http.MethodGet, "", "1"), http.StatusOK, suite.updatedJSON)
		assertEmptyResponse(t, performRequest(handlers.delete, http.MethodDelete, "", "1"), http.StatusNoContent)
		assertEmptyResponse(t, performRequest(handlers.get, http.MethodGet, "", "1"), http.StatusNotFound)
	})

	t.Run("service errors", func(t *testing.T) {
		db := newHandlerTestDB(t)
		handlers := suite.newHandlers(db)

		assertEmptyResponse(t, performRequest(handlers.create, http.MethodPost, suite.createBody, ""), http.StatusInternalServerError)
		assertEmptyResponse(t, performRequest(handlers.get, http.MethodGet, "", "1"), http.StatusInternalServerError)
		assertEmptyResponse(t, performRequest(handlers.update, http.MethodPatch, suite.updateBody, "1"), http.StatusInternalServerError)
		assertEmptyResponse(t, performRequest(handlers.delete, http.MethodDelete, "", "1"), http.StatusInternalServerError)
	})
}

func TestAgentHandlers(t *testing.T) {
	runHandlerSuite(t, handlerSuite{
		entity: &models.Agent{},
		newHandlers: func(db *gorm.DB) handlerSet {
			repo := repositories.NewAgentRepo(db)
			service := services.NewAgentService(*repo)
			handler := NewAgentHandler(*service)
			return handlerSet{create: handler.CreateHandler, update: handler.UpdateHandler, get: handler.GetOneByIdHandler, delete: handler.DeleteOneByIdHandler}
		},
		createBody:  `{"name":"before","startPos":7,"willingness":1,"susceptibility":2,"opinions":[3,4],"confidence":[5,6]}`,
		updateBody:  `{"name":"after","startPos":0,"willingness":0,"opinions":[7],"confidence":[]}`,
		createdJSON: `{"id":1,"name":"before","startPos":7,"willingness":1,"susceptibility":2,"opinions":[3,4],"confidence":[5,6]}`,
		updatedJSON: `{"id":1,"name":"after","startPos":0,"willingness":0,"susceptibility":2,"opinions":[7],"confidence":[]}`,
	})
}

func TestFrameHandlers(t *testing.T) {
	runHandlerSuite(t, handlerSuite{
		entity: &models.Frame{},
		newHandlers: func(db *gorm.DB) handlerSet {
			repo := repositories.NewFrameRepo(db)
			service := services.NewFrameService(*repo)
			handler := NewFrameHandler(*service)
			return handlerSet{create: handler.CreateHandler, update: handler.UpdateHandler, get: handler.GetOneByIdHandler, delete: handler.DeleteOneByIdHandler}
		},
		createBody:  `{"agent":1,"space":2,"interaction":3,"frame":4}`,
		updateBody:  `{"agent":5,"interaction":0}`,
		createdJSON: `{"id":1,"agent":1,"space":2,"interaction":3,"frame":4}`,
		updatedJSON: `{"id":1,"agent":5,"space":2,"interaction":0,"frame":4}`,
	})
}

func TestOpinionHandlers(t *testing.T) {
	runHandlerSuite(t, handlerSuite{
		entity: &models.Opinion{},
		newHandlers: func(db *gorm.DB) handlerSet {
			repo := repositories.NewOpinionRepo(db)
			service := services.NewOpinionService(*repo)
			handler := NewOpinionHandler(*service)
			return handlerSet{create: handler.CreateHandler, update: handler.UpdateHandler, get: handler.GetOneByIdHandler, delete: handler.DeleteOneByIdHandler}
		},
		createBody:  `{"topic":"before"}`,
		updateBody:  `{"topic":""}`,
		createdJSON: `{"id":1,"topic":"before"}`,
		updatedJSON: `{"id":1,"topic":""}`,
	})
}

func TestRelationHandlers(t *testing.T) {
	runHandlerSuite(t, handlerSuite{
		entity: &models.Relation{},
		newHandlers: func(db *gorm.DB) handlerSet {
			repo := repositories.NewRelationRepo(db)
			service := services.NewRelationService(*repo)
			handler := NewRelationHandler(*service)
			return handlerSet{create: handler.CreateHandler, update: handler.UpdateHandler, get: handler.GetOneByIdHandler, delete: handler.DeleteOneByIdHandler}
		},
		createBody:  `{"observer":1,"observee":2,"familiarity":3,"judgment":4}`,
		updateBody:  `{"observer":5,"familiarity":0}`,
		createdJSON: `{"id":1,"observer":1,"observee":2,"familiarity":3,"judgment":4}`,
		updatedJSON: `{"id":1,"observer":5,"observee":2,"familiarity":0,"judgment":4}`,
	})
}

func TestSpaceHandlers(t *testing.T) {
	runHandlerSuite(t, handlerSuite{
		entity: &models.Space{},
		newHandlers: func(db *gorm.DB) handlerSet {
			repo := repositories.NewSpaceRepo(db)
			service := services.NewSpaceService(*repo)
			handler := NewSpaceHandler(*service)
			return handlerSet{create: handler.CreateHandler, update: handler.UpdateHandler, get: handler.GetOneByIdHandler, delete: handler.DeleteOneByIdHandler}
		},
		createBody:  `{"links":[1,2]}`,
		updateBody:  `{"links":[]}`,
		createdJSON: `{"id":1,"links":[1,2]}`,
		updatedJSON: `{"id":1,"links":[]}`,
	})
}
