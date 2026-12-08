package octopusdeploy_framework

import (
	"context"
	"fmt"
	"strings"

	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/internal"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// Helpers shared by the resources that write to the Platform Hub Git repository: policies, process templates and the
// parts of project templates.

// platformHubGitID is the ID of a resource stored in the Platform Hub repository, such as <git_ref>:<slug> or
// <git_ref>:<slug>:<version>. The branch is written without refs/heads/, so writing the same branch another way in
// git_ref (main and refs/heads/main) does not change the ID.
func platformHubGitID(gitRef string, parts ...string) string {
	return strings.Join(append([]string{strings.TrimPrefix(gitRef, "refs/heads/")}, parts...), ":")
}

// platformHubGitRefsEqual compares Git references written as a branch name or in full (main and refs/heads/main).
func platformHubGitRefsEqual(a, b string) bool {
	return schemas.PlatformHubGitRefsEqual(a, b)
}

// lockPlatformHubBranch locks a branch for a commit and returns the function that unlocks it. Terraform applies
// resources in parallel, and Octopus fails a commit that races another commit to the same branch ("cannot lock ref"),
// so this provider makes its commits to a branch one at a time. It does not stop other Git clients committing.
func lockPlatformHubBranch(gitRef string) func() {
	key := "platform-hub-branch:" + strings.TrimPrefix(gitRef, "refs/heads/")
	internal.KeyedMutex.Lock(key)
	return func() { internal.KeyedMutex.Unlock(key) }
}

// platformHubGitWriteError explains a failed commit to the Platform Hub repository. The server's message for a
// protected branch does not say which setting protects it.
func platformHubGitWriteError(gitRef string, err error) string {
	message := err.Error()
	if strings.Contains(strings.ToLower(message), "protected branch") {
		return fmt.Sprintf("Branch %q is protected by the Platform Hub version control settings (protected default branch, "+
			"or a protected branch name pattern: ProtectedDefaultBranch and ProtectedBranchNamePatterns in the API), so Octopus "+
			"will not commit to it. Set git_ref to an unprotected branch and merge it in Git, or change those settings.\n\n%s", gitRef, message)
	}
	return message
}

// splitPlatformHubImportID splits an import ID of the form <a>:<b>[:<c>] into exactly count non-empty parts.
func splitPlatformHubImportID(id string, count int) ([]string, bool) {
	parts := strings.Split(id, ":")
	if len(parts) != count {
		return nil, false
	}
	for _, part := range parts {
		if part == "" {
			return nil, false
		}
	}
	return parts, true
}

// platformHubReadNotFound removes the resource from state, with a warning, when err says it is gone.
func platformHubReadNotFound(ctx context.Context, resp *resource.ReadResponse, err error, what string) bool {
	if isNotFound(err) {
		resp.Diagnostics.AddWarning(what+" not found", fmt.Sprintf("%s was not found, so it is removed from Terraform state and will be created again.", what))
		resp.State.RemoveResource(ctx)
		return true
	}
	return false
}
