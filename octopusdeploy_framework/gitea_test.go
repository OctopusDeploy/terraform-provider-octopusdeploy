package octopusdeploy_framework

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
)

// Tests that need a real Git repository use the Gitea service in scripts/testacc/docker-compose.yml, set up by
// scripts/testacc/setup-gitea.sh. These defaults match both; override them with GITEA_URL (as the tests reach it),
// GITEA_INTERNAL_URL (as Octopus reaches it), GITEA_USERNAME and GITEA_PASSWORD.

const platformHubGiteaRepository = "platform-hub"

func giteaURL() string {
	return envOrDefault("GITEA_URL", "http://localhost:13000")
}

func giteaInternalURL() string {
	return envOrDefault("GITEA_INTERNAL_URL", "http://gitea:3000")
}

func giteaUsername() string {
	return envOrDefault("GITEA_USERNAME", "octopus")
}

func giteaPassword() string {
	return envOrDefault("GITEA_PASSWORD", "Password01!")
}

func envOrDefault(name string, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

// giteaRepositoryURL is the URL Octopus clones the repository from.
func giteaRepositoryURL(repository string) string {
	return fmt.Sprintf("%s/%s/%s.git", strings.TrimRight(giteaInternalURL(), "/"), giteaUsername(), repository)
}

// requireGitea skips the test when the Gitea test server is not running.
func requireGitea(t *testing.T) {
	t.Helper()
	client := http.Client{Timeout: 5 * time.Second}
	response, err := client.Get(strings.TrimRight(giteaURL(), "/") + "/api/healthz")
	if err != nil {
		t.Skipf("Gitea test server is not running at %s (see scripts/testacc/setup-gitea.sh): %s", giteaURL(), err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Skipf("Gitea test server at %s is not healthy: %d", giteaURL(), response.StatusCode)
	}
}

// giteaRequest calls the Gitea API as the admin user. It returns errGiteaNotFound for a 404.
func giteaRequest(method string, apiPath string, in any, out any) error {
	var body io.Reader
	if in != nil {
		raw, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = strings.NewReader(string(raw))
	}

	request, err := http.NewRequest(method, strings.TrimRight(giteaURL(), "/")+"/api/v1"+apiPath, body)
	if err != nil {
		return err
	}
	request.SetBasicAuth(giteaUsername(), giteaPassword())
	request.Header.Set("Content-Type", "application/json")

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	raw, _ := io.ReadAll(response.Body)
	if response.StatusCode == http.StatusNotFound {
		return errGiteaNotFound
	}
	if response.StatusCode < 200 || response.StatusCode > 299 {
		return fmt.Errorf("Gitea %s %s returned %d: %s", method, apiPath, response.StatusCode, raw)
	}
	if out != nil && len(raw) > 0 {
		return json.Unmarshal(raw, out)
	}
	return nil
}

var errGiteaNotFound = fmt.Errorf("not found in Gitea")

func giteaContentsPath(repository string, filePath string) string {
	return fmt.Sprintf("/repos/%s/%s/contents/%s", giteaUsername(), repository, filePath)
}

// ensureGiteaRepository creates the repository, with a first commit on main, when it does not exist.
func ensureGiteaRepository(t *testing.T, repository string) {
	t.Helper()
	err := giteaRequest(http.MethodGet, fmt.Sprintf("/repos/%s/%s", giteaUsername(), repository), nil, nil)
	if err == nil {
		return
	}
	if err != errGiteaNotFound {
		t.Fatalf("reading Gitea repository %s: %s", repository, err)
	}
	err = giteaRequest(http.MethodPost, "/user/repos", map[string]any{
		"name": repository, "auto_init": true, "default_branch": "main", "private": true,
	}, nil)
	if err != nil {
		t.Fatalf("creating Gitea repository %s: %s", repository, err)
	}
}

// createGiteaBranch creates a branch from main and returns its name.
func createGiteaBranch(t *testing.T, repository string) string {
	t.Helper()
	branch := "tf-" + strings.ToLower(acctest.RandStringFromCharSet(12, acctest.CharSetAlpha))
	err := giteaRequest(http.MethodPost, fmt.Sprintf("/repos/%s/%s/branches", giteaUsername(), repository),
		map[string]string{"new_branch_name": branch, "old_branch_name": "main"}, nil)
	if err != nil {
		t.Fatalf("creating Gitea branch %s: %s", branch, err)
	}
	return branch
}

type giteaFile struct {
	Content string
	SHA     string
}

// readGiteaFile returns a file's content on a branch, or errGiteaNotFound.
func readGiteaFile(repository string, branch string, filePath string) (giteaFile, error) {
	var file struct {
		Content string `json:"content"`
		SHA     string `json:"sha"`
	}
	if err := giteaRequest(http.MethodGet, giteaContentsPath(repository, filePath)+"?ref="+url.QueryEscape(branch), nil, &file); err != nil {
		return giteaFile{}, err
	}
	content, err := base64.StdEncoding.DecodeString(file.Content)
	if err != nil {
		return giteaFile{}, err
	}
	return giteaFile{Content: string(content), SHA: file.SHA}, nil
}

// editGiteaFile commits a change to a file on a branch, as someone editing it in Git would.
func editGiteaFile(repository string, branch string, filePath string, change func(string) string) error {
	file, err := readGiteaFile(repository, branch, filePath)
	if err != nil {
		return err
	}
	changed := change(file.Content)
	if changed == file.Content {
		return fmt.Errorf("editing %s changed nothing", filePath)
	}
	return giteaRequest(http.MethodPut, giteaContentsPath(repository, filePath), map[string]string{
		"branch": branch, "sha": file.SHA, "message": "Edit in Git",
		"content": base64.StdEncoding.EncodeToString([]byte(changed)),
	}, nil)
}

// deleteGiteaFile commits the removal of a file from a branch.
func deleteGiteaFile(repository string, branch string, filePath string) error {
	file, err := readGiteaFile(repository, branch, filePath)
	if err != nil {
		return err
	}
	return giteaRequest(http.MethodDelete, giteaContentsPath(repository, filePath), map[string]string{
		"branch": branch, "sha": file.SHA, "message": "Delete in Git",
	}, nil)
}

// giteaCommitMessages returns the messages of the commits on a branch that changed a file, newest first.
func giteaCommitMessages(repository string, branch string, filePath string) ([]string, error) {
	var commits []struct {
		Commit struct {
			Message string `json:"message"`
		} `json:"commit"`
	}
	apiPath := fmt.Sprintf("/repos/%s/%s/commits?sha=%s&path=%s&stat=false&verification=false&files=false",
		giteaUsername(), repository, url.QueryEscape(branch), url.QueryEscape(filePath))
	if err := giteaRequest(http.MethodGet, apiPath, nil, &commits); err != nil {
		return nil, err
	}
	messages := make([]string, 0, len(commits))
	for _, commit := range commits {
		messages = append(messages, strings.TrimSpace(commit.Commit.Message))
	}
	return messages, nil
}

// platformHubGiteaMutex serialises changes to the Platform Hub version control settings, a server-wide singleton.
var platformHubGiteaMutex sync.Mutex

// usePlatformHubGitea points the Platform Hub version control settings at the Gitea platform-hub repository and
// leaves them there, then creates a branch for the test to write to and waits until Octopus can read it. Tests get
// their own branch so their commits do not race. Call it after t.Parallel, since other tests change the settings.
func usePlatformHubGitea(t *testing.T) string {
	t.Helper()
	requireGitea(t)
	ensureGiteaRepository(t, platformHubGiteaRepository)

	platformHubGiteaMutex.Lock()
	err := pointPlatformHubAtGitea()
	platformHubGiteaMutex.Unlock()
	if err != nil {
		t.Fatalf("pointing Platform Hub version control at Gitea: %s", err)
	}

	branch := createGiteaBranch(t, platformHubGiteaRepository)
	waitForPlatformHub(t, "Octopus to read branch "+branch, func() error {
		return sendAPIJSON(http.MethodGet, "/api/platformhub/"+url.PathEscape(branch)+"/policies", nil, nil)
	})
	return branch
}

// pointPlatformHubAtGitea updates the settings only when they point somewhere else, so it does not undo a
// protected branch pattern another test has set.
func pointPlatformHubAtGitea() error {
	var settings map[string]any
	if err := sendAPIJSON(http.MethodGet, "/api/platformhub/versioncontrol", nil, &settings); err != nil {
		return err
	}
	credentials, _ := settings["Credentials"].(map[string]any)
	if settings["Url"] == giteaRepositoryURL(platformHubGiteaRepository) && credentials["Username"] == giteaUsername() {
		return nil
	}
	return sendAPIJSON(http.MethodPut, "/api/platformhub/versioncontrol", map[string]any{
		"Url": giteaRepositoryURL(platformHubGiteaRepository),
		"Credentials": map[string]any{
			"Type":     "UsernamePassword",
			"Username": giteaUsername(),
			"Password": map[string]any{"HasValue": true, "NewValue": giteaPassword()},
		},
		"DefaultBranch":               "main",
		"BasePath":                    ".octopus",
		"ProtectedDefaultBranch":      false,
		"ProtectedBranchNamePatterns": []string{},
	}, nil)
}

// waitForPlatformHub retries check for up to a minute. Octopus caches the repository and fetches changes made in
// Git after a few seconds.
func waitForPlatformHub(t *testing.T, what string, check func() error) {
	t.Helper()
	deadline := time.Now().Add(time.Minute)
	for {
		err := check()
		if err == nil {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("waiting for %s: %s", what, err)
		}
		time.Sleep(2 * time.Second)
	}
}

// changePlatformHubVersionControlSettings changes the settings until the test ends.
func changePlatformHubVersionControlSettings(t *testing.T, change func(map[string]any)) {
	t.Helper()
	platformHubGiteaMutex.Lock()
	defer platformHubGiteaMutex.Unlock()

	var original map[string]any
	if err := sendAPIJSON(http.MethodGet, "/api/platformhub/versioncontrol", nil, &original); err != nil {
		t.Fatalf("reading Platform Hub version control settings: %s", err)
	}
	if err := updateAPIJSON("/api/platformhub/versioncontrol", change); err != nil {
		t.Fatalf("changing Platform Hub version control settings: %s", err)
	}
	t.Cleanup(func() {
		platformHubGiteaMutex.Lock()
		defer platformHubGiteaMutex.Unlock()
		if err := updateAPIJSON("/api/platformhub/versioncontrol", func(settings map[string]any) {
			settings["ProtectedDefaultBranch"] = original["ProtectedDefaultBranch"]
			settings["ProtectedBranchNamePatterns"] = original["ProtectedBranchNamePatterns"]
		}); err != nil {
			t.Errorf("restoring Platform Hub version control settings: %s", err)
		}
	})
}
