package octopusdeploy_framework

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/platformhubprocesstemplates"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/platformhubprojecttemplates"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/internal/errors"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithImportState = &platformHubProjectTemplateResource{}
var _ resource.ResourceWithModifyPlan = &platformHubProjectTemplateResource{}

type platformHubProjectTemplateResource struct {
	*Config
}

func NewPlatformHubProjectTemplateResource() resource.Resource {
	return &platformHubProjectTemplateResource{}
}

func (r *platformHubProjectTemplateResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = util.GetTypeName(schemas.PlatformHubProjectTemplateResourceName)
}

func (r *platformHubProjectTemplateResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schemas.PlatformHubProjectTemplateSchema{}.GetResourceSchema()
}

func (r *platformHubProjectTemplateResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.Config = ResourceConfiguration(req, resp)
}

func (r *platformHubProjectTemplateResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts, ok := splitPlatformHubImportID(req.ID, 2)
	if !ok {
		resp.Diagnostics.AddError("Unexpected import identifier",
			fmt.Sprintf("Import a Platform Hub project template with <git_ref>:<slug>, such as main:my-template. Got %q.", req.ID))
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("git_ref"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("slug"), parts[1])...)
}

// ModifyPlan rejects settings the server would ignore without its feature toggles, rather than failing after apply.
func (r *platformHubProjectTemplateResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() || r.Config == nil {
		return
	}

	var config schemas.PlatformHubProjectTemplateModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if !config.ManageChannelsAndLifecycles.IsNull() && !r.Config.FeatureToggleEnabled(schemas.ProjectTemplatesManagedLifecyclesAndChannelsFeatureToggle) {
		resp.Diagnostics.AddAttributeError(path.Root("manage_channels_and_lifecycles"), "Feature toggle needed",
			fmt.Sprintf("Octopus only lets a project template choose whether it manages channels and lifecycles when the %q and %q feature toggles are on. Remove manage_channels_and_lifecycles.",
				schemas.ProjectTemplateLifecyclesFeatureToggle, schemas.ProjectTemplatesManagedLifecyclesAndChannelsFeatureToggle))
	}
	if !config.Lifecycle.IsNull() && !r.Config.FeatureToggleEnabled(schemas.ProjectTemplateLifecyclesFeatureToggle) {
		resp.Diagnostics.AddAttributeError(path.Root("lifecycle_slug"), "Feature toggle needed",
			fmt.Sprintf("Octopus only lets a project template choose its lifecycle when the %q feature toggle is on. Remove lifecycle_slug.", schemas.ProjectTemplateLifecyclesFeatureToggle))
	}
}

func (r *platformHubProjectTemplateResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan schemas.PlatformHubProjectTemplateModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	gitRef := plan.GitRef.ValueString()
	defer lockPlatformHubBranch(gitRef)()
	draft := platformhubprojecttemplates.ProjectTemplateDraft{
		GitRef:      gitRef,
		Name:        plan.Name.ValueString(),
		Description: plan.Description.ValueString(),
		Icon:        platformHubIconFromModel(plan.Icon),
	}
	if !plan.ManageChannelsAndLifecycles.IsUnknown() && !plan.ManageChannelsAndLifecycles.IsNull() {
		manage := plan.ManageChannelsAndLifecycles.ValueBool()
		draft.UseManagedChannelsAndLifecycles = &manage
	}

	created, err := platformhubprojecttemplates.Add(r.Client, draft, plan.ChangeDescription.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error creating Platform Hub project template", platformHubGitWriteError(gitRef, err))
		return
	}

	plan.Slug = types.StringValue(created.Slug)
	plan.ID = types.StringValue(platformHubGitID(gitRef, created.Slug))

	// The server creates templates with its own tenanted mode, persistence and lifecycle, so those are a second commit.
	result := created
	if platformHubProjectTemplateNeedsUpdate(plan, created) {
		result, err = platformhubprojecttemplates.Update(r.Client, platformHubProjectTemplateFromModel(plan), plan.ChangeDescription.ValueString())
		if err != nil {
			r.createFailedAfterAdd(ctx, resp, plan, created, err)
			return
		}
	}

	setPlatformHubProjectTemplate(&plan, result)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *platformHubProjectTemplateResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state schemas.PlatformHubProjectTemplateModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	projectTemplate, err := platformhubprojecttemplates.GetBySlug(r.Client, state.GitRef.ValueString(), state.Slug.ValueString())
	if err != nil {
		if err := errors.ProcessApiErrorV2(ctx, resp, state, err, "Platform Hub project template"); err != nil {
			resp.Diagnostics.AddError("Error reading Platform Hub project template", err.Error())
		}
		return
	}

	state.ID = types.StringValue(platformHubGitID(state.GitRef.ValueString(), state.Slug.ValueString()))
	setPlatformHubProjectTemplate(&state, projectTemplate)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *platformHubProjectTemplateResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state schemas.PlatformHubProjectTemplateModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	plan.Slug = state.Slug
	plan.ID = types.StringValue(platformHubGitID(plan.GitRef.ValueString(), state.Slug.ValueString()))

	// A change to change_description alone has nothing to commit.
	unchanged := plan
	unchanged.ChangeDescription = state.ChangeDescription
	// Another branch replaces the resource, so git_ref can only differ here in how the same branch is written.
	unchanged.GitRef = state.GitRef
	if platformHubProjectTemplateModelsEqual(unchanged, state) {
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
		return
	}

	defer lockPlatformHubBranch(plan.GitRef.ValueString())()
	updated, err := platformhubprojecttemplates.Update(r.Client, platformHubProjectTemplateFromModel(plan), plan.ChangeDescription.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error updating Platform Hub project template", platformHubGitWriteError(plan.GitRef.ValueString(), err))
		return
	}

	setPlatformHubProjectTemplate(&plan, updated)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *platformHubProjectTemplateResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state schemas.PlatformHubProjectTemplateModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	gitRef := state.GitRef.ValueString()
	slug := state.Slug.ValueString()

	leftInGit := fmt.Sprintf("Octopus cannot delete a project template unless the %q feature toggle is on, so project template %q is still on branch %q of the Platform Hub repository, "+
		"with any versions published from it. To remove it, delete project-templates/%s under the Platform Hub base path from that branch in Git.",
		schemas.RetiringTemplatesAndPoliciesFeatureToggle, slug, gitRef, slug)
	if !r.Config.FeatureToggleEnabled(schemas.RetiringTemplatesAndPoliciesFeatureToggle) {
		resp.Diagnostics.AddWarning("Platform Hub project template removed from Terraform state only", leftInGit)
		return
	}

	// The server decides what happens to shares and published versions; Terraform does not unshare the template.
	// change_description describes the configured content, so the deletion gets Octopus's own commit message.
	defer lockPlatformHubBranch(gitRef)()
	err := platformhubprojecttemplates.Delete(r.Client, gitRef, slug, platformhubprojecttemplates.DeleteOptions{})
	switch {
	case err == nil || isNotFound(err):
	case strings.Contains(err.Error(), "feature toggle is not enabled"):
		resp.Diagnostics.AddWarning("Platform Hub project template removed from Terraform state only", leftInGit)
	default:
		resp.Diagnostics.AddError("Error deleting Platform Hub project template", platformHubGitWriteError(gitRef, err))
	}
}

// platformHubProjectTemplateNeedsUpdate reports whether the created template differs from the plan in settings the create
// command cannot set.
func platformHubProjectTemplateNeedsUpdate(plan schemas.PlatformHubProjectTemplateModel, created *platformhubprojecttemplates.ProjectTemplate) bool {
	return plan.TenantedDeploymentMode.ValueString() != string(created.TenantedDeploymentMode) ||
		plan.Persistence.ValueString() != created.Persistence ||
		(!plan.Lifecycle.IsUnknown() && !plan.Lifecycle.IsNull() && plan.Lifecycle.ValueString() != created.Lifecycle) ||
		// 2026.4 ignores UseManagedChannelsAndLifecycles when creating a template.
		(!plan.ManageChannelsAndLifecycles.IsUnknown() && !plan.ManageChannelsAndLifecycles.IsNull() &&
			plan.ManageChannelsAndLifecycles.ValueBool() != slices.Contains(created.ManagedTemplateResources, platformhubprojecttemplates.ManagedTemplateResourceChannelsAndLifecycles))
}

// platformHubProjectTemplateFromModel builds the template to send to the server. The slug must be known. Unknown
// lifecycle and managed settings are left as they are.
func platformHubProjectTemplateFromModel(model schemas.PlatformHubProjectTemplateModel) *platformhubprojecttemplates.ProjectTemplate {
	projectTemplate := &platformhubprojecttemplates.ProjectTemplate{
		GitRef:                 model.GitRef.ValueString(),
		Slug:                   model.Slug.ValueString(),
		Name:                   model.Name.ValueString(),
		Description:            model.Description.ValueString(),
		Icon:                   platformHubIconFromModel(model.Icon),
		TenantedDeploymentMode: core.TenantedDeploymentMode(model.TenantedDeploymentMode.ValueString()),
		Persistence:            model.Persistence.ValueString(),
	}
	if !model.Lifecycle.IsUnknown() && !model.Lifecycle.IsNull() {
		projectTemplate.Lifecycle = model.Lifecycle.ValueString()
	}
	if !model.ManageChannelsAndLifecycles.IsUnknown() && !model.ManageChannelsAndLifecycles.IsNull() {
		projectTemplate.ManagedTemplateResources = []string{}
		if model.ManageChannelsAndLifecycles.ValueBool() {
			projectTemplate.ManagedTemplateResources = []string{platformhubprojecttemplates.ManagedTemplateResourceChannelsAndLifecycles}
		}
	}
	return projectTemplate
}

func setPlatformHubProjectTemplate(model *schemas.PlatformHubProjectTemplateModel, projectTemplate *platformhubprojecttemplates.ProjectTemplate) {
	// Keep the configured spelling of the Git reference (main or refs/heads/main).
	if model.GitRef.IsNull() || !platformHubGitRefsEqual(model.GitRef.ValueString(), projectTemplate.GitRef) {
		model.GitRef = types.StringValue(projectTemplate.GitRef)
	}
	model.Slug = types.StringValue(projectTemplate.Slug)
	model.Name = types.StringValue(projectTemplate.Name)
	model.Description = types.StringValue(projectTemplate.Description)
	model.Icon = platformHubIconToModel(projectTemplate.Icon)
	model.TenantedDeploymentMode = types.StringValue(string(projectTemplate.TenantedDeploymentMode))
	model.Persistence = types.StringValue(projectTemplate.Persistence)
	model.Lifecycle = types.StringValue(projectTemplate.Lifecycle)
	model.ManageChannelsAndLifecycles = types.BoolValue(slices.Contains(projectTemplate.ManagedTemplateResources, platformhubprojecttemplates.ManagedTemplateResourceChannelsAndLifecycles))
}

func platformHubProjectTemplateModelsEqual(a, b schemas.PlatformHubProjectTemplateModel) bool {
	iconsEqual := (a.Icon == nil && b.Icon == nil) ||
		(a.Icon != nil && b.Icon != nil && a.Icon.ID.Equal(b.Icon.ID) && a.Icon.Color.Equal(b.Icon.Color))
	return iconsEqual &&
		a.GitRef.Equal(b.GitRef) &&
		a.Name.Equal(b.Name) &&
		a.Description.Equal(b.Description) &&
		a.TenantedDeploymentMode.Equal(b.TenantedDeploymentMode) &&
		a.Persistence.Equal(b.Persistence) &&
		a.Lifecycle.Equal(b.Lifecycle) &&
		a.ManageChannelsAndLifecycles.Equal(b.ManageChannelsAndLifecycles) &&
		a.ChangeDescription.Equal(b.ChangeDescription)
}

func platformHubIconFromModel(icon *schemas.PlatformHubProcessTemplateIconModel) *platformhubprocesstemplates.Icon {
	if icon == nil {
		return nil
	}
	return &platformhubprocesstemplates.Icon{ID: icon.ID.ValueString(), Color: icon.Color.ValueString()}
}

func platformHubIconToModel(icon *platformhubprocesstemplates.Icon) *schemas.PlatformHubProcessTemplateIconModel {
	if icon == nil {
		return nil
	}
	return &schemas.PlatformHubProcessTemplateIconModel{ID: types.StringValue(icon.ID), Color: types.StringValue(icon.Color)}
}

// createFailedAfterAdd handles a failed second commit of Create, after the template was added with the server's default
// settings. A failed Create taints the resource, and Terraform replaces a tainted resource by deleting it and creating it
// again. So where Octopus can delete the template, it is deleted again now, and the next apply starts from nothing.
// Where it cannot, the template stays in state so the next apply can change its settings once the resource is untainted;
// replacing it would only remove it from state and then add a second template with the same name.
func (r *platformHubProjectTemplateResource) createFailedAfterAdd(ctx context.Context, resp *resource.CreateResponse, plan schemas.PlatformHubProjectTemplateModel,
	created *platformhubprojecttemplates.ProjectTemplate, cause error) {
	gitRef := plan.GitRef.ValueString()
	causeMessage := platformHubGitWriteError(gitRef, cause)

	if r.Config.FeatureToggleEnabled(schemas.RetiringTemplatesAndPoliciesFeatureToggle) {
		deleteErr := platformhubprojecttemplates.Delete(r.Client, gitRef, created.Slug, platformhubprojecttemplates.DeleteOptions{})
		if deleteErr == nil || isNotFound(deleteErr) {
			resp.Diagnostics.AddError("Error changing the settings of the new Platform Hub project template",
				fmt.Sprintf("Octopus created template %q with its default settings but would not change them, so Terraform deleted it again. "+
					"Fix the configuration and apply again.\n\n%s", created.Slug, causeMessage))
			return
		}
		causeMessage += "\n\nDeleting the template again also failed: " + platformHubGitWriteError(gitRef, deleteErr)
	}

	resp.Diagnostics.AddError("Error changing the settings of the new Platform Hub project template",
		fmt.Sprintf("Octopus created template %q on branch %q with its default settings but would not change them, and Terraform could not delete it again. "+
			"Terraform keeps it in state and marks it tainted. Fix the configuration, run `terraform untaint` on this resource, and apply again to change its settings. "+
			"Do not let Terraform replace it: Octopus cannot delete it unless the %q feature toggle is on, so a replacement would add a second template with the same name.\n\n%s",
			created.Slug, gitRef, schemas.RetiringTemplatesAndPoliciesFeatureToggle, causeMessage))
	state := plan
	setPlatformHubProjectTemplate(&state, created)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
