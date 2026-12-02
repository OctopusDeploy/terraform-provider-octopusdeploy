package octopusdeploy_framework

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"regexp"
	"sort"
	"strings"
	"sync"
	"testing"
)

// octopusAPIStub sits between the providers and the test Octopus Server. It keeps the objects the test server cannot
// create in memory and forwards every other request:
//
//   - dynamic worker pools: self-hosted servers have no dynamic worker types.
//   - Azure cloud service targets: current servers reject the target type.
//
// Its replies copy what the server does for these objects, so the tests check the Terraform side (schema, state,
// import, upgrading from and rolling back to 1.22.1), not the server.
type octopusAPIStub struct {
	mu      sync.Mutex
	objects map[string]map[string]any
	nextID  int
}

var octopusAPIStubPath = regexp.MustCompile(`^/api/(Spaces-\d+)/(workerpools|machines)(?:/([^/]+))?$`)

// useOctopusAPIStub points OCTOPUS_URL, which this build and 1.22.1 both read, at a new stub for the rest of the test.
// The test fails if the stub still holds objects when it ends.
func useOctopusAPIStub(t *testing.T) {
	t.Helper()

	target, err := url.Parse(os.Getenv("OCTOPUS_URL"))
	if err != nil {
		t.Fatalf("invalid OCTOPUS_URL: %s", err)
	}

	stub := &octopusAPIStub{objects: map[string]map[string]any{}, nextID: 900000}
	proxy := httputil.NewSingleHostReverseProxy(target)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !stub.serve(w, r) {
			proxy.ServeHTTP(w, r)
		}
	}))

	t.Setenv("OCTOPUS_URL", server.URL)
	t.Cleanup(func() {
		server.Close()
		if left := len(stub.objects); left > 0 {
			t.Errorf("%d stubbed objects were not deleted", left)
		}
	})
}

// serve answers the request if it is for a stubbed object, and returns false otherwise.
func (s *octopusAPIStub) serve(w http.ResponseWriter, r *http.Request) bool {
	match := octopusAPIStubPath.FindStringSubmatch(r.URL.Path)
	if match == nil {
		return false
	}
	spaceID, collection, id := match[1], match[2], match[3]

	var body map[string]any
	if r.Method == http.MethodPost || r.Method == http.MethodPut {
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			return false
		}
		r.Body = io.NopCloser(bytes.NewReader(raw))
		if json.Unmarshal(raw, &body) != nil {
			return false
		}
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if id == "" {
		if r.Method != http.MethodPost || !isStubbed(collection, body) {
			return false
		}
		s.nextID++
		var obj map[string]any
		switch collection {
		case "workerpools":
			obj = s.createDynamicWorkerPool(spaceID, fmt.Sprintf("WorkerPools-%d", s.nextID), body)
		case "machines":
			obj = stubMachine(spaceID, fmt.Sprintf("Machines-%d", s.nextID), body)
		}
		s.objects[obj["Id"].(string)] = obj
		writeStubJSON(w, http.StatusCreated, obj)
		return true
	}

	existing, ok := s.objects[id]
	if !ok {
		return false
	}

	switch r.Method {
	case http.MethodGet:
		writeStubJSON(w, http.StatusOK, existing)
	case http.MethodPut:
		if collection == "workerpools" {
			updateDynamicWorkerPool(existing, body)
		} else {
			s.objects[id] = stubMachine(spaceID, id, body)
		}
		writeStubJSON(w, http.StatusOK, s.objects[id])
	case http.MethodDelete:
		delete(s.objects, id)
		w.WriteHeader(http.StatusOK)
	default:
		return false
	}
	return true
}

func isStubbed(collection string, body map[string]any) bool {
	switch collection {
	case "workerpools":
		return body["WorkerPoolType"] == "DynamicWorkerPool"
	case "machines":
		endpoint, _ := body["Endpoint"].(map[string]any)
		return endpoint["CommunicationStyle"] == "AzureCloudService"
	}
	return false
}

// createDynamicWorkerPool follows the server's CreateWorkerPoolCommandHandler: it trims the description and worker
// type, and a sort order of 0 or less becomes the number of worker pools.
func (s *octopusAPIStub) createDynamicWorkerPool(spaceID, id string, body map[string]any) map[string]any {
	sortOrder, _ := body["SortOrder"].(float64)
	if sortOrder <= 0 {
		sortOrder = float64(len(s.objects) + 1)
	}

	pool := map[string]any{
		"Id":             id,
		"SpaceId":        spaceID,
		"WorkerPoolType": "DynamicWorkerPool",
		"SortOrder":      sortOrder,
		"CanAddWorkers":  false,
		"Links":          map[string]any{"Self": fmt.Sprintf("/api/%s/workerpools/%s", spaceID, id)},
	}
	updateDynamicWorkerPool(pool, body)
	return pool
}

// updateDynamicWorkerPool follows the server's ModifyWorkerPoolCommandHandler, which leaves the sort order alone.
func updateDynamicWorkerPool(pool map[string]any, body map[string]any) {
	name, _ := body["Name"].(string)
	description, _ := body["Description"].(string)
	workerType, _ := body["WorkerType"].(string)
	isDefault, _ := body["IsDefault"].(bool)

	pool["Name"] = name
	pool["Description"] = strings.TrimSpace(description)
	pool["WorkerType"] = strings.TrimSpace(workerType)
	pool["IsDefault"] = isDefault
	if slug, _ := body["Slug"].(string); slug != "" {
		pool["Slug"] = slug
	} else if pool["Slug"] == nil {
		pool["Slug"] = stubSlug(name)
	}
}

// stubMachine returns the target the server would store for body, with the fields it fills in for a target it runs
// in process (such as a cloud region target). Roles are sorted, as the server does.
func stubMachine(spaceID, id string, body map[string]any) map[string]any {
	machine := map[string]any{}
	for k, v := range body {
		machine[k] = v
	}

	if roles, ok := machine["Roles"].([]any); ok {
		sort.Slice(roles, func(i, j int) bool { return fmt.Sprint(roles[i]) < fmt.Sprint(roles[j]) })
	}
	for _, key := range []string{"EnvironmentIds", "Roles", "TenantIds", "TenantTags"} {
		if machine[key] == nil {
			machine[key] = []any{}
		}
	}
	if p, _ := machine["TenantedDeploymentParticipation"].(string); p == "" {
		machine["TenantedDeploymentParticipation"] = "Untenanted"
	}
	if slug, _ := machine["Slug"].(string); slug == "" {
		name, _ := machine["Name"].(string)
		machine["Slug"] = stubSlug(name)
	}

	statusSummary := "This target is enabled."
	if disabled, _ := machine["IsDisabled"].(bool); disabled {
		statusSummary = "This target is disabled."
	}

	machine["Id"] = id
	machine["SpaceId"] = spaceID
	machine["HealthStatus"] = "Healthy"
	machine["HasLatestCalamari"] = true
	machine["IsInProcess"] = true
	machine["StatusSummary"] = statusSummary
	for _, key := range []string{"OperatingSystem", "OperatingSystemVersion", "ShellName", "ShellVersion", "Architecture"} {
		machine[key] = "Unknown"
	}
	machine["Links"] = map[string]any{"Self": fmt.Sprintf("/api/%s/machines/%s", spaceID, id)}
	return machine
}

var stubSlugInvalid = regexp.MustCompile(`[^a-z0-9]+`)

func stubSlug(name string) string {
	return strings.Trim(stubSlugInvalid.ReplaceAllString(strings.ToLower(name), "-"), "-")
}

func writeStubJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
