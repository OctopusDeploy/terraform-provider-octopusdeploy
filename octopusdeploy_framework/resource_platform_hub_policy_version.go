package octopusdeploy_framework

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/newclient"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/platformhubpolicies"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithImportState = &platformHubPolicyVersionResource{}

type platformHubPolicyVersionResource struct {
	*Config
}

func NewPlatformHubPolicyVersionResource() resource.Resource {
	return &platformHubPolicyVersionResource{}
}

func (r *platformHubPolicyVersionResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = util.GetTypeName(schemas.PlatformHubPolicyVersionResourceName)
}

func (r *platformHubPolicyVersionResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schemas.PlatformHubPolicyVersionSchema{}.GetResourceSchema()
}

func (r *platformHubPolicyVersionResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.Config = ResourceConfiguration(req, resp)
}

func (r *platformHubPolicyVersionResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, ":")
	if len(parts) != 3 || parts[0] == "" || parts[1] == "" || parts[2] == "" {
		resp.Diagnostics.AddError("Unexpected import identifier",
			fmt.Sprintf("Import a Platform Hub policy version with <git_ref>:<slug>:<version>, such as main:my_policy:1.0.0. Got %q.", req.ID))
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("git_ref"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("slug"), parts[1])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("version"), parts[2])...)
}

func (r *platformHubPolicyVersionResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan schemas.PlatformHubPolicyVersionModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	policy := platformHubPolicyKey{gitRef: plan.GitRef.ValueString(), slug: plan.Slug.ValueString()}
	published, err := platformhubpolicies.Publish(r.Client, policy, plan.Version.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error publishing Platform Hub policy version", err.Error())
		return
	}

	if plan.IsActive.ValueBool() {
		activated, err := r.changeActivation(published, true)
		if err != nil {
			// The version is published, so keep it in state and let the next apply activate it.
			plan.IsActive = types.BoolValue(false)
			setPlatformHubPolicyVersion(&plan, published)
			resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
			resp.Diagnostics.AddError("Error activating Platform Hub policy version",
				fmt.Sprintf("The version was published but not activated. Run `terraform untaint` on this resource and apply again to activate it.\n\n%s", err))
			return
		}
		published = activated
	}

	setPlatformHubPolicyVersion(&plan, published)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *platformHubPolicyVersionResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state schemas.PlatformHubPolicyVersionModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	version, err := findPlatformHubPolicyVersion(r.Client, state.Slug.ValueString(), state.Version.ValueString())
	if err != nil {
		if !platformHubReadNotFound(ctx, resp, err, fmt.Sprintf("Version %s of policy %q", state.Version.ValueString(), state.Slug.ValueString())) {
			resp.Diagnostics.AddError("Error reading Platform Hub policy version", err.Error())
		}
		return
	}
	if version == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	setPlatformHubPolicyVersion(&state, version)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *platformHubPolicyVersionResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan schemas.PlatformHubPolicyVersionModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Only is_active, and git_ref written another way for the same branch, change in place. Setting the activation it
	// already has is harmless.
	key := platformHubPolicyVersionKey{slug: plan.Slug.ValueString(), version: plan.Version.ValueString()}
	version, err := r.changeActivation(key, plan.IsActive.ValueBool())
	if err != nil {
		resp.Diagnostics.AddError("Error changing the activation of Platform Hub policy version", err.Error())
		return
	}

	setPlatformHubPolicyVersion(&plan, version)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *platformHubPolicyVersionResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state schemas.PlatformHubPolicyVersionModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The server only deactivates the version when it is the active one, so this never deactivates another version.
	// A version that is already gone, such as one Octopus deleted with its policy, needs nothing.
	key := platformHubPolicyVersionKey{slug: state.Slug.ValueString(), version: state.Version.ValueString()}
	_, err := platformhubpolicies.DeactivateVersion(r.Client, key)
	if isNotFound(err) {
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Error deactivating Platform Hub policy version", err.Error())
		return
	}

	resp.Diagnostics.AddWarning(
		"Platform Hub policy version deactivated and removed from Terraform state",
		fmt.Sprintf("Octopus cannot delete a single published policy version, so version %s of policy %q stays in Octopus, inactive. "+
			"With the retiring-templates-and-policies feature toggle on, Octopus deletes it when the policy is deleted from the branch it was published from.",
			state.Version.ValueString(), state.Slug.ValueString()),
	)
}

// changeActivation activates or deactivates a version and reads it back. The server's response to a deactivation
// still shows the version active.
func (r *platformHubPolicyVersionResource) changeActivation(key platformhubpolicies.PublishedPolicyKey, active bool) (platformhubpolicies.PublishedPolicy, error) {
	var err error
	if active {
		_, err = platformhubpolicies.ActivateVersion(r.Client, key)
	} else {
		_, err = platformhubpolicies.DeactivateVersion(r.Client, key)
	}
	if err != nil {
		return nil, err
	}

	version, err := findPlatformHubPolicyVersion(r.Client, key.GetSlug(), key.GetVersion())
	if err != nil {
		return nil, err
	}
	if version == nil {
		return nil, fmt.Errorf("version %s of Platform Hub policy %q not found after changing its activation", key.GetVersion(), key.GetSlug())
	}
	return version, nil
}

type platformHubPolicyKey struct {
	gitRef string
	slug   string
}

func (k platformHubPolicyKey) GetGitRef() string { return k.gitRef }
func (k platformHubPolicyKey) GetSlug() string   { return k.slug }

type platformHubPolicyVersionKey struct {
	slug    string
	version string
}

func (k platformHubPolicyVersionKey) GetSlug() string    { return k.slug }
func (k platformHubPolicyVersionKey) GetVersion() string { return k.version }

// findPlatformHubPolicyVersion returns the published version of a policy, or nil when there is none.
func findPlatformHubPolicyVersion(client newclient.Client, slug string, version string) (platformhubpolicies.PublishedPolicy, error) {
	const take = 100
	for skip := 0; ; skip += take {
		page, err := platformhubpolicies.ListVersions(client, platformhubpolicies.PublishedPoliciesQuery{Slug: slug, Skip: skip, Take: take})
		if err != nil {
			return nil, err
		}
		for _, item := range page.Items {
			if item.GetVersion() == version {
				return item, nil
			}
		}
		if len(page.Items) < take || skip+take >= page.TotalResults {
			return nil, nil
		}
	}
}

func setPlatformHubPolicyVersion(model *schemas.PlatformHubPolicyVersionModel, version platformhubpolicies.PublishedPolicy) {
	// Keep the configured spelling of the Git reference (main or refs/heads/main).
	if model.GitRef.IsNull() || !platformHubGitRefsEqual(model.GitRef.ValueString(), version.GetGitRef()) {
		model.GitRef = types.StringValue(version.GetGitRef())
	}
	model.ID = types.StringValue(platformHubGitID(model.GitRef.ValueString(), model.Slug.ValueString(), model.Version.ValueString()))
	model.IsActive = types.BoolValue(version.IsActivated())
	model.GitCommit = types.StringValue(version.GetGitCommit())
	model.PublishedDate = types.StringValue(version.GetPublishedDate().Format(time.RFC3339))
}
