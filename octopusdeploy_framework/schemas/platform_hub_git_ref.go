package schemas

import (
	"context"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
)

// PlatformHubGitRefsEqual compares Git references written as a branch name or in full (main and refs/heads/main).
func PlatformHubGitRefsEqual(a, b string) bool {
	return strings.TrimPrefix(a, "refs/heads/") == strings.TrimPrefix(b, "refs/heads/")
}

// platformHubGitRefRequiresReplace replaces a resource when its git_ref names another branch: the resource is a file
// on one branch, and the server has no move. Writing the same branch another way (main and refs/heads/main) is not a
// change of branch, so it does not replace the resource.
//
// warning, when set, is added to the plan when the branch changes. Use it for resources whose destroy does more
// than delete a file, so the consequences are visible before apply.
func platformHubGitRefRequiresReplace(warning string) planmodifier.String {
	description := "Changing to another branch replaces the resource. Writing the same branch another way, such as `main` and `refs/heads/main`, does not."
	return stringplanmodifier.RequiresReplaceIf(
		func(_ context.Context, req planmodifier.StringRequest, resp *stringplanmodifier.RequiresReplaceIfFuncResponse) {
			if !req.PlanValue.IsUnknown() && PlatformHubGitRefsEqual(req.StateValue.ValueString(), req.PlanValue.ValueString()) {
				return
			}
			resp.RequiresReplace = true
			if warning != "" {
				resp.Diagnostics.AddAttributeWarning(req.Path, "Changing git_ref replaces this resource", warning)
			}
		},
		description,
		description,
	)
}

const (
	platformHubTemplateGitRefWarning = "Terraform deletes the template from the old branch and creates it on the new one. " +
		"Octopus deletes it the way the UI does: with the retiring-templates-and-policies feature toggle on, it also deletes the versions " +
		"published from the old branch, and refuses while the template is shared or used. The template's slug is not known until it is " +
		"created, so resources that use it, such as its versions and shares, are replaced too. Octopus allows each version number once per " +
		"template across all branches, so publishing a version that was not deleted fails: bump version."

	platformHubPolicyGitRefWarning = "Terraform deletes the policy from the old branch and creates it on the new one. " +
		"With the retiring-templates-and-policies feature toggle on, Octopus also deletes the versions published from the old branch, and " +
		"refuses while one of them is active. Octopus allows each version number once per policy across all branches, so publishing a " +
		"version that was not deleted fails: bump version."

	platformHubVersionGitRefWarning = "Terraform publishes this version again from the new branch. Octopus allows each version number " +
		"once across all branches, so this fails unless the old version was deleted with its template or policy: bump version."
)
