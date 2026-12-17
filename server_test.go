package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestAPIServerCORS(t *testing.T) {
	server := NewServer(nil)

	t.Run("simple request", func(t *testing.T) {
		request := httptest.NewRequest(http.MethodGet, "/agent", nil)
		request.Header.Set("Origin", "http://localhost:8086")
		response := httptest.NewRecorder()
		server.Handler.ServeHTTP(response, request)

		if response.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d; body = %q", response.Code, http.StatusOK, response.Body.String())
		}
		if got := response.Header().Get("Access-Control-Allow-Origin"); got != "*" {
			t.Fatalf("Access-Control-Allow-Origin = %q, want *", got)
		}
	})

	t.Run("preflight request", func(t *testing.T) {
		request := httptest.NewRequest(http.MethodOptions, "/agent", nil)
		request.Header.Set("Origin", "http://localhost:8086")
		request.Header.Set("Access-Control-Request-Method", http.MethodPatch)
		request.Header.Set("Access-Control-Request-Headers", "Content-Type")
		response := httptest.NewRecorder()
		server.Handler.ServeHTTP(response, request)

		if response.Code != http.StatusNoContent {
			t.Fatalf("status = %d, want %d", response.Code, http.StatusNoContent)
		}
		if response.Body.Len() != 0 {
			t.Fatalf("body = %q, want empty", response.Body.String())
		}
		if got := response.Header().Get("Access-Control-Allow-Origin"); got != "*" {
			t.Fatalf("Access-Control-Allow-Origin = %q, want *", got)
		}
		if got := response.Header().Get("Access-Control-Allow-Methods"); !strings.Contains(got, http.MethodPost) || !strings.Contains(got, http.MethodPatch) {
			t.Fatalf("Access-Control-Allow-Methods = %q, want POST and PATCH", got)
		}
		if got := response.Header().Get("Access-Control-Allow-Headers"); !strings.Contains(got, "Content-Type") {
			t.Fatalf("Access-Control-Allow-Headers = %q, want Content-Type", got)
		}
	})
}

func TestStartupEvents(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "startup.db")
	server := NewServer(&filename)

	expected := map[string]string{
		"engine":     `{"id":1,"layer":"engine","status":"NOT DONE"}`,
		"visualizer": `{"id":2,"layer":"visualizer","status":"NOT DONE"}`,
	}
	for layer, want := range expected {
		request := httptest.NewRequest(http.MethodGet, "/event/"+layer, nil)
		response := httptest.NewRecorder()
		server.Handler.ServeHTTP(response, request)
		if response.Code != http.StatusOK {
			t.Fatalf("GET /event/%s status = %d, want %d; body = %q", layer, response.Code, http.StatusOK, response.Body.String())
		}
		if got := strings.TrimSpace(response.Body.String()); got != want {
			t.Fatalf("GET /event/%s body = %s, want %s", layer, got, want)
		}
	}

	restarted := NewServer(&filename)
	createRequest := httptest.NewRequest(http.MethodPatch, "/event", strings.NewReader(`{"layer":"extra","status":"ready"}`))
	createResponse := httptest.NewRecorder()
	restarted.Handler.ServeHTTP(createResponse, createRequest)
	if createResponse.Code != http.StatusCreated {
		t.Fatalf("PATCH /event status = %d, want %d; body = %q", createResponse.Code, http.StatusCreated, createResponse.Body.String())
	}

	getRequest := httptest.NewRequest(http.MethodGet, "/event/extra", nil)
	getResponse := httptest.NewRecorder()
	restarted.Handler.ServeHTTP(getResponse, getRequest)
	if getResponse.Code != http.StatusOK {
		t.Fatalf("GET /event/extra status = %d, want %d; body = %q", getResponse.Code, http.StatusOK, getResponse.Body.String())
	}
	if got, want := strings.TrimSpace(getResponse.Body.String()), `{"id":3,"layer":"extra","status":"ready"}`; got != want {
		t.Fatalf("GET /event/extra body = %s, want %s", got, want)
	}
}

func TestSwaggerServer(t *testing.T) {
	server := NewSwaggerServer()
	if server.Addr != ":8086" {
		t.Fatalf("Swagger server address = %q, want :8086", server.Addr)
	}

	t.Run("UI", func(t *testing.T) {
		request := httptest.NewRequest(http.MethodGet, "/swagger/index.html", nil)
		response := httptest.NewRecorder()
		server.Handler.ServeHTTP(response, request)

		if response.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d; body = %q", response.Code, http.StatusOK, response.Body.String())
		}
		if contentType := response.Header().Get("Content-Type"); !strings.HasPrefix(contentType, "text/html") {
			t.Fatalf("Content-Type = %q, want text/html", contentType)
		}
		if !strings.Contains(response.Body.String(), "Swagger UI") {
			t.Fatal("response does not contain Swagger UI")
		}
	})

	t.Run("specification", func(t *testing.T) {
		request := httptest.NewRequest(http.MethodGet, "/swagger/doc.json", nil)
		response := httptest.NewRecorder()
		server.Handler.ServeHTTP(response, request)

		if response.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d; body = %q", response.Code, http.StatusOK, response.Body.String())
		}
		if contentType := response.Header().Get("Content-Type"); !strings.HasPrefix(contentType, "application/json") {
			t.Fatalf("Content-Type = %q, want application/json", contentType)
		}

		var document struct {
			Paths       map[string]map[string]json.RawMessage `json:"paths"`
			Definitions map[string]json.RawMessage            `json:"definitions"`
		}
		if err := json.Unmarshal(response.Body.Bytes(), &document); err != nil {
			t.Fatalf("decode Swagger document: %v", err)
		}

		expectedPaths := map[string][]string{
			"/project":           {http.MethodGet, http.MethodPost},
			"/project/state":     {http.MethodGet, http.MethodPost},
			"/agent":             {http.MethodGet, http.MethodPost},
			"/location":          {http.MethodGet, http.MethodPost},
			"/location/state":    {http.MethodGet, http.MethodPost},
			"/opinion":           {http.MethodGet, http.MethodPost},
			"/opinion/state":     {http.MethodGet, http.MethodPost},
			"/relation":          {http.MethodGet, http.MethodPost},
			"/event":             {http.MethodPatch},
			"/event/{layername}": {http.MethodGet},
		}
		if len(document.Paths) != len(expectedPaths) {
			t.Fatalf("documented path count = %d, want %d", len(document.Paths), len(expectedPaths))
		}
		for path, methods := range expectedPaths {
			operations, ok := document.Paths[path]
			if !ok {
				t.Errorf("path %s is not documented", path)
				continue
			}
			for _, method := range methods {
				if _, ok := operations[strings.ToLower(method)]; !ok {
					t.Errorf("%s %s is not documented", method, path)
				}
			}
		}

		definitions := []string{
			"ProjectInitGetDTO", "ProjectInitPostDTO", "ProjectStateGetDTO", "ProjectStatePostDTO",
			"AgentGetDTO", "AgentPostDTO",
			"LocationGetDTO", "LocationPostDTO",
			"LocationStateGetDTO", "LocationStatePostDTO",
			"OpinionGetDTO", "OpinionPostDTO",
			"OpinionStateGetDTO", "OpinionStatePostDTO",
			"RelationStateGetDTO", "RelationStatePostDTO",
			"EventGetDTO", "EventPostDTO",
		}
		for _, definition := range definitions {
			name := "dto." + definition
			if _, ok := document.Definitions[name]; !ok {
				t.Errorf("schema %s is not documented", name)
			}
		}
	})
}
