//go:build e2e

package e2e_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

var (
	baseURL        string
	swaggerBaseURL string
	httpClient     = &http.Client{Timeout: 5 * time.Second}
)

func TestMain(m *testing.M) {
	os.Exit(runContainerTests(m))
}

func runContainerTests(m *testing.M) int {
	root, err := filepath.Abs("..")
	if err != nil {
		fmt.Fprintf(os.Stderr, "resolve repository root: %v\n", err)
		return 1
	}

	suffix := fmt.Sprintf("%d-%d", os.Getpid(), time.Now().UnixNano())
	image := "gpt-backend-e2e:" + suffix
	container := "gpt-backend-e2e-" + suffix

	if err := runDocker(root, "build", "--tag", image, "."); err != nil {
		return 1
	}
	defer func() {
		if err := runDocker(root, "image", "rm", "--force", image); err != nil {
			fmt.Fprintf(os.Stderr, "remove E2E image: %v\n", err)
		}
	}()

	if err := runDocker(
		root,
		"run",
		"--detach",
		"--name", container,
		"--publish", "127.0.0.1::8080",
		"--publish", "127.0.0.1::8086",
		image,
	); err != nil {
		return 1
	}
	defer func() {
		if err := runDocker(root, "rm", "--force", "--volumes", container); err != nil {
			fmt.Fprintf(os.Stderr, "remove E2E container: %v\n", err)
		}
	}()

	address, err := dockerOutput(root, "port", container, "8080/tcp")
	if err != nil {
		return 1
	}
	baseURL = "http://" + strings.TrimSpace(address)

	swaggerAddress, err := dockerOutput(root, "port", container, "8086/tcp")
	if err != nil {
		return 1
	}
	swaggerBaseURL = "http://" + strings.TrimSpace(swaggerAddress)

	if err := waitForServer(baseURL, "/agent", http.StatusOK, 30*time.Second); err != nil {
		fmt.Fprintf(os.Stderr, "container did not become ready: %v\n", err)
		printContainerLogs(root, container)
		return 1
	}
	if err := waitForServer(swaggerBaseURL, "/swagger/doc.json", http.StatusOK, 30*time.Second); err != nil {
		fmt.Fprintf(os.Stderr, "Swagger server did not become ready: %v\n", err)
		printContainerLogs(root, container)
		return 1
	}

	code := m.Run()
	if code != 0 {
		printContainerLogs(root, container)
	}
	return code
}

func runDocker(directory string, arguments ...string) error {
	command := exec.Command("docker", arguments...)
	command.Dir = directory
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	if err := command.Run(); err != nil {
		return fmt.Errorf("docker %s: %w", strings.Join(arguments, " "), err)
	}
	return nil
}

func dockerOutput(directory string, arguments ...string) (string, error) {
	command := exec.Command("docker", arguments...)
	command.Dir = directory
	output, err := command.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("docker %s: %w: %s", strings.Join(arguments, " "), err, strings.TrimSpace(string(output)))
	}
	return string(output), nil
}

func printContainerLogs(directory, container string) {
	output, err := dockerOutput(directory, "logs", container)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read container logs: %v\n", err)
		return
	}
	fmt.Fprintf(os.Stderr, "Container logs:\n%s\n", output)
}

func waitForServer(url, path string, expectedStatus int, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	var lastErr error

	for time.Now().Before(deadline) {
		request, err := http.NewRequest(http.MethodGet, url+path, nil)
		if err != nil {
			return err
		}
		response, err := httpClient.Do(request)
		if err == nil {
			_, readErr := io.Copy(io.Discard, response.Body)
			closeErr := response.Body.Close()
			if response.StatusCode == expectedStatus && readErr == nil && closeErr == nil {
				return nil
			}
			lastErr = fmt.Errorf("readiness status = %d, want %d", response.StatusCode, expectedStatus)
		} else {
			lastErr = err
		}
		time.Sleep(100 * time.Millisecond)
	}

	return fmt.Errorf("timeout after %s: %w", timeout, lastErr)
}

func TestContainerFlow(t *testing.T) {
	body := request(t, http.MethodGet, "/agent", "", http.StatusOK)
	assertJSONBody(t, body, `[]`)

	body = request(t, http.MethodGet, "/event/engine", "", http.StatusOK)
	assertJSONBody(t, body, `{"id":1,"layer":"engine","status":"NOT DONE"}`)
	body = request(t, http.MethodGet, "/event/visualizer", "", http.StatusOK)
	assertJSONBody(t, body, `{"id":2,"layer":"visualizer","status":"NOT DONE"}`)

	projectBody := `{"name":"project","seed":7,"max_frames":8,"opinions":[{"opinion_id":1,"topic":"topic"}],"opinion_states":[{"agent_id":4,"opinion_id":1,"value":0.5,"confidence":0.6,"frame":1}],"locations":[{"location_id":2,"links":[3]}],"location_states":[{"agent_id":4,"location_id":2,"frame":1}],"agents":[{"agent_id":4,"name":"observer"},{"agent_id":5,"name":"observee"}],"relation_states":[{"observer_id":4,"observee_id":5,"frame":1,"familiarity":0.3,"judgement":0.4}]}`
	body = request(t, http.MethodPost, "/project", projectBody, http.StatusCreated)
	assertEmptyBody(t, body)
	body = request(t, http.MethodGet, "/project", "", http.StatusOK)
	assertJSONBody(t, body, `{"name":"project","seed":7,"max_frames":8,"opinions":[{"id":1,"topic":"topic"}],"opinion_states":[{"id":1,"agent_id":4,"opinion_id":1,"value":0.5,"confidence":0.6,"frame":1}],"locations":[{"id":2,"links":[3]}],"location_states":[{"id":1,"agent_id":4,"location_id":2,"frame":1}],"agents":[{"id":4,"name":"observer","susceptibility":0,"willingness":0},{"id":5,"name":"observee","susceptibility":0,"willingness":0}],"relation_states":[{"id":1,"observer_id":4,"observee_id":5,"frame":1,"familiarity":0.3,"judgement":0.4}]}`)

	stateBody := `{"relation_states":[],"opinion_states":[{"agent_id":4,"opinion_id":1,"value":0.5,"confidence":0.6,"frame":2}],"location_states":[{"agent_id":4,"location_id":2,"frame":2}]}`
	body = request(t, http.MethodPost, "/project/state", stateBody, http.StatusCreated)
	assertEmptyBody(t, body)
	body = request(t, http.MethodGet, "/project/state", "", http.StatusOK)
	assertJSONBody(t, body, `{"relation_states":[{"id":1,"observer_id":4,"observee_id":5,"frame":1,"familiarity":0.3,"judgement":0.4}],"opinion_states":[{"id":1,"agent_id":4,"opinion_id":1,"value":0.5,"confidence":0.6,"frame":1},{"id":2,"agent_id":4,"opinion_id":1,"value":0.5,"confidence":0.6,"frame":2}],"location_states":[{"id":1,"agent_id":4,"location_id":2,"frame":1},{"id":2,"agent_id":4,"location_id":2,"frame":2}]}`)

	body = request(t, http.MethodPatch, "/event", `{"layer":"layer","status":"ready"}`, http.StatusCreated)
	assertEmptyBody(t, body)
	body = request(t, http.MethodGet, "/event/layer", "", http.StatusOK)
	assertJSONBody(t, body, `{"id":3,"layer":"layer","status":"ready"}`)

	body = request(t, http.MethodPost, "/agent", `[{"agent_id":6,"name":"extra","susceptibility":0.1,"willingness":0.2}]`, http.StatusCreated)
	assertEmptyBody(t, body)
	body = request(t, http.MethodGet, "/agent", "", http.StatusOK)
	assertJSONBody(t, body, `[{"id":4,"name":"observer","susceptibility":0,"willingness":0},{"id":5,"name":"observee","susceptibility":0,"willingness":0},{"id":6,"name":"extra","susceptibility":0.1,"willingness":0.2}]`)
}

func TestContainerValidation(t *testing.T) {
	request(t, http.MethodPost, "/agent", "{", http.StatusBadRequest)
	request(t, http.MethodPost, "/agent", `[{"agent_id":4,"name":"duplicate"}]`, http.StatusBadRequest)
	request(t, http.MethodGet, "/event/missing", "", http.StatusNotFound)
	request(t, http.MethodPut, "/agent", "", http.StatusMethodNotAllowed)
}

func TestContainerSwagger(t *testing.T) {
	response, err := httpClient.Get(swaggerBaseURL + "/swagger/doc.json")
	if err != nil {
		t.Fatalf("get Swagger document: %v", err)
	}
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read Swagger document: %v", err)
	}
	if response.StatusCode != http.StatusOK {
		t.Fatalf("Swagger status = %d, want %d; body = %q", response.StatusCode, http.StatusOK, body)
	}
	if contentType := response.Header.Get("Content-Type"); !strings.HasPrefix(contentType, "application/json") {
		t.Fatalf("Swagger Content-Type = %q, want application/json", contentType)
	}

	var document struct {
		Paths map[string]json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal(body, &document); err != nil {
		t.Fatalf("decode Swagger document: %v", err)
	}
	if len(document.Paths) != 10 {
		t.Fatalf("documented path count = %d, want 10", len(document.Paths))
	}
}

func TestContainerCORS(t *testing.T) {
	httpRequest, err := http.NewRequest(http.MethodOptions, baseURL+"/agent", nil)
	if err != nil {
		t.Fatalf("create preflight request: %v", err)
	}
	httpRequest.Header.Set("Origin", "http://localhost:8086")
	httpRequest.Header.Set("Access-Control-Request-Method", http.MethodPost)
	httpRequest.Header.Set("Access-Control-Request-Headers", "Content-Type")

	response, err := httpClient.Do(httpRequest)
	if err != nil {
		t.Fatalf("perform preflight request: %v", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("preflight status = %d, want %d", response.StatusCode, http.StatusNoContent)
	}
	if got := response.Header.Get("Access-Control-Allow-Origin"); got != "*" {
		t.Fatalf("Access-Control-Allow-Origin = %q, want *", got)
	}
}

func request(t *testing.T, method, path, body string, expectedStatus int) []byte {
	t.Helper()

	httpRequest, err := http.NewRequest(method, baseURL+path, strings.NewReader(body))
	if err != nil {
		t.Fatalf("create %s %s request: %v", method, path, err)
	}
	if body != "" {
		httpRequest.Header.Set("Content-Type", "application/json")
	}

	response, err := httpClient.Do(httpRequest)
	if err != nil {
		t.Fatalf("perform %s %s: %v", method, path, err)
	}
	defer response.Body.Close()

	responseBody, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read %s %s response: %v", method, path, err)
	}
	if response.StatusCode != expectedStatus {
		t.Fatalf("%s %s status = %d, want %d; body = %q", method, path, response.StatusCode, expectedStatus, responseBody)
	}
	if expectedStatus == http.StatusOK && response.Header.Get("Content-Type") != "application/json" {
		t.Fatalf("%s %s Content-Type = %q, want application/json", method, path, response.Header.Get("Content-Type"))
	}

	return responseBody
}

func assertEmptyBody(t *testing.T, body []byte) {
	t.Helper()
	if len(body) != 0 {
		t.Fatalf("body = %q, want empty body", body)
	}
}

func assertJSONBody(t *testing.T, body []byte, expected string) {
	t.Helper()

	var got any
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatalf("decode response JSON: %v", err)
	}
	var want any
	if err := json.Unmarshal([]byte(expected), &want); err != nil {
		t.Fatalf("decode expected JSON: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("JSON response = %s, want %s", body, expected)
	}
}
