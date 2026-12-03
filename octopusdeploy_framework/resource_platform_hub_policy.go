package octopusdeploy_framework

import (
	"context"
	"fmt"
	"strings"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/platformhubpolicies"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/internal/errors"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithImportState = &platformHubPolicyResource{}

type platformHubPolicyResource struct {
	*Config
}

func NewPlatformHubPolicyResource() resource.Resource {
	return &platformHubPolicyResource{}
}

func (r *platformHubPolicyResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = util.GetTypeName(schemas.PlatformHubPolicyResourceName)
}

func (r *platformHubPolicyResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schemas.PlatformHubPolicySchema{}.GetResourceSchema()
}

func (r *platformHubPolicyResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.Config = ResourceConfiguration(req, resp)
}

func (r *platformHubPolicyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, ":")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		resp.Diagnostics.AddError("Unexpected import identifier",
			fmt.Sprintf("Import a Platform Hub policy with <git_ref>:<slug>, such as main:my_policy. Got %q.", req.ID))
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("git_ref"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("slug"), parts[1])...)
}

func (r *platformHubPolicyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan schemas.PlatformHubPolicyModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	draft := platformhubpolicies.PolicyDraft{
		GitRef:          plan.GitRef.ValueString(),
		Slug:            plan.Slug.ValueString(),
		Name:            plan.Name.ValueString(),
		Description:     plan.Description.ValueString(),
		ScopeRego:       plan.ScopeRego.ValueString(),
		ConditionsRego:  plan.ConditionsRego.ValueString(),
		ViolationAction: plan.ViolationAction.ValueString(),
		ViolationReason: plan.ViolationReason.ValueString(),
	}

	defer lockPlatformHubBranch(plan.GitRef.ValueString())()
	created, err := platformhubpolicies.Add(r.Client, draft, plan.ChangeDescription.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error creating Platform Hub policy", platformHubGitWriteError(plan.GitRef.ValueString(), err))
		return
	}

	plan.ID = types.StringValue(platformHubPolicyID(plan.GitRef.ValueString(), plan.Slug.ValueString()))
	setPlatformHubPolicy(&plan, created)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *platformHubPolicyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state schemas.PlatformHubPolicyModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	policy, err := platformhubpolicies.GetBySlug(r.Client, state.GitRef.ValueString(), state.Slug.ValueString())
	if err != nil {
		if err := errors.ProcessApiErrorV2(ctx, resp, state, err, "Platform Hub policy"); err != nil {
			resp.Diagnostics.AddError("Error reading Platform Hub policy", err.Error())
		}
		return
	}

	state.ID = types.StringValue(platformHubPolicyID(state.GitRef.ValueString(), state.Slug.ValueString()))
	setPlatformHubPolicy(&state, policy)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *platformHubPolicyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state schemas.PlatformHubPolicyModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// A change to change_description alone has nothing to commit.
	if platformHubPolicyContentEqual(plan, state) {
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
		return
	}

	defer lockPlatformHubBranch(plan.GitRef.ValueString())()
	policy, err := platformhubpolicies.GetBySlug(r.Client, plan.GitRef.ValueString(), plan.Slug.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error reading Platform Hub policy before updating it", err.Error())
		return
	}

	policy.SetName(plan.Name.ValueString())
	policy.SetDescription(plan.Description.ValueString())
	policy.SetScopeRego(plan.ScopeRego.ValueString())
	policy.SetConditionsRego(plan.ConditionsRego.ValueString())
	policy.SetViolationAction(plan.ViolationAction.ValueString())
	policy.SetViolationReason(plan.ViolationReason.ValueString())

	updated, err := platformhubpolicies.Update(r.Client, policy, plan.ChangeDescription.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error updating Platform Hub policy", platformHubGitWriteError(plan.GitRef.ValueString(), err))
		return
	}

	setPlatformHubPolicy(&plan, updated)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *platformHubPolicyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state schemas.PlatformHubPolicyModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	gitRef := state.GitRef.ValueString()
	slug := state.Slug.ValueString()

	// Octopus refuses while a version published from the branch is active; that error is reported as it is.
	defer lockPlatformHubBranch(gitRef)()
	err := platformhubpolicies.Delete(r.Client, gitRef, slug, platformhubpolicies.DeleteOptions{ChangeDescription: state.ChangeDescription.ValueString()})
	if err == nil {
		return
	}
	if !isNotFound(err) {
		resp.Diagnostics.AddError("Error deleting Platform Hub policy", platformHubGitWriteError(gitRef, err))
		return
	}

	// Octopus only serves the delete route with the retiring-templates-and-policies feature toggle on. A not found
	// for a policy that still exists means the route is not available, so the policy is only removed from state.
	if _, getErr := platformhubpolicies.GetBySlug(r.Client, gitRef, slug); isNotFound(getErr) {
		return
	}
	resp.Diagnostics.AddWarning(
		"Platform Hub policy removed from Terraform state only",
		fmt.Sprintf("Octopus deletes policies only with the retiring-templates-and-policies feature toggle on, so policy %q is still on branch %q of the Platform Hub repository, "+
			"with any versions published from it. To remove it, delete policies/%s.ocl under the Platform Hub base path from that branch in Git. "+
			"An active version is still evaluated until it is deactivated (octopusdeploy_platform_hub_policy_version or the Platform Hub UI).\n\n%s",
			slug, gitRef, slug, err),
	)
}

func setPlatformHubPolicy(model *schemas.PlatformHubPolicyModel, policy platformhubpolicies.Policy) {
	model.Name = types.StringValue(policy.GetName())
	model.Description = types.StringValue(policy.GetDescription())
	model.ScopeRego = types.StringValue(policy.GetScopeRego())
	model.ConditionsRego = types.StringValue(policy.GetConditionsRego())
	model.ViolationAction = types.StringValue(policy.GetViolationAction())
	model.ViolationReason = types.StringValue(policy.GetViolationReason())
}

func platformHubPolicyContentEqual(a, b schemas.PlatformHubPolicyModel) bool {
	return a.Name.Equal(b.Name) &&
		a.Description.Equal(b.Description) &&
		a.ScopeRego.Equal(b.ScopeRego) &&
		a.ConditionsRego.Equal(b.ConditionsRego) &&
		a.ViolationAction.Equal(b.ViolationAction) &&
		a.ViolationReason.Equal(b.ViolationReason)
}

func platformHubPolicyID(gitRef, slug string) string {
	return gitRef + ":" + slug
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

// platformHubGitRefsEqual compares Git references written as a branch name or in full (main and refs/heads/main).
func platformHubGitRefsEqual(a, b string) bool {
	return strings.TrimPrefix(a, "refs/heads/") == strings.TrimPrefix(b, "refs/heads/")
}
