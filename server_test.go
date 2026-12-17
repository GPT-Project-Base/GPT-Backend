package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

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
			"/agent":         {http.MethodPost},
			"/agent/{id}":    {http.MethodGet, http.MethodPatch, http.MethodDelete},
			"/frame":         {http.MethodPost},
			"/frame/{id}":    {http.MethodGet, http.MethodPatch, http.MethodDelete},
			"/opinion":       {http.MethodPost},
			"/opinion/{id}":  {http.MethodGet, http.MethodPatch, http.MethodDelete},
			"/relation":      {http.MethodPost},
			"/relation/{id}": {http.MethodGet, http.MethodPatch, http.MethodDelete},
			"/space":         {http.MethodPost},
			"/space/{id}":    {http.MethodGet, http.MethodPatch, http.MethodDelete},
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

		for _, entity := range []string{"Agent", "Frame", "Opinion", "Relation", "Space"} {
			for _, suffix := range []string{"Create", "Update", "Response"} {
				name := "dto." + entity + suffix
				if _, ok := document.Definitions[name]; !ok {
					t.Errorf("schema %s is not documented", name)
				}
			}
		}
	})
}
